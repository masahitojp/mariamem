package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN10SEL_IMERGEC2EPS_jP15RANGE_OPT_PARAM(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	v9 = m.G0
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v12 = v10 - v11
	if base.Ui32(int32(41)) <= base.Ui32(v12) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	return l0
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = l0
	goto L1
L3:
	;
	if l2 != 0 {
		goto L11
	} else {
		goto L12
	}
L4:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4)))
	v16 = F_alloc_root(m, v15, v12)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = l0
	v22 = l0
	goto L3
L7:
	;
	return int32(0)
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v16
	if v16 != 0 {
		v22 = v16
		goto L3
	} else {
		goto L9
	}
L9:
	;
	goto L2
L10:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v47 = v44
	v49 = v22
	goto L15
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v22 + v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v22 + l2<<(uint(int32(2))%32)
	v43 = l0 + int32(44)
	goto L10
L12:
	;
	goto L13
L13:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v22 + v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v22 + (v32 - v31)
	if v31 == v32 {
		goto L1
	} else {
		goto L14
	}
L14:
	;
	v43 = l0 + int32(44)
	goto L10
L15:
	;
	goto L17
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4))) = int32(0)
	goto L2
L17:
	;
	v53 = m.G1
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53+int32(372))), 0, 4)))
	goto L20
L18:
	;
	if v58 != 0 {
		goto L23
	} else {
		goto L24
	}
L19:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L7
	} else {
		goto L22
	}
L20:
	;
	v58 = F_thd_alloc(m, v56, int32(80))
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	goto L18
L22:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L23:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v68 = F__ZN8SEL_TREEC2EPS_bP15RANGE_OPT_PARAM(m, v58, v66, int32(1), l3)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L7
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	goto L16
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4))) = v68
	v71 = int32(4)
	v74 = v49 + v71
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	if base.Ui32(v74) < base.Ui32(v75) {
		v47 = v47 + v71
		v49 = v74
		goto L15
	} else {
		goto L27
	}
L27:
	;
	goto L1
}
func F__ZN10Stat_table9find_statEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3212, 4))) = v4
	v7 = l0 + int32(44)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	F__Z8key_copyPhPKhPK6st_keyjb(m, v7, v8, v9, v4, int32(0))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3220, 4)))
		v19 = F__ZN7handler21ha_index_read_idx_mapEPhjPKhj16ha_rkey_function(m, v15, v16, v17, v7, int32(-1))
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			return base.B2i32(v19 == int32(0))
		}
	}
}
func F__ZN10String_ptrC2EP4ItemP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 148, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v6
		return l0
	}
}
func F__ZN10TrxFactory4initEP5trx_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int64
	_ = v5
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v38 int32
	_ = v38
	var v43 int64
	_ = v43
	var v47 int64
	_ = v47
	var v51 int64
	_ = v51
	var v59 int32
	_ = v59
	var v82, v82__h uint64
	_, _ = v82, v82__h
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int64
	_ = v127
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v147 int64
	_ = v147
	var v151 int64
	_ = v151
	var v155 int64
	_ = v155
	var v159 int64
	_ = v159
	var v163 int64
	_ = v163
	var v167 int64
	_ = v167
	var v172 int64
	_ = v172
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v189 int64
	_ = v189
	var v192 int32
	_ = v192
	var v197 int64
	_ = v197
	var v201 int64
	_ = v201
	var v205 int64
	_ = v205
	v2 = int32(0)
	v5 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1756, 8))) = v5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1568, 8))) = int64(17179869184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1308, 4))) = v2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1300, 8))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1564, 4))) = l0 + int32(1576)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1752, 4))) = l0 + int32(1756)
	base.MemoryFill(m, l0+int32(1344), v2, int32(80))
	v30 = m.G0
	v32 = v30 - int32(32)
	v34 = v32 + int32(16)
	v35 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 8))) = v35
	v38 = v32 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 8))) = v35
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 8))) = v35
	v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(1388))), 0, 8))) = v43
	v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(1396))), 0, 8))) = v47
	v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(1404))), 0, 8))) = v51
	v59 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1772, 4))) = v59
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(112), 4))), uint32(v59))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1428, 4))) = int32(8953159)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1424, 1))) = uint8(v59)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1776, 4))) = int32(91118598)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1592, 4))) = v59
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1536, 4))) = v59
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1528, 4))) = v59
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1504, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1496, 4))) = v59
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1328, 8))) = int64(0)
	v82, v82__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(1512), v82, v82__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1438, 2))) = uint16(v59)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 193, 2))) = uint16(v59)
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1432, 1))))
	v93 = v89&int32(228) | int32(26)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1432, 1))) = uint8(v93)
	v97 = F___wrap_calloc(m, int32(1), int32(512))
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1764, 4))) = v97
		v103 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, int32(0), int32(1024), int32(1))
		mBase = m.M
		v104 = m.ExcPending
		if v104 != 0 {
			return
		} else {
			if v103 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 20, 4))) = int32(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 12, 8))) = int64(16)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4))) = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 8, 4))) = v103
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 4, 4))) = v103
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1280, 4))) = v103
			v122 = m.G0
			v124 = v122 - int32(48)
			v126 = v124 + int32(8)
			v127 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 8))) = v127
			v130 = v124 + int32(16)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 8))) = v127
			v134 = v124 + int32(24)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 8))) = v127
			v138 = v124 + int32(32)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 8))) = v127
			v142 = v124 + int32(40)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 8))) = v127
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 8))) = v127
			v147 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(136))), 0, 8))) = v147
			v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(144))), 0, 8))) = v151
			v155 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(152))), 0, 8))) = v155
			v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(160))), 0, 8))) = v159
			v163 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(168))), 0, 8))) = v163
			v167 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(176))), 0, 8))) = v167
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1320, 8))) = int64(652835028992)
			v172 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1312, 8))) = v172
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1292, 8))) = int64(17179869184)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 8))) = v172
			v184 = m.G0
			v186 = v184 - int32(32)
			v188 = v186 + int32(16)
			v189 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 8))) = v189
			v192 = v186 + int32(24)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 8))) = v189
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 8, 8))) = v189
			v197 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 8, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(88))), 0, 8))) = v197
			v201 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(96))), 0, 8))) = v201
			v205 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(104))), 0, 8))) = v205
			return
		}
	}
}
func F__ZN10Window_def4nameEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int64
	_ = v4
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v4
	return
}
func F__ZN10in_decimal3setEjP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28, v28__h uint64
	_, _ = v28, v28__h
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
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v9 = v6 + l1*int32(56)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = int32(9)
	v13 = v9 + int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 168, 4)))
	v17 = m.T0[v16].(func(*base.Module, int32, int32) int32)(m, l2, v9)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return int32(0)
	} else {
		v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))))
		if v17 == v9 {
			v52 = v21
		} else {
			if v21&int32(1) != 0 {
				v52 = v21
			} else {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v25
				v27 = int32(0)
				base.Simd_p_fx0(m, v17, v9)
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v31
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v33
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = v35
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = v37
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = v39
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v41
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 44, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4))) = v43
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 48, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 4))) = v45
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 52, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v13
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 4))) = v47
				v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))))
				v52 = v50
			}
		}
		return v52 & int32(1)
	}
}
func F__ZN10row_importD2Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v32 int64
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v58 int64
	_ = v58
	var v63 int32
	_ = v63
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v80 int64
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v124 int64
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v147 int64
	_ = v147
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v160 int64
	_ = v160
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v173 int64
	_ = v173
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v186 int64
	_ = v186
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v199 int64
	_ = v199
	v2 = int32(0)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v7 == v2 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v97 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L2:
	;
	v11 = v7
	v14 = v2
	goto L3
L3:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if base.Ui32(v16) <= base.Ui32(v14) {
		goto L1
	} else {
		goto L5
	}
L4:
	;
	goto L1
L5:
	;
	v19 = v14 * int32(72)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+v19)), 8, 4)))
	if v21 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	if v21 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	v35 = v11
	goto L8
L8:
	;
	v36 = v35 + v19
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 44, 4)))
	if v37 != 0 {
		goto L13
	} else {
		goto L14
	}
L9:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v35 = v34
	goto L8
L10:
	;
	F_dlfree(m, v21)
	mBase = m.M
	goto L9
L11:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v25 == int32(0) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v29 = F_malloc_usable_size(m, v21)
	mBase = m.M
	v32 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v29))
	goto L10
L13:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 40, 4)))
	if v38 != 0 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	v84 = v35
	goto L15
L15:
	;
	if v84 != 0 {
		v11 = v84
		v14 = v14 + int32(1)
		goto L3
	} else {
		goto L33
	}
L16:
	;
	v42 = v37 + int32(4)
	v43 = v38
	goto L19
L17:
	;
	goto L18
L18:
	;
	if v37 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L19:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	if v47 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	goto L18
L21:
	;
	if v47 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L22:
	;
	goto L23
L23:
	;
	v63 = v43 - int32(1)
	if v63 != 0 {
		v42 = v42 + int32(12)
		v43 = v63
		goto L19
	} else {
		goto L28
	}
L24:
	;
	goto L23
L25:
	;
	F_dlfree(m, v47)
	mBase = m.M
	goto L24
L26:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v51 == int32(0) {
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v55 = F_malloc_usable_size(m, v47)
	mBase = m.M
	v58 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v55))
	goto L25
L28:
	;
	goto L20
L29:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v84 = v82
	goto L15
L30:
	;
	F_dlfree(m, v37)
	mBase = m.M
	goto L29
L31:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v73 == int32(0) {
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v77 = F_malloc_usable_size(m, v37)
	mBase = m.M
	v80 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v77))
	goto L30
L33:
	;
	goto L4
L34:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v136 != 0 {
		goto L47
	} else {
		goto L48
	}
L35:
	;
	v103 = int32(0)
	v104 = v97
	v105 = int32(-1)
	goto L36
L36:
	;
	v109 = v105 + int32(1)
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if base.Ui32(v110) <= base.Ui32(v109) {
		goto L34
	} else {
		goto L38
	}
L37:
	;
	goto L34
L38:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103+v104)), 0, 4)))
	if v113 != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	if v113 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L40:
	;
	v127 = v104
	goto L41
L41:
	;
	if v127 != 0 {
		v103 = v103 + int32(4)
		v104 = v127
		v105 = v109
		goto L36
	} else {
		goto L46
	}
L42:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v127 = v126
	goto L41
L43:
	;
	F_dlfree(m, v113)
	mBase = m.M
	goto L42
L44:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v117 == int32(0) {
		goto L43
	} else {
		goto L45
	}
L45:
	;
	v121 = F_malloc_usable_size(m, v113)
	mBase = m.M
	v124 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v121))
	goto L43
L46:
	;
	goto L37
L47:
	;
	if v136 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L48:
	;
	goto L49
L49:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v149 != 0 {
		goto L54
	} else {
		goto L55
	}
L50:
	;
	goto L49
L51:
	;
	F_dlfree(m, v136)
	mBase = m.M
	goto L50
L52:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v140 == int32(0) {
		goto L51
	} else {
		goto L53
	}
L53:
	;
	v144 = F_malloc_usable_size(m, v136)
	mBase = m.M
	v147 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v144))
	goto L51
L54:
	;
	if v149 == int32(0) {
		goto L58
	} else {
		goto L59
	}
L55:
	;
	goto L56
L56:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v162 != 0 {
		goto L61
	} else {
		goto L62
	}
L57:
	;
	goto L56
L58:
	;
	F_dlfree(m, v149)
	mBase = m.M
	goto L57
L59:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v153 == int32(0) {
		goto L58
	} else {
		goto L60
	}
L60:
	;
	v157 = F_malloc_usable_size(m, v149)
	mBase = m.M
	v160 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v157))
	goto L58
L61:
	;
	if v162 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L62:
	;
	goto L63
L63:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v175 != 0 {
		goto L68
	} else {
		goto L69
	}
L64:
	;
	goto L63
L65:
	;
	F_dlfree(m, v162)
	mBase = m.M
	goto L64
L66:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v166 == int32(0) {
		goto L65
	} else {
		goto L67
	}
L67:
	;
	v170 = F_malloc_usable_size(m, v162)
	mBase = m.M
	v173 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v170))
	goto L65
L68:
	;
	if v175 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L69:
	;
	goto L70
L70:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v188 != 0 {
		goto L75
	} else {
		goto L76
	}
L71:
	;
	goto L70
L72:
	;
	F_dlfree(m, v175)
	mBase = m.M
	goto L71
L73:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v179 == int32(0) {
		goto L72
	} else {
		goto L74
	}
L74:
	;
	v183 = F_malloc_usable_size(m, v175)
	mBase = m.M
	v186 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v183))
	goto L72
L75:
	;
	if v188 == int32(0) {
		goto L79
	} else {
		goto L80
	}
L76:
	;
	goto L77
L77:
	;
	return
L78:
	;
	goto L77
L79:
	;
	F_dlfree(m, v188)
	mBase = m.M
	goto L78
L80:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v192 == int32(0) {
		goto L79
	} else {
		goto L81
	}
L81:
	;
	v196 = F_malloc_usable_size(m, v188)
	mBase = m.M
	v199 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v196))
	goto L79
}
func F__ZN11Delete_plan24save_explain_delete_dataEP3THDP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v72 int32
	_ = v72
	var v97 int64
	_ = v97
	var v109 int64
	_ = v109
	var v113, v113__h uint64
	_, _ = v113, v113__h
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v144 int64
	_ = v144
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v159 int64
	_ = v159
	var v163 int32
	_ = v163
	var v164 int64
	_ = v164
	var v165 int64
	_ = v165
	var v167 int64
	_ = v167
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	v6, v6__h = 0x0, 0x0
	v10 = m.G0
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2352, 4)))
	v14 = F_alloc_root(m, l2, int32(504))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		m.ExcPending = 0
		m.G0 = v10
		F__ZSt9terminatev(m)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v14 == int32(0) {
			return int32(0)
		} else {
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
			v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4058, 1))))
			v30 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v30
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = int32(16785752)
			v38 = F_alloc_root(m, l2, int32(64))
			mBase = m.M
			v39 = m.ExcPending
			if v39 != 0 {
				return int32(0)
			} else {
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
				v41 = int32(16)
				v47 = F_init_dynamic_array2(m, v40, v14+v41, int32(4), v38, v41, v41, int32(0))
				mBase = m.M
				v48 = m.ExcPending
				if v48 != 0 {
					return int32(0)
				} else {
					v49 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 4))) = v49
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 52, 4))) = v14 + int32(70)
					v54 = int32(18521900)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 48, 4))) = v54
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 68, 2))) = uint16(v49)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 112, 4))) = v49
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 56, 8))) = int64(137438953472)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 136, 4))) = v49
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 124, 4))) = v14 + int32(142)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 120, 4))) = v54
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 108, 4))) = v14 + int32(104)
					v72 = int32(18586424)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 104, 4))) = v72
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 140, 2))) = uint16(v49)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 220, 4))) = v49
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 128, 8))) = int64(274877906944)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 248, 4))) = v49
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 216, 4))) = v14 + int32(212)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 212, 4))) = v72
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 244, 4))) = v14 + int32(240)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 240, 4))) = v72
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 252, 4))) = v54
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 256, 4))) = v14 + int32(274)
					v97 = int64(-4294967296)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 224, 8))) = v97
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 232, 8))) = v97
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 264, 8))) = int64(64)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 272, 2))) = uint16(v49)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 260, 4))) = v49
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 448, 4))) = v49
					v109 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 384, 8))) = v109
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 392, 4))) = v49
					v113, v113__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v14, int32(368), v113, v113__h)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 432, 8))) = v109
					base.Simd_p_v128_store(m, v14, int32(400), v6, v6__h)
					base.Simd_p_v128_store(m, v14, int32(416), v6, v6__h)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 480, 4))) = v49
					v126 = int32(1)
					v127 = int32(base.Ui32(v29)>>(uint(int32(3))%32)) & v126
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 452, 1))) = uint8(v127)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 488, 8))) = v109
					base.Simd_p_v128_store(m, v14, int32(456), v6, v6__h)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 496, 4))) = v49
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = int32(16951520)
					v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 50, 1))))
					if v137 == v126 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 4))) = int32(8779496)
						v142 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 500, 1))) = uint8(v142)
						v144 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 352, 8))) = v144
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v14
						v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 8))) = v159 + int64(1)
						v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 68, 4)))
						v164 = F_my_timer_microseconds(m)
						mBase = m.M
						v165 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 104, 8)))
						v167 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 96, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 96, 8))) = v164 - v165 + v167
						F__Z24process_gap_time_trackerP3THDy(m, v163, v164)
						mBase = m.M
						v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 112, 4)))
						if v171 != 0 {
							F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery(m, v163, v171, v164)
							mBase = m.M
						} else {
						}
						v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 1))))
						if v173 == int32(0) {
							v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 68, 4)))
							v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 10628, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 10628, 4))) = v177 + int32(1)
						} else {
						}
						v182 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 1))) = uint8(v182)
						v184 = v14
						return v184
					} else {
						v146 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 500, 1))) = uint8(v146)
						v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
						v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 4058, 4)))
						v154 = F__ZN11Update_plan24save_explain_data_internEP3THDP11st_mem_rootP14Explain_updateb(m, l0, l1, l2, v14, int32(base.Ui32(v149&int32(8))>>(uint(int32(3))%32)))
						mBase = m.M
						v155 = m.ExcPending
						if v155 != 0 {
							return int32(0)
						} else {
							if v154 != 0 {
								v184 = v30
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v14
								v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 8))) = v159 + int64(1)
								v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 68, 4)))
								v164 = F_my_timer_microseconds(m)
								mBase = m.M
								v165 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 104, 8)))
								v167 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 96, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 96, 8))) = v164 - v165 + v167
								F__Z24process_gap_time_trackerP3THDy(m, v163, v164)
								mBase = m.M
								v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 112, 4)))
								if v171 != 0 {
									F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery(m, v163, v171, v164)
									mBase = m.M
								} else {
								}
								v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 1))))
								if v173 == int32(0) {
									v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 68, 4)))
									v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 10628, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 10628, 4))) = v177 + int32(1)
								} else {
								}
								v182 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 1))) = uint8(v182)
								v184 = v14
							}
							return v184
						}
					}
				}
			}
		}
	}
}
func F__ZN11MyCTX_nopad4initEPKciPKhjS3_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v64 int32
	_ = v64
	v8 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l3
	if l6 == v8 {
		v14 = int32(-101)
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v15 == int32(0) {
			v64 = v14
			return v64
		} else {
			if l1 == int32(0) {
				return int32(-102)
			} else {
				v23 = F_wolfSSL_EVP_CipherInit_ex(m, v15, l1, int32(0), l3, l5, l2)
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return int32(0)
				} else {
					if v23 == int32(1) {
						v47 = int32(0)
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if v48 == v47 {
						} else {
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 4))) = v53&int32(-257) | int32(256)
						}
						v64 = v47
					} else {
						v64 = v14
					}
					return v64
				}
			}
		}
	} else {
		if l6 != 0 {
			base.MemoryCopy(m, l0+int32(20), l5, l6)
		} else {
		}
		v32 = int32(-101)
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v33 == int32(0) {
			v64 = v32
			return v64
		} else {
			if l1 == int32(0) {
				return int32(-102)
			} else {
				v41 = F_wolfSSL_EVP_CipherInit_ex(m, v33, l1, int32(0), l3, l5, l2)
				mBase = m.M
				v42 = m.ExcPending
				if v42 != 0 {
					return int32(0)
				} else {
					if v41 != int32(1) {
						v64 = v32
					} else {
						v47 = int32(0)
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if v48 == v47 {
						} else {
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 4))) = v53&int32(-257) | int32(256)
						}
						v64 = v47
					}
					return v64
				}
			}
		}
	}
}
func F__ZN11TC_LOG_MMAP5closeEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v28 int32
	_ = v28
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v245 int32
	_ = v245
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v259 int32
	_ = v259
	var v263 int32
	_ = v263
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 532, 4)))
	switch v5 - int32(1) {
	case 0:
		goto L2
	case 1:
		goto L3
	case 2:
		goto L4
	case 3:
		goto L5
	case 4:
		goto L6
	case 5:
		goto L7
	default:
		v301 = v5
		goto L1
	}
L1:
	;
	if base.Ui32(int32(5)) <= base.Ui32(v301) {
		goto L93
	} else {
		goto L94
	}
L2:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4)))
	v297 = F_my_close(m, v295, int32(0))
	mBase = m.M
	v298 = m.ExcPending
	if v298 != 0 {
		goto L89
	} else {
		goto L92
	}
L3:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 536, 4)))
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 4)))
	v289 = F___wrap_munmap(m, v287, v288)
	mBase = m.M
	v290 = m.ExcPending
	if v290 != 0 {
		goto L89
	} else {
		goto L91
	}
L4:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 540, 4)))
	F_my_free(m, v280)
	mBase = m.M
	v282 = m.ExcPending
	if v282 != 0 {
		goto L89
	} else {
		goto L90
	}
L5:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 528, 4)))
	if v196 == int32(0) {
		goto L4
	} else {
		goto L66
	}
L6:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 536, 4)))
	v194 = int32(65)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 1))) = uint8(v194)
	goto L5
L7:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(616))), 0, 4)))
	goto L9
L8:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(560))), 0, 4)))
	goto L13
L9:
	;
	goto L11
L11:
	;
	goto L8
L12:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(588))), 0, 4)))
	goto L17
L13:
	;
	goto L15
L15:
	;
	goto L12
L16:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(644))), 0, 4)))
	goto L21
L17:
	;
	goto L19
L19:
	;
	goto L16
L20:
	;
	v41 = l0 + int32(672)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	if v44 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L21:
	;
	goto L23
L23:
	;
	goto L20
L24:
	;
	v92 = l0 + int32(724)
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
	if v95 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L25:
	;
	goto L24
L26:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 4)))
	if v47 == int32(0) {
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v51 = l0 + int32(684)
	goto L28
L28:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	v59 = base.AtomicRmwCmpxchg32(m, v51, int32(0), v55, v55|int32(-2147483648))
	if v55 != v59 {
		goto L28
	} else {
		goto L30
	}
L29:
	;
	v62 = l0 + int32(680)
	goto L31
L30:
	;
	goto L29
L31:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	v70 = base.AtomicRmwCmpxchg32(m, v62, int32(0), v66, v66+int32(1))
	if v66 != v70 {
		goto L31
	} else {
		goto L33
	}
L32:
	;
	v72 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v62, v72)
	mBase = m.M
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	if v74&v72 == int32(0) {
		goto L25
	} else {
		goto L34
	}
L33:
	;
	goto L32
L34:
	;
	v80 = v74
	goto L35
L35:
	;
	F___wait(m, v51, int32(0), v80)
	mBase = m.M
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	if v84&int32(2147483647) != 0 {
		v80 = v84
		goto L35
	} else {
		goto L37
	}
L36:
	;
	goto L25
L37:
	;
	goto L36
L38:
	;
	v143 = l0 + int32(780)
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
	if v146 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L39:
	;
	goto L38
L40:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 12, 4)))
	if v98 == int32(0) {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	v102 = l0 + int32(736)
	goto L42
L42:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	v110 = base.AtomicRmwCmpxchg32(m, v102, int32(0), v106, v106|int32(-2147483648))
	if v106 != v110 {
		goto L42
	} else {
		goto L44
	}
L43:
	;
	v113 = l0 + int32(732)
	goto L45
L44:
	;
	goto L43
L45:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
	v121 = base.AtomicRmwCmpxchg32(m, v113, int32(0), v117, v117+int32(1))
	if v117 != v121 {
		goto L45
	} else {
		goto L47
	}
L46:
	;
	v123 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v113, v123)
	mBase = m.M
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	if v125&v123 == int32(0) {
		goto L39
	} else {
		goto L48
	}
L47:
	;
	goto L46
L48:
	;
	v131 = v125
	goto L49
L49:
	;
	F___wait(m, v102, int32(0), v131)
	mBase = m.M
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	if v135&int32(2147483647) != 0 {
		v131 = v135
		goto L49
	} else {
		goto L51
	}
L50:
	;
	goto L39
L51:
	;
	goto L50
L52:
	;
	goto L6
L53:
	;
	goto L52
L54:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 12, 4)))
	if v149 == int32(0) {
		goto L53
	} else {
		goto L55
	}
L55:
	;
	v153 = l0 + int32(792)
	goto L56
L56:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 4)))
	v161 = base.AtomicRmwCmpxchg32(m, v153, int32(0), v157, v157|int32(-2147483648))
	if v157 != v161 {
		goto L56
	} else {
		goto L58
	}
L57:
	;
	v164 = l0 + int32(788)
	goto L59
L58:
	;
	goto L57
L59:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4)))
	v172 = base.AtomicRmwCmpxchg32(m, v164, int32(0), v168, v168+int32(1))
	if v168 != v172 {
		goto L59
	} else {
		goto L61
	}
L60:
	;
	v174 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v164, v174)
	mBase = m.M
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 4)))
	if v176&v174 == int32(0) {
		goto L53
	} else {
		goto L62
	}
L61:
	;
	goto L60
L62:
	;
	v182 = v176
	goto L63
L63:
	;
	F___wait(m, v153, int32(0), v182)
	mBase = m.M
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 4)))
	if v186&int32(2147483647) != 0 {
		v182 = v186
		goto L63
	} else {
		goto L65
	}
L64:
	;
	goto L53
L65:
	;
	goto L64
L66:
	;
	v201 = int32(60)
	v202 = int32(0)
	goto L67
L67:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 540, 4)))
	v205 = v204 + v201
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205-int32(48))), 0, 4)))
	if v208 == int32(0) {
		goto L4
	} else {
		goto L69
	}
L68:
	;
	goto L4
L69:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205-int32(28))), 0, 4)))
	goto L71
L70:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 540, 4)))
	v220 = v219 + v201
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 4)))
	if v223 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L71:
	;
	goto L73
L73:
	;
	goto L70
L74:
	;
	v273 = v202 + int32(1)
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 528, 4)))
	if base.Ui32(v273) < base.Ui32(v274) {
		v201 = v201 + int32(112)
		v202 = v273
		goto L67
	} else {
		goto L88
	}
L75:
	;
	goto L74
L76:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 12, 4)))
	if v226 == int32(0) {
		goto L75
	} else {
		goto L77
	}
L77:
	;
	v230 = v220 + int32(12)
	goto L78
L78:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4)))
	v238 = base.AtomicRmwCmpxchg32(m, v230, int32(0), v234, v234|int32(-2147483648))
	if v234 != v238 {
		goto L78
	} else {
		goto L80
	}
L79:
	;
	v241 = v220 + int32(8)
	goto L81
L80:
	;
	goto L79
L81:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 4)))
	v249 = base.AtomicRmwCmpxchg32(m, v241, int32(0), v245, v245+int32(1))
	if v245 != v249 {
		goto L81
	} else {
		goto L83
	}
L82:
	;
	v251 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v241, v251)
	mBase = m.M
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4)))
	if v253&v251 == int32(0) {
		goto L75
	} else {
		goto L84
	}
L83:
	;
	goto L82
L84:
	;
	v259 = v253
	goto L85
L85:
	;
	F___wait(m, v230, int32(0), v259)
	mBase = m.M
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4)))
	if v263&int32(2147483647) != 0 {
		v259 = v263
		goto L85
	} else {
		goto L87
	}
L86:
	;
	goto L75
L87:
	;
	goto L86
L88:
	;
	goto L68
L89:
	;
	return
L90:
	;
	goto L3
L91:
	;
	goto L2
L92:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 532, 4)))
	v301 = v299
	goto L1
L93:
	;
	v309 = F_my_delete(m, l0+int32(4), int32(16))
	mBase = m.M
	v310 = m.ExcPending
	if v310 != 0 {
		goto L89
	} else {
		goto L96
	}
L94:
	;
	goto L95
L95:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 836, 4)))
	if v311 != 0 {
		goto L97
	} else {
		goto L98
	}
L96:
	;
	goto L95
L97:
	;
	F_my_free(m, v311)
	mBase = m.M
	v313 = m.ExcPending
	if v313 != 0 {
		goto L89
	} else {
		goto L100
	}
L98:
	;
	goto L99
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 532, 4))) = int32(0)
	return
L100:
	;
	goto L99
}
func F__ZN11TDC_element12flush_unusedEb(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = int32(0)
	v12 = l0 + int32(400)
	v13 = F___pthread_mutex_lock(m, v12)
	mBase = m.M
	if l1 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v14 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 1))) = uint8(v14)
	goto L3
L2:
	;
	goto L3
L3:
	;
	v17 = v7 + int32(12)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751904, 0, 4)))
	if v27 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v115 = F___pthread_mutex_unlock(m, v12)
	mBase = m.M
	goto L30
L5:
	;
	v34 = int32(0)
	goto L8
L6:
	;
	goto L7
L7:
	;
	goto L4
L8:
	;
	v41 = v34 << (uint(int32(6)) % 32)
	v42 = int32(27751908)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751908, 0, 4)))
	v45 = F___pthread_mutex_lock(m, v41+v43)
	mBase = m.M
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751908, 0, 4)))
	v50 = l0 + int32(568) + v34*int32(68)
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	if v51 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L7
L10:
	;
	v52 = v41 + v47
	v53 = v51
	goto L13
L11:
	;
	goto L12
L12:
	;
	v99 = F___pthread_mutex_unlock(m, v41+v47)
	mBase = m.M
	v101 = v34 + int32(1)
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751904, 0, 4)))
	if base.Ui32(v101) < base.Ui32(v103) {
		v34 = v101
		goto L8
	} else {
		goto L29
	}
L13:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 12, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4)))
	if v64 != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L12
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 12, 4))) = v63
	goto L17
L16:
	;
	goto L17
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4))) = v64
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 36, 4))) = v67 - int32(1)
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 28, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 24, 4)))
	if v72 != 0 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4))) = v72
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 20, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 16, 4)))
	if v77 != 0 {
		goto L22
	} else {
		goto L23
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 28, 4))) = v71
	goto L18
L20:
	;
	goto L21
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 28, 4))) = v71
	goto L18
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 20, 4))) = v76
	goto L24
L23:
	;
	goto L24
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4))) = v77
	v81 = v53 + int32(8)
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4))) = v82
	if v82 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 12, 4))) = v81
	goto L27
L26:
	;
	goto L27
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v53
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 12, 4))) = v17
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	if v87 != 0 {
		v53 = v87
		goto L13
	} else {
		goto L28
	}
L28:
	;
	goto L14
L29:
	;
	goto L9
L30:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
	if v120 != 0 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	m.G0 = v7 + int32(16)
	return
L32:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 12, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 4)))
	if v122 != 0 {
		goto L35
	} else {
		goto L36
	}
L33:
	;
	goto L34
L34:
	;
	goto L31
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 12, 4))) = v121
	goto L37
L36:
	;
	goto L37
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4))) = v122
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 140, 4)))
	if v125 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	F__ZN19Table_triggers_listD2Ev(m, v125)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	goto L40
L40:
	;
	F__Z8closefrmP5TABLE(m, v120)
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L41
	} else {
		goto L43
	}
L41:
	;
	return
L42:
	;
	goto L40
L43:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
	F__Z17tdc_release_shareP11TABLE_SHARE(m, v130)
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L41
	} else {
		goto L44
	}
L44:
	;
	F_my_free(m, v120)
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L41
	} else {
		goto L45
	}
L45:
	;
	goto L30
}
func F__ZN11event_xid_t9serializeEPcm(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v215 int32
	_ = v215
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	v3 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(16)
	m.G0 = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v21 = int32(10072)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v21)
	v24 = l1 + int32(2)
	v26 = l0 + int32(12)
	if v20 <= v3 {
		v123 = v24
		v124 = l1
		v134 = int32(0)
	} else {
		if v20 != int32(1) {
			v39 = l1
			v40 = v3
			for {
				v49 = int32(2)
				v51 = l0 + v40
				v53 = v51 + int32(12)
				v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))))
				v55 = int32(4)
				v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v54)>>(uint(v55)%32)))), 9692560, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+v49)), 0, 1))) = uint8(v57)
				v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))))
				v62 = int32(15)
				v64 = int32(9692560)
				v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61&v62+v64)), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(3))), 0, 1))) = uint8(v66)
				v69 = v39 + v55
				v71 = v51 + int32(13)
				v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 1))))
				v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v72)>>(uint(v55)%32)))), 9692560, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))) = uint8(v75)
				v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 1))))
				v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79&v62+v64)), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(5))), 0, 1))) = uint8(v84)
				v87 = v40 + v49
				if v20&int32(2147483646) != v87 {
					v39 = v69
					v40 = v87
					continue
				} else {
					break
				}
				break
			}
			v90 = v39 + int32(6)
			if v20&int32(1) == int32(0) {
				v123 = v90
				v124 = v69
				v134 = v20
			} else {
				v95 = v90
				v96 = v69
				v97 = v87
				v106 = v97 + v26
				v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))))
				v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v107)>>(uint(int32(4))%32)))), 9692560, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 1))) = uint8(v110)
				v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))))
				v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112&int32(15)+int32(9692560))), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 3, 1))) = uint8(v117)
				v123 = v95 + int32(2)
				v124 = v95
				v134 = v20
			}
		} else {
			v95 = v24
			v96 = l1
			v97 = v3
			v106 = v97 + v26
			v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))))
			v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v107)>>(uint(int32(4))%32)))), 9692560, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 1))) = uint8(v110)
			v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))))
			v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112&int32(15)+int32(9692560))), 0, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 3, 1))) = uint8(v117)
			v123 = v95 + int32(2)
			v124 = v95
			v134 = v20
		}
	}
	v135 = int32(39)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 1))) = uint8(v135)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 5, 1))) = uint8(v135)
	v139 = int32(22572)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 3, 2))) = uint16(v139)
	v142 = v124 + int32(6)
	v143 = v20 + v18
	if v143 <= v134 {
		v225 = v142
	} else {
		v145 = int32(1)
		v146 = v134 + v145
		if (v143-v134)&v145 != 0 {
			v150 = v134 + v26
			v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))))
			v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v151)>>(uint(int32(4))%32)))), 9692560, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 6, 1))) = uint8(v154)
			v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))))
			v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156&int32(15)+int32(9692560))), 0, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 7, 1))) = uint8(v161)
			v165 = v124 + int32(8)
			v166 = v146
		} else {
			v165 = v142
			v166 = v134
		}
		if v143 == v146 {
			v225 = v165
		} else {
			v174 = v165
			v175 = v143 - v166
			v176 = l0 + v166 + int32(13)
			for {
				v185 = int32(1)
				v186 = v176 - v185
				v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 1))))
				v188 = int32(4)
				v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v187)>>(uint(v188)%32)))), 9692560, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 1))) = uint8(v190)
				v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 1))))
				v195 = int32(15)
				v197 = int32(9692560)
				v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194&v195+v197)), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174+v185)), 0, 1))) = uint8(v199)
				v201 = int32(2)
				v203 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 1))))
				v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v203)>>(uint(v188)%32)))), 9692560, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174+v201)), 0, 1))) = uint8(v206)
				v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 1))))
				v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210&v195+v197)), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174+int32(3))), 0, 1))) = uint8(v215)
				v220 = v174 + v188
				v222 = v175 - v201
				if v222 != 0 {
					v174 = v220
					v175 = v222
					v176 = v176 + v201
					continue
				} else {
					break
				}
				break
			}
			v225 = v220
		}
	}
	v236 = int32(39)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 1))) = uint8(v236)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v19
	v240 = v225 + int32(1)
	v245 = F_snprintf(m, v240, l1-v240+int32(281), int32(8427578), v16)
	mBase = m.M
	v248 = m.ExcPending
	if v248 != 0 {
		return int32(0)
	} else {
		m.G0 = v16 + int32(16)
		return l1
	}
}
func F__ZN12Opt_hints_qb21print_irregular_hintsEP3THDP6String(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int64
	_ = v13
	var v14 int32
	_ = v14
	var v16 int64
	_ = v16
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v59 int64
	_ = v59
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	if v8 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v12 = v8
	v13 = int64(0)
	v14 = int32(0)
	goto L4
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v16)>>(uint(v13)%64)))&int32(1) == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+v14)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 80, 4)))
	v28 = v26 * int32(12)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 27752352, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 27752356, 4)))
	v31 = F__ZN6String6appendEPKcm(m, l2, v29, v30)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v54 = v12
	goto L8
L8:
	;
	v59 = v13 + int64(1)
	if base.Ui64(v59) < base.Ui64(base.I64_extend_i32_u(v54)) {
		v12 = v54
		v13 = v59
		v14 = v14 + int32(4)
		goto L4
	} else {
		goto L16
	}
L9:
	;
	return
L10:
	;
	v35 = F__ZN6String6appendEPKcm(m, l2, int32(8897850), int32(1))
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4)))
	m.T0[v38].(func(*base.Module, int32, int32, int32))(m, l0, l1, l2)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L9
	} else {
		goto L12
	}
L12:
	;
	v43 = F__ZN6String6appendEPKcm(m, l2, int32(8931046), int32(1))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L9
	} else {
		goto L13
	}
L13:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	m.T0[v46].(func(*base.Module, int32, int32, int32))(m, v25, l1, l2)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L9
	} else {
		goto L14
	}
L14:
	;
	v51 = F__ZN6String6appendEPKcm(m, l2, int32(8930955), int32(2))
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L9
	} else {
		goto L15
	}
L15:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v54 = v53
	goto L8
L16:
	;
	goto L5
}
func F__ZN12TC_LOG_DUMMY13log_and_orderEP3THDybbb(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32) int32 {
	return int32(1)
}
func F__ZN12_GLOBAL__N_115IndexLevelStats13analyze_levelEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v14 int64
	_ = v14
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v223 int32
	_ = v223
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v298 int32
	_ = v298
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v405 int32
	_ = v405
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v443 int64
	_ = v443
	var v447 int32
	_ = v447
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v458 int32
	_ = v458
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v481 int32
	_ = v481
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v489 int32
	_ = v489
	var v493 int64
	_ = v493
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v496 int64
	_ = v496
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v541 int32
	_ = v541
	var v544 int32
	_ = v544
	var v546 int32
	_ = v546
	var v562 int32
	_ = v562
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v593 int32
	_ = v593
	var v594 int32
	_ = v594
	var v595 int32
	_ = v595
	var v596 int32
	_ = v596
	var v599 int32
	_ = v599
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v602 int32
	_ = v602
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v615 int32
	_ = v615
	var v617 int32
	_ = v617
	var v633 int64
	_ = v633
	var v636 int32
	_ = v636
	var v637 int32
	_ = v637
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v643 int32
	_ = v643
	var v649 int32
	_ = v649
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v652 int32
	_ = v652
	var v657 int32
	_ = v657
	var v658 int32
	_ = v658
	var v664 int32
	_ = v664
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v670 int32
	_ = v670
	var v672 int32
	_ = v672
	var v674 int32
	_ = v674
	var v677 int32
	_ = v677
	var v696 int32
	_ = v696
	var v698 int32
	_ = v698
	var v714 int32
	_ = v714
	var v715 int32
	_ = v715
	var v716 int64
	_ = v716
	var v723 int32
	_ = v723
	var v724 int32
	_ = v724
	var v725 int32
	_ = v725
	var v748 int32
	_ = v748
	var v750 int32
	_ = v750
	var v753 int32
	_ = v753
	var v757 int32
	_ = v757
	var v767 int32
	_ = v767
	var v768 int32
	_ = v768
	var v772 int32
	_ = v772
	var v775 int32
	_ = v775
	var v778 int32
	_ = v778
	var v781 int32
	_ = v781
	var v783 int32
	_ = v783
	var v784 int32
	_ = v784
	var v785 int32
	_ = v785
	var v786 int32
	_ = v786
	var v790 int32
	_ = v790
	var v791 int32
	_ = v791
	var v797 int32
	_ = v797
	var v800 int32
	_ = v800
	var v802 int32
	_ = v802
	var v803 int32
	_ = v803
	var v816 int32
	_ = v816
	var v817 int32
	_ = v817
	var v821 int32
	_ = v821
	var v822 int32
	_ = v822
	var v830 int32
	_ = v830
	var v842 int32
	_ = v842
	var v843 int32
	_ = v843
	var v847 int32
	_ = v847
	var v848 int32
	_ = v848
	var v867 int32
	_ = v867
	var v877 int32
	_ = v877
	var v878 int32
	_ = v878
	var v882 int32
	_ = v882
	var v883 int32
	_ = v883
	var v886 int32
	_ = v886
	var v889 int32
	_ = v889
	var v890 int32
	_ = v890
	var v891 int32
	_ = v891
	var v892 int32
	_ = v892
	var v896 int32
	_ = v896
	var v897 int32
	_ = v897
	var v903 int32
	_ = v903
	var v907 int32
	_ = v907
	var v909 int32
	_ = v909
	var v910 int32
	_ = v910
	var v920 int32
	_ = v920
	var v921 int32
	_ = v921
	var v925 int32
	_ = v925
	var v926 int32
	_ = v926
	var v934 int32
	_ = v934
	var v936 int32
	_ = v936
	var v938 int32
	_ = v938
	var v949 int32
	_ = v949
	var v950 int32
	_ = v950
	var v956 int32
	_ = v956
	var v976 int32
	_ = v976
	var v997 int32
	_ = v997
	var v1011 int64
	_ = v1011
	var v1014 int32
	_ = v1014
	var v1017 int32
	_ = v1017
	var v1018 int32
	_ = v1018
	var v1023 int32
	_ = v1023
	var v1026 int32
	_ = v1026
	var v1029 int32
	_ = v1029
	var v1044 int64
	_ = v1044
	var v1047 int32
	_ = v1047
	var v1048 int32
	_ = v1048
	var v1050 int32
	_ = v1050
	var v1051 int32
	_ = v1051
	var v1054 int32
	_ = v1054
	var v1060 int32
	_ = v1060
	var v1061 int32
	_ = v1061
	var v1062 int32
	_ = v1062
	var v1063 int32
	_ = v1063
	var v1068 int32
	_ = v1068
	var v1069 int32
	_ = v1069
	var v1075 int32
	_ = v1075
	var v1076 int32
	_ = v1076
	var v1077 int32
	_ = v1077
	var v1102 int32
	_ = v1102
	var v1103 int32
	_ = v1103
	var v1104 int32
	_ = v1104
	var v1109 int32
	_ = v1109
	var v1113 int32
	_ = v1113
	var v1114 int32
	_ = v1114
	var v1115 int32
	_ = v1115
	var v1116 int32
	_ = v1116
	var v1131 int32
	_ = v1131
	var v1133 int32
	_ = v1133
	var v1134 int32
	_ = v1134
	var v1137 int32
	_ = v1137
	var v1139 int64
	_ = v1139
	var v1141 int32
	_ = v1141
	var v1142 int32
	_ = v1142
	var v1148 int32
	_ = v1148
	var v1149 int32
	_ = v1149
	var v1163 int32
	_ = v1163
	var v1174 int32
	_ = v1174
	var v1175 int32
	_ = v1175
	var v1176 int32
	_ = v1176
	var v1195 int32
	_ = v1195
	var v1197 int32
	_ = v1197
	var v1247 int32
	_ = v1247
	v2 = int32(0)
	v14 = int64(0)
	v17, v17__h = 0x0, 0x0
	v20 = m.G0
	v22 = v20 - int32(128)
	m.G0 = v22
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 48, 8))) = v14
	base.Simd_p_v128_store(m, v22, int32(32), v17, v17__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 64, 8))) = v14
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 56, 8))) = int64(34359738368)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 72, 4))) = v2
	base.Simd_p_v128_store(m, v22, int32(80), v17, v17__h)
	base.Simd_p_v128_store(m, v22, int32(96), v17, v17__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 112, 4))) = v2
	base.Simd_p_v128_store(m, v22, int32(16), v17, v17__h)
	goto L1
L1:
	;
	v43 = int32(0)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 28, 4)))
	v51 = int32(base.Ui32(v45)>>(uint(int32(10))%32))&int32(1023) + int32(4)
	v55 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v43, v51<<(uint(int32(2))%32), v43)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L3
	} else {
		goto L5
	}
L3:
	;
	m.ExcPending = 0
	m.G0 = v22
	F__ZSt9terminatev(m)
	mBase = m.M
	v1247 = m.ExcPending
	if v1247 != 0 {
		goto L204
	} else {
		goto L205
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 124, 4))) = v55
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(36))), 0, 4)))
	v75 = v51 << (uint(int32(1)) % 32)
	v79 = (v75 + int32(6)) & int32(8184)
	v80 = v73 + v79
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(24))), 0, 4)))
	if base.Ui32(v83) < base.Ui32(v80) {
		goto L10
	} else {
		goto L11
	}
L5:
	;
	if v55 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8, 0, 4)))
	v69 = v60
	goto L4
L7:
	;
	goto L8
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4))) = v55
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4))) = v55
	v69 = v55
	goto L4
L9:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 124, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 8, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106+int32(24))), 0, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106+int32(36))), 0, 4)))
	v113 = v112 + v79
	if base.Ui32(v109) < base.Ui32(v113) {
		goto L15
	} else {
		goto L16
	}
L10:
	;
	v86 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v55, v75)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L3
	} else {
		goto L13
	}
L11:
	;
	v94 = v69
	v95 = v73
	v96 = v80
	goto L12
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94+int32(36))), 0, 4))) = v96
	v104 = v94 + v95
	goto L9
L13:
	;
	if v86 == int32(0) {
		v104 = int32(0)
		goto L9
	} else {
		goto L14
	}
L14:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(36))), 0, 4)))
	v94 = v86
	v95 = v92
	v96 = v92 + v79
	goto L12
L15:
	;
	v115 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v105, v75)
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L3
	} else {
		goto L18
	}
L16:
	;
	v121 = v106
	v122 = v112
	v123 = v113
	goto L17
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+int32(36))), 0, 4))) = v123
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 2))) = uint16(v51)
	v128 = v121 + v122
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 2))) = uint16(v51)
	v132 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v135 = F__ZL19btr_pcur_open_levelP10btr_pcur_tmP5mtr_tP12dict_index_t(m, v22+int32(16), v132, v133, v134)
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L3
	} else {
		goto L20
	}
L18:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115+int32(36))), 0, 4)))
	v121 = v115
	v122 = v119
	v123 = v119 + v79
	goto L17
L19:
	;
	v1174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 124, 4)))
	v1175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1174)), 8, 4)))
	if v1175 != 0 {
		goto L197
	} else {
		goto L198
	}
L20:
	;
	if v135 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v1163 = v2
	goto L19
L22:
	;
	goto L23
L23:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4)))
	v138 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 64, 4))) = v138
	v142 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137-int32(2))), 0, 2))))
	v143 = int32(8)
	v149 = (v142<<(uint(v143)%32) | int32(base.Ui32(v142)>>(uint(v143)%32))) & int32(65535)
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v155 = v137 & (v138 - v153)
	v156 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 42, 1))))
	if v156 < v138 {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 28, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 168, 4)))
	v187 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 42, 1))))
	v188 = v166 + v155
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4))) = v188
	v190 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
	if int32(0) <= v187 {
		goto L33
	} else {
		goto L34
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4))) = int32(0)
	v1163 = v2
	goto L19
L26:
	;
	if v142 == int32(0) {
		goto L25
	} else {
		goto L29
	}
L27:
	;
	v166 = v149
	v167 = int32(116)
	goto L28
L28:
	;
	if base.Ui32(v166) < base.Ui32(v167) {
		goto L25
	} else {
		goto L30
	}
L29:
	;
	v166 = (v153 - int32(1)) & (v149 + v137)
	v167 = int32(112)
	goto L28
L30:
	;
	v171 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155+int32(40))), 0, 2))))
	v172 = int32(8)
	if base.Ui32(v166) <= base.Ui32((v171<<(uint(v172)%32)|int32(base.Ui32(v171)>>(uint(v172)%32)))&int32(65535)) {
		goto L24
	} else {
		goto L31
	}
L31:
	;
	goto L25
L32:
	;
	v333 = v313
	v334 = v314
	v339 = v2
	v341 = int32(0)
	v342 = v2
	v345 = v104
	v348 = v128
	goto L62
L33:
	;
	v195 = int32(-6)
	goto L35
L34:
	;
	v195 = int32(-5)
	goto L35
L35:
	;
	v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188+v195)), 0, 1))))
	if v197&int32(16) != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	if v190&int32(65535) != 0 {
		v313 = v188
		v314 = v153
		goto L32
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	if v190&int32(65535) == int32(0) {
		v313 = v188
		v314 = v153
		goto L32
	} else {
		goto L59
	}
L39:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v205 = v188
	v206 = v153
	goto L40
L40:
	;
	v223 = v206 + int32(65535)
	if v223&v205&int32(65531) == int32(112) {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	v313 = v292
	v314 = v293
	goto L32
L42:
	;
	v298 = v291 & v292
	switch v298&int32(65535) - int32(99) {
	case 0, 2:
		v205 = v292
		v206 = v293
		goto L40
	default:
		goto L57
	}
L43:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 28, 4)))
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 168, 4)))
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 12, 4)))
	if v231 == int32(-1) {
		v313 = v205
		v314 = v206
		goto L32
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	v244 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 64, 4))) = v244
	v248 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205-int32(2))), 0, 2))))
	v249 = int32(8)
	v255 = (v248<<(uint(v249)%32) | int32(base.Ui32(v248)>>(uint(v249)%32))) & int32(65535)
	v259 = v205 & (v244 - v206)
	v260 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 42, 1))))
	if v260 < v244 {
		goto L51
	} else {
		goto L52
	}
L46:
	;
	v237 = F__Z26btr_pcur_move_to_next_pageP10btr_pcur_tP5mtr_tb(m, v22+int32(16), v202, int32(0))
	mBase = m.M
	v238 = m.ExcPending
	if v238 != 0 {
		goto L3
	} else {
		goto L47
	}
L47:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4)))
	if v237 != 0 {
		v313 = v241
		v314 = v240
		goto L32
	} else {
		goto L48
	}
L48:
	;
	v291 = v240 + int32(65535)
	v292 = v241
	v293 = v240
	goto L42
L49:
	;
	v289 = v270 + v259
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4))) = v289
	v291 = v223
	v292 = v289
	v293 = v206
	goto L42
L50:
	;
	v286 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4))) = v286
	v313 = v286
	v314 = v206
	goto L32
L51:
	;
	if v248 == int32(0) {
		goto L50
	} else {
		goto L54
	}
L52:
	;
	v270 = v255
	v271 = int32(116)
	goto L53
L53:
	;
	if base.Ui32(v270) < base.Ui32(v271) {
		goto L50
	} else {
		goto L55
	}
L54:
	;
	v270 = (v206 - int32(1)) & (v205 + v255)
	v271 = int32(112)
	goto L53
L55:
	;
	v275 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259+int32(40))), 0, 2))))
	v276 = int32(8)
	if base.Ui32(v270) <= base.Ui32((v275<<(uint(v276)%32)|int32(base.Ui32(v275)>>(uint(v276)%32)))&int32(65535)) {
		goto L49
	} else {
		goto L56
	}
L56:
	;
	goto L50
L57:
	;
	if v298&int32(65531) == int32(112) {
		v205 = v292
		v206 = v293
		goto L40
	} else {
		goto L58
	}
L58:
	;
	goto L41
L59:
	;
	v1163 = v2
	goto L19
L60:
	;
	if v997 == int32(0) {
		goto L175
	} else {
		goto L176
	}
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4))) = int32(0)
	v997 = v976
	goto L60
L62:
	;
	v350 = int32(65535)
	v352 = (v334 + v350) & v333
	switch v352&v350 - int32(99) {
	case 0, 2:
		v997 = v339
		goto L60
	default:
		goto L64
	}
L63:
	;
	v976 = v778
	goto L61
L64:
	;
	if v352&int32(65531) == int32(112) {
		v997 = v339
		goto L60
	} else {
		goto L65
	}
L65:
	;
	v363 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333-int32(2))), 0, 2))))
	v364 = int32(8)
	v370 = (v363<<(uint(v364)%32) | int32(base.Ui32(v363)>>(uint(v364)%32))) & int32(65535)
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 28, 4)))
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 168, 4)))
	v374 = int32(0)
	v376 = (v374 - v334) & v333
	v377 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 42, 1))))
	if v377 < v374 {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	v410 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 42, 1))))
	v412 = base.B2i32(int32(0) <= v410)
	v413 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
	if v413 != 0 {
		goto L78
	} else {
		goto L79
	}
L67:
	;
	v380 = int32(0)
	if v363 == v380 {
		v409 = v380
		goto L66
	} else {
		goto L70
	}
L68:
	;
	v388 = v370
	v389 = int32(116)
	goto L69
L69:
	;
	if base.Ui32(v388) < base.Ui32(v389) {
		v409 = int32(0)
		goto L66
	} else {
		goto L71
	}
L70:
	;
	v388 = (v334 - int32(1)) & (v370 + v333)
	v389 = int32(112)
	goto L69
L71:
	;
	v396 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376+int32(40))), 0, 2))))
	v397 = int32(8)
	if base.Ui32(v388) <= base.Ui32((v396<<(uint(v397)%32)|int32(base.Ui32(v396)>>(uint(v397)%32)))&int32(65535)) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v405 = v388 + v376
	goto L74
L73:
	;
	v405 = int32(0)
	goto L74
L74:
	;
	v409 = v405
	goto L66
L75:
	;
	v778 = v339 + int32(1)
	if int32(0) <= v410 {
		goto L129
	} else {
		goto L130
	}
L76:
	;
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 28, 4)))
	v441 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v333, v432, v345, v433, int32(base.Ui32(v434)>>(uint(int32(10))%32))&int32(1023), v22+int32(124))
	mBase = m.M
	v442 = m.ExcPending
	if v442 != 0 {
		goto L3
	} else {
		goto L88
	}
L77:
	;
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 32, 4)))
	v432 = v426
	v433 = int32(base.Ui32(v427)>>(uint(int32(20))%32)) & int32(1023)
	goto L76
L78:
	;
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v413 != 0 {
		v432 = v424
		v433 = int32(0)
		goto L76
	} else {
		goto L87
	}
L79:
	;
	v415 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744925, 0, 1))))
	if v415 != 0 {
		goto L78
	} else {
		goto L80
	}
L80:
	;
	if int32(0) <= v410 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v418 = int32(-6)
	goto L83
L82:
	;
	v418 = int32(-5)
	goto L83
L83:
	;
	v420 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333+v418)), 0, 1))))
	if v420&int32(32) != 0 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v767 = v342
	v768 = v341
	v772 = v345
	v775 = v348
	goto L75
L85:
	;
	goto L86
L86:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v426 = v423
	goto L77
L87:
	;
	v426 = v424
	goto L77
L88:
	;
	v443 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v443 + int64(1)
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v447 == int32(0) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	if v341 == int32(0) {
		goto L99
	} else {
		goto L100
	}
L90:
	;
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v451 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 29, 2))))
	if v451&int32(4092) == int32(0) {
		goto L89
	} else {
		goto L91
	}
L91:
	;
	v458 = int32(0)
	v462 = v458
	v464 = v458
	v465 = v441 + int32(6)
	v467 = v450
	v468 = v458
	goto L92
L92:
	;
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467)), 40, 4)))
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481+v462)), 0, 4)))
	v484 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 1, 1))))
	if v484&int32(1) == int32(0) {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	goto L89
L94:
	;
	v489 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 0, 2))))
	v493 = base.I64_extend_i32_u(base.B2i32(int32(-16385) < v489))
	goto L96
L95:
	;
	v493 = int64(0)
	goto L96
L96:
	;
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v495 = v494 + v464
	v496 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 0, 8))) = v496 + v493
	v506 = v468 + int32(1)
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 28, 4)))
	if base.Ui32(v506) < base.Ui32(int32(base.Ui32(v508)>>(uint(int32(10))%32))&int32(1023)) {
		v462 = v462 + int32(12)
		v464 = v464 + int32(8)
		v465 = v465 + int32(2)
		v467 = v507
		v468 = v506
		goto L92
	} else {
		goto L97
	}
L97:
	;
	goto L93
L98:
	;
	v750 = int32(0)
	if v342 == v750 {
		goto L125
	} else {
		goto L126
	}
L99:
	;
	v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v536 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 29, 2))))
	if v536&int32(4092) == int32(0) {
		v748 = v348
		goto L98
	} else {
		goto L102
	}
L100:
	;
	goto L101
L101:
	;
	v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v579 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
	if v579 != 0 {
		goto L106
	} else {
		goto L107
	}
L102:
	;
	v541 = int32(0)
	v544 = v541
	v546 = v541
	goto L103
L103:
	;
	v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562+v544)), 0, 8))) = int64(1)
	v569 = v546 + int32(1)
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 28, 4)))
	if base.Ui32(v569) < base.Ui32(int32(base.Ui32(v571)>>(uint(int32(10))%32))&int32(1023)) {
		v544 = v544 + int32(8)
		v546 = v569
		goto L103
	} else {
		goto L105
	}
L104:
	;
	v748 = v348
	goto L98
L105:
	;
	goto L104
L106:
	;
	v585 = int32(0)
	goto L108
L107:
	;
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578)), 32, 4)))
	v585 = int32(base.Ui32(v580)>>(uint(int32(20))%32)) & int32(1023)
	goto L108
L108:
	;
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578)), 28, 4)))
	v593 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v341, v578, v348, v585, int32(base.Ui32(v586)>>(uint(int32(10))%32))&int32(1023), v22+int32(124))
	mBase = m.M
	v594 = m.ExcPending
	if v594 != 0 {
		goto L3
	} else {
		goto L109
	}
L109:
	;
	v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v596 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v599 = F__Z11cmp_rec_recPKhS0_PKtS2_PK12dict_index_tbPm(m, v341, v333, v593, v441, v595, v596, v22+int32(12))
	mBase = m.M
	v600 = m.ExcPending
	if v600 != 0 {
		goto L3
	} else {
		goto L110
	}
L110:
	;
	v601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v601)), 28, 4)))
	v606 = int32(base.Ui32(v602)>>(uint(int32(10))%32)) & int32(1023)
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v608 == int32(0) {
		v674 = v607
		v677 = v606
		goto L111
	} else {
		goto L112
	}
L111:
	;
	if base.Ui32(v677) <= base.Ui32(v674) {
		v748 = v593
		goto L98
	} else {
		goto L121
	}
L112:
	;
	if base.Ui32(v606) <= base.Ui32(v607) {
		v674 = v607
		v677 = v606
		goto L111
	} else {
		goto L113
	}
L113:
	;
	v615 = v607
	v617 = v607 * int32(80)
	goto L114
L114:
	;
	v633 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v637 = v636 + v617
	v639 = v637 + int32(4)
	v640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 0, 4)))
	v643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v637+int32(8))), 0, 4)))
	if base.Ui32(v643) <= base.Ui32(v640) {
		goto L116
	} else {
		goto L117
	}
L115:
	;
	v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	v674 = v672
	v677 = v670
	goto L111
L116:
	;
	F__ZN17small_vector_base9grow_by_1EPvm(m, v637, v637+int32(16), int32(8))
	mBase = m.M
	v649 = m.ExcPending
	if v649 != 0 {
		goto L3
	} else {
		goto L119
	}
L117:
	;
	v651 = v640
	goto L118
L118:
	;
	v652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v637)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652+v651<<(uint(int32(3))%32))), 0, 8))) = v633 - int64(2)
	v657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 0, 4)))
	v658 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 0, 4))) = v657 + v658
	v664 = v615 + v658
	v665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665)), 28, 4)))
	v670 = int32(base.Ui32(v666)>>(uint(int32(10))%32)) & int32(1023)
	if base.Ui32(v664) < base.Ui32(v670) {
		v615 = v664
		v617 = v617 + int32(80)
		goto L114
	} else {
		goto L120
	}
L119:
	;
	v650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 0, 4)))
	v651 = v650
	goto L118
L120:
	;
	goto L115
L121:
	;
	v696 = v674
	v698 = v674 << (uint(int32(3)) % 32)
	goto L122
L122:
	;
	v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v715 = v714 + v698
	v716 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715)), 0, 8))) = v716 + int64(1)
	v723 = v696 + int32(1)
	v724 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v725 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 28, 4)))
	if base.Ui32(v723) < base.Ui32(int32(base.Ui32(v725)>>(uint(int32(10))%32))&int32(1023)) {
		v696 = v723
		v698 = v698 + int32(8)
		goto L122
	} else {
		goto L124
	}
L123:
	;
	v748 = v593
	goto L98
L124:
	;
	goto L123
L125:
	;
	v767 = v750
	v768 = v333
	v772 = v441
	v775 = v748
	goto L75
L126:
	;
	goto L127
L127:
	;
	v753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	F__ZN5mtr_t21rollback_to_savepointEmm(m, v753, v342, v342+int32(1))
	mBase = m.M
	v757 = m.ExcPending
	if v757 != 0 {
		goto L3
	} else {
		goto L128
	}
L128:
	;
	v767 = v750
	v768 = v333
	v772 = v441
	v775 = v748
	goto L75
L129:
	;
	v781 = int32(116)
	goto L131
L130:
	;
	v781 = int32(112)
	goto L131
L131:
	;
	v783 = base.B2i32(v409 == v372+v781)
	if v409 == v372+v781 {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	v784 = v778
	goto L134
L133:
	;
	v784 = v339
	goto L134
L134:
	;
	v785 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4)))
	v786 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 64, 4))) = v786
	v790 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785-int32(2))), 0, 2))))
	v791 = int32(8)
	v797 = (v790<<(uint(v791)%32) | int32(base.Ui32(v790)>>(uint(v791)%32))) & int32(65535)
	v800 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v802 = v785 & (v786 - v800)
	v803 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v802)), 42, 1))))
	if v783 == v786 {
		goto L137
	} else {
		goto L138
	}
L135:
	;
	goto L63
L136:
	;
	v333 = v949
	v334 = v950
	v339 = v784
	v341 = v768
	v342 = v956
	v345 = v772
	v348 = v775
	goto L62
L137:
	;
	if v803 < int32(0) {
		goto L140
	} else {
		goto L141
	}
L138:
	;
	goto L139
L139:
	;
	if v803 < int32(0) {
		goto L146
	} else {
		goto L147
	}
L140:
	;
	if v790 == int32(0) {
		v976 = v339
		goto L61
	} else {
		goto L143
	}
L141:
	;
	v816 = v797
	v817 = int32(116)
	goto L142
L142:
	;
	if base.Ui32(v816) < base.Ui32(v817) {
		v976 = v339
		goto L61
	} else {
		goto L144
	}
L143:
	;
	v816 = (v800 - int32(1)) & (v797 + v785)
	v817 = int32(112)
	goto L142
L144:
	;
	v821 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v802+int32(40))), 0, 2))))
	v822 = int32(8)
	if base.Ui32((v821<<(uint(v822)%32)|int32(base.Ui32(v821)>>(uint(v822)%32)))&int32(65535)) < base.Ui32(v816) {
		v976 = v339
		goto L61
	} else {
		goto L145
	}
L145:
	;
	v830 = v816 + v802
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4))) = v830
	v949 = v830
	v950 = v800
	v956 = v767
	goto L136
L146:
	;
	if v790 == int32(0) {
		goto L135
	} else {
		goto L149
	}
L147:
	;
	v842 = v797
	v843 = int32(116)
	goto L148
L148:
	;
	if base.Ui32(v842) < base.Ui32(v843) {
		goto L135
	} else {
		goto L150
	}
L149:
	;
	v842 = (v800 - int32(1)) & (v797 + v785)
	v843 = int32(112)
	goto L148
L150:
	;
	v847 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v802+int32(40))), 0, 2))))
	v848 = int32(8)
	if base.Ui32((v847<<(uint(v848)%32)|int32(base.Ui32(v847)>>(uint(v848)%32)))&int32(65535)) < base.Ui32(v842) {
		v976 = v778
		goto L61
	} else {
		goto L151
	}
L151:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4))) = v842 + v802
	v867 = v767
	goto L152
L152:
	;
	v877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v878 = int32(0)
	v882 = base.B2i32(v867 == v878) & base.B2i32(v768 != v878)
	if v882 != 0 {
		goto L154
	} else {
		goto L155
	}
L153:
	;
	v949 = v934
	v950 = v907
	v956 = v886
	goto L136
L154:
	;
	v883 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v877)), 24, 4)))
	v886 = v883 - int32(1)
	goto L156
L155:
	;
	v886 = v867
	goto L156
L156:
	;
	v889 = F__Z26btr_pcur_move_to_next_pageP10btr_pcur_tP5mtr_tb(m, v22+int32(16), v877, v882)
	mBase = m.M
	v890 = m.ExcPending
	if v890 != 0 {
		goto L3
	} else {
		goto L157
	}
L157:
	;
	if v889 != 0 {
		goto L158
	} else {
		goto L159
	}
L158:
	;
	v997 = v784
	goto L60
L159:
	;
	goto L160
L160:
	;
	v891 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4)))
	v892 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 64, 4))) = v892
	v896 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v891-int32(2))), 0, 2))))
	v897 = int32(8)
	v903 = (v896<<(uint(v897)%32) | int32(base.Ui32(v896)>>(uint(v897)%32))) & int32(65535)
	v907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v909 = v891 & (v892 - v907)
	v910 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v909)), 42, 1))))
	if v910 < v892 {
		goto L161
	} else {
		goto L162
	}
L161:
	;
	if v896 == int32(0) {
		goto L164
	} else {
		goto L165
	}
L162:
	;
	v920 = v903
	v921 = int32(116)
	goto L163
L163:
	;
	if base.Ui32(v920) < base.Ui32(v921) {
		goto L167
	} else {
		goto L168
	}
L164:
	;
	v976 = v784
	goto L61
L165:
	;
	goto L166
L166:
	;
	v920 = (v907 - int32(1)) & (v903 + v891)
	v921 = int32(112)
	goto L163
L167:
	;
	v976 = v784
	goto L61
L168:
	;
	goto L169
L169:
	;
	v925 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v909+int32(40))), 0, 2))))
	v926 = int32(8)
	if base.Ui32((v925<<(uint(v926)%32)|int32(base.Ui32(v925)>>(uint(v926)%32)))&int32(65535)) < base.Ui32(v920) {
		goto L170
	} else {
		goto L171
	}
L170:
	;
	v976 = v784
	goto L61
L171:
	;
	goto L172
L172:
	;
	v934 = v920 + v909
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4))) = v934
	v936 = int32(65535)
	v938 = (v907 + v936) & v934
	switch v938&v936 - int32(99) {
	case 0, 2:
		v867 = v886
		goto L152
	default:
		goto L173
	}
L173:
	;
	if v938&int32(65531) == int32(112) {
		v867 = v886
		goto L152
	} else {
		goto L174
	}
L174:
	;
	goto L153
L175:
	;
	v1163 = int32(1)
	goto L19
L176:
	;
	goto L177
L177:
	;
	v1011 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	if v1011 == int64(0) {
		goto L178
	} else {
		goto L179
	}
L178:
	;
	v1102 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
	if v1102 != 0 {
		v1163 = v997
		goto L19
	} else {
		goto L189
	}
L179:
	;
	v1014 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v1014 == int32(0) {
		goto L178
	} else {
		goto L180
	}
L180:
	;
	v1017 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v1018 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1017)), 29, 2))))
	if v1018&int32(4092) == int32(0) {
		goto L178
	} else {
		goto L181
	}
L181:
	;
	v1023 = int32(0)
	v1026 = v1023
	v1029 = v1023
	goto L182
L182:
	;
	v1044 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v1047 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v1048 = v1047 + v1026
	v1050 = v1048 + int32(4)
	v1051 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1050)), 0, 4)))
	v1054 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1048+int32(8))), 0, 4)))
	if base.Ui32(v1054) <= base.Ui32(v1051) {
		goto L184
	} else {
		goto L185
	}
L183:
	;
	goto L178
L184:
	;
	F__ZN17small_vector_base9grow_by_1EPvm(m, v1048, v1048+int32(16), int32(8))
	mBase = m.M
	v1060 = m.ExcPending
	if v1060 != 0 {
		goto L3
	} else {
		goto L187
	}
L185:
	;
	v1062 = v1051
	goto L186
L186:
	;
	v1063 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1048)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063+v1062<<(uint(int32(3))%32))), 0, 8))) = v1044 - int64(1)
	v1068 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1050)), 0, 4)))
	v1069 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1050)), 0, 4))) = v1068 + v1069
	v1075 = v1029 + v1069
	v1076 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v1077 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1076)), 28, 4)))
	if base.Ui32(v1075) < base.Ui32(int32(base.Ui32(v1077)>>(uint(int32(10))%32))&int32(1023)) {
		v1026 = v1026 + int32(80)
		v1029 = v1075
		goto L182
	} else {
		goto L188
	}
L187:
	;
	v1061 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1050)), 0, 4)))
	v1062 = v1061
	goto L186
L188:
	;
	goto L183
L189:
	;
	v1103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v1104 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1103)), 29, 2))))
	if v1104&int32(4092) == int32(0) {
		v1163 = v997
		goto L19
	} else {
		goto L190
	}
L190:
	;
	v1109 = int32(0)
	v1113 = v1109
	v1114 = v1103
	v1115 = v1109
	v1116 = v1109
	goto L191
L191:
	;
	v1131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1114)), 40, 4)))
	v1133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1131+v1113)), 0, 4)))
	v1134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1133)), 1, 1))))
	if v1134&int32(1) != 0 {
		goto L193
	} else {
		goto L194
	}
L192:
	;
	v1163 = v997
	goto L19
L193:
	;
	v1137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v1139 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1137+v1115)), 0, 8))) = v1139
	v1141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v1142 = v1141
	goto L195
L194:
	;
	v1142 = v1114
	goto L195
L195:
	;
	v1148 = v1116 + int32(1)
	v1149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1142)), 28, 4)))
	if base.Ui32(v1148) < base.Ui32(int32(base.Ui32(v1149)>>(uint(int32(10))%32))&int32(1023)) {
		v1113 = v1113 + int32(12)
		v1114 = v1142
		v1115 = v1115 + int32(8)
		v1116 = v1148
		goto L191
	} else {
		goto L196
	}
L196:
	;
	goto L192
L197:
	;
	v1176 = v1175
	goto L200
L198:
	;
	goto L199
L199:
	;
	m.G0 = v22 + int32(128)
	return v1163
L200:
	;
	v1195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1176)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v1174, v1176)
	mBase = m.M
	v1197 = m.ExcPending
	if v1197 != 0 {
		goto L3
	} else {
		goto L202
	}
L201:
	;
	goto L199
L202:
	;
	if v1195 != 0 {
		v1176 = v1195
		goto L200
	} else {
		goto L203
	}
L203:
	;
	goto L201
L204:
	;
	return int32(0)
L205:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN13Sql_conditionD2Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 1))))
	if v3 == int32(1) {
		v6 = m.G0
		v7 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 1))) = uint8(v7)
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 4)))
		F_my_free(m, v9)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			m.ExcPending = 0
			m.G0 = v6
			F__ZSt9terminatev(m)
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			F__ZN19Sql_condition_itemsD2Ev(m, l0+int32(20))
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return
			} else {
				return
			}
		}
	} else {
		F__ZN19Sql_condition_itemsD2Ev(m, l0+int32(20))
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return
		} else {
			return
		}
	}
}
func F__ZN13Statement_map6insertEP3THDP9Statement(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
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
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = F_my_hash_insert(m, l0, l1)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		if v10 != 0 {
			if l1 != 0 {
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
				m.T0[v15].(func(*base.Module, int32))(m, l1)
				mBase = m.M
				v17 = m.ExcPending
				if v17 != 0 {
					return int32(0)
				} else {
					v19 = int32(0)
					F_my_error(m, int32(1041), v19, v19)
					mBase = m.M
					v22 = m.ExcPending
					if v22 != 0 {
						return int32(0)
					} else {
						v73 = int32(1)
						m.G0 = v8 + int32(16)
						return v73
					}
				}
			} else {
				v19 = int32(0)
				F_my_error(m, int32(1041), v19, v19)
				mBase = m.M
				v22 = m.ExcPending
				if v22 != 0 {
					return int32(0)
				} else {
					v73 = int32(1)
					m.G0 = v8 + int32(16)
					return v73
				}
			}
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
			if v23 == int32(0) {
				v38 = F___pthread_mutex_lock(m, int32(27406696))
				mBase = m.M
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398352, 0, 4)))
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398348, 0, 4)))
				if base.Ui32(v40) < base.Ui32(v42) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398352, 0, 4))) = v40 + int32(1)
					v70 = F___pthread_mutex_unlock(m, int32(27406696))
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))) = l1
					v73 = int32(0)
					m.G0 = v8 + int32(16)
					return v73
				} else {
					v45 = F___pthread_mutex_unlock(m, int32(27406696))
					mBase = m.M
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398348, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v47
					F_my_error(m, int32(1461), int32(0), v8)
					mBase = m.M
					v52 = m.ExcPending
					if v52 != 0 {
						return int32(0)
					} else {
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
						if v53 == int32(0) {
							v61 = F_my_hash_delete(m, l0, l1)
							mBase = m.M
							v62 = m.ExcPending
							if v62 != 0 {
								return int32(0)
							} else {
								v73 = int32(1)
								m.G0 = v8 + int32(16)
								return v73
							}
						} else {
							v58 = F_my_hash_delete(m, l0-int32(-64), l1)
							mBase = m.M
							v59 = m.ExcPending
							if v59 != 0 {
								return int32(0)
							} else {
								v61 = F_my_hash_delete(m, l0, l1)
								mBase = m.M
								v62 = m.ExcPending
								if v62 != 0 {
									return int32(0)
								} else {
									v73 = int32(1)
									m.G0 = v8 + int32(16)
									return v73
								}
							}
						}
					}
				}
			} else {
				v28 = F_my_hash_insert(m, l0-int32(-64), l1)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					return int32(0)
				} else {
					if v28 == int32(0) {
						v38 = F___pthread_mutex_lock(m, int32(27406696))
						mBase = m.M
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398352, 0, 4)))
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398348, 0, 4)))
						if base.Ui32(v40) < base.Ui32(v42) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398352, 0, 4))) = v40 + int32(1)
							v70 = F___pthread_mutex_unlock(m, int32(27406696))
							mBase = m.M
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))) = l1
							v73 = int32(0)
							m.G0 = v8 + int32(16)
							return v73
						} else {
							v45 = F___pthread_mutex_unlock(m, int32(27406696))
							mBase = m.M
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398348, 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v47
							F_my_error(m, int32(1461), int32(0), v8)
							mBase = m.M
							v52 = m.ExcPending
							if v52 != 0 {
								return int32(0)
							} else {
								v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
								if v53 == int32(0) {
									v61 = F_my_hash_delete(m, l0, l1)
									mBase = m.M
									v62 = m.ExcPending
									if v62 != 0 {
										return int32(0)
									} else {
										v73 = int32(1)
										m.G0 = v8 + int32(16)
										return v73
									}
								} else {
									v58 = F_my_hash_delete(m, l0-int32(-64), l1)
									mBase = m.M
									v59 = m.ExcPending
									if v59 != 0 {
										return int32(0)
									} else {
										v61 = F_my_hash_delete(m, l0, l1)
										mBase = m.M
										v62 = m.ExcPending
										if v62 != 0 {
											return int32(0)
										} else {
											v73 = int32(1)
											m.G0 = v8 + int32(16)
											return v73
										}
									}
								}
							}
						}
					} else {
						v33 = int32(0)
						F_my_error(m, int32(1041), v33, v33)
						mBase = m.M
						v36 = m.ExcPending
						if v36 != 0 {
							return int32(0)
						} else {
							v61 = F_my_hash_delete(m, l0, l1)
							mBase = m.M
							v62 = m.ExcPending
							if v62 != 0 {
								return int32(0)
							} else {
								v73 = int32(1)
								m.G0 = v8 + int32(16)
								return v73
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN13SysTablespace11parse_unitsEPcPm(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v34 int32
	_ = v34
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v12 = F_strtoul(m, l0, v7+int32(12), int32(10))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v12
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
		v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
		switch v18 - int32(71) {
		case 0, 32:
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v12 << (uint(int32(10)) % 32)
			v34 = v17 + int32(1)
		default:
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(base.Ui32(v12) >> (uint(int32(20)) % 32))
			v34 = v17
		case 4, 36:
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(base.Ui32(v12) >> (uint(int32(10)) % 32))
			v34 = v17 + int32(1)
		case 6, 38:
			v34 = v17 + int32(1)
		}
		m.G0 = v7 + int32(16)
		return v34
	}
}
func F__ZN13btr_est_cur_t14search_on_pageEmmb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v312 int32
	_ = v312
	var v317 int32
	_ = v317
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v337 int32
	_ = v337
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v396 int32
	_ = v396
	var v400 int32
	_ = v400
	var v410 int32
	_ = v410
	var v413 int32
	_ = v413
	var v421 int32
	_ = v421
	var v437 int32
	_ = v437
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v455 int32
	_ = v455
	var v458 int32
	_ = v458
	var v460 int32
	_ = v460
	var v462 int32
	_ = v462
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v482 int32
	_ = v482
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v502 int32
	_ = v502
	var v505 int32
	_ = v505
	var v507 int32
	_ = v507
	var v509 int32
	_ = v509
	var v515 int32
	_ = v515
	var v521 int32
	_ = v521
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v560 int32
	_ = v560
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v572 int32
	_ = v572
	var v574 int32
	_ = v574
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v594 int32
	_ = v594
	var v597 int32
	_ = v597
	var v600 int32
	_ = v600
	var v608 int32
	_ = v608
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v620 int32
	_ = v620
	var v622 int32
	_ = v622
	var v626 int32
	_ = v626
	var v637 int32
	_ = v637
	var v640 int32
	_ = v640
	var v654 int32
	_ = v654
	var v659 int32
	_ = v659
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 168, 4)))
	v10 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 64, 2))))
	v11 = int32(8)
	if l1 != (v10<<(uint(v11)%32)|int32(base.Ui32(v10)>>(uint(v11)%32)))&int32(65535) {
		v659 = int32(0)
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v659
L2:
	;
	v21 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(54))), 0, 2))))
	v22 = int32(8)
	v28 = (v21<<(uint(v22)%32) | int32(base.Ui32(v21)>>(uint(v22)%32))) & int32(65535)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v28
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v31 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 2, 2))))
	if v31 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v659 = int32(1)
	goto L1
L4:
	;
	v32 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 50, 2))) = uint16(v32)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 54, 2))) = uint16(v32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v8
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v45 = F__Z26page_cur_search_with_matchPK8dtuple_t15page_cur_mode_tPtS3_P10page_cur_tP8rtr_info(m, v30, v38, l0+int32(48), l0+int32(52), l0+int32(16))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	if l2 != 0 {
		goto L48
	} else {
		goto L49
	}
L7:
	;
	return int32(0)
L8:
	;
	if v45 != 0 {
		v659 = v32
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v50 = int32(0)
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v63 = v50 - v62
	v64 = v63 & v49
	v65 = v64 + v62
	v67 = v65 - int32(10)
	v70 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+int32(38))), 0, 2))))
	v71 = int32(8)
	v80 = v67 - (v70<<(uint(v71)%32)|int32(base.Ui32(v70)>>(uint(v71)%32)))&int32(65535)<<(uint(int32(1))%32)
	v81 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 42, 1))))
	if v81 < v50 {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v337
	goto L3
L11:
	;
	goto L10
L12:
	;
	v325 = int32(0)
	if v325 < v317 {
		goto L45
	} else {
		goto L46
	}
L13:
	;
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49-int32(5))), 0, 1))))
	if v86&int32(15) == int32(0) {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	goto L15
L15:
	;
	v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49-int32(6))), 0, 1))))
	if v204&int32(15) == int32(0) {
		goto L31
	} else {
		goto L32
	}
L16:
	;
	v91 = int32(-1)
	v96 = v49
	v99 = v50
	goto L19
L17:
	;
	v142 = v49
	v145 = v50
	goto L18
L18:
	;
	v157 = v65 - int32(10)
	v158 = v145
	v160 = v67
	goto L25
L19:
	;
	v109 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96-int32(2))), 0, 2))))
	if v109 == int32(0) {
		v337 = v91
		goto L11
	} else {
		goto L21
	}
L20:
	;
	v142 = v134
	v145 = v133
	goto L18
L21:
	;
	v112 = int32(8)
	v120 = (v62 - int32(1)) & (v96 + (v109<<(uint(v112)%32)|int32(base.Ui32(v109)>>(uint(v112)%32)))&int32(65535))
	if base.Ui32(v120) < base.Ui32(int32(112)) {
		v337 = v91
		goto L11
	} else {
		goto L22
	}
L22:
	;
	v123 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+int32(40))), 0, 2))))
	v124 = int32(8)
	if base.Ui32((v123<<(uint(v124)%32)|int32(base.Ui32(v123)>>(uint(v124)%32)))&int32(65535)) < base.Ui32(v120) {
		v337 = v91
		goto L11
	} else {
		goto L23
	}
L23:
	;
	v133 = v99 - int32(1)
	v134 = v120 + v64
	v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134-int32(5))), 0, 1))))
	if v137&int32(15) == int32(0) {
		v96 = v134
		v99 = v133
		goto L19
	} else {
		goto L24
	}
L24:
	;
	goto L20
L25:
	;
	v166 = int32(-1)
	v167 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 2))))
	v168 = int32(8)
	v174 = (v167<<(uint(v168)%32) | int32(base.Ui32(v167)>>(uint(v168)%32))) & int32(65535)
	if base.Ui32(v174) < base.Ui32(int32(99)) {
		v337 = v166
		goto L11
	} else {
		goto L27
	}
L26:
	;
	v337 = v166
	goto L11
L27:
	;
	v177 = v157 & v63
	v180 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177+int32(40))), 0, 2))))
	v181 = int32(8)
	if base.Ui32((v180<<(uint(v181)%32)|int32(base.Ui32(v180)>>(uint(v181)%32)))&int32(65535)) < base.Ui32(v174) {
		v337 = v166
		goto L11
	} else {
		goto L28
	}
L28:
	;
	v189 = v174 + v177
	v192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189-int32(5))), 0, 1))))
	v195 = v158 + v192&int32(15)
	if v142 == v189 {
		v317 = v195
		goto L12
	} else {
		goto L29
	}
L29:
	;
	v197 = int32(2)
	v200 = v160 - v197
	if base.Ui32(v80) < base.Ui32(v200) {
		v157 = v157 - v197
		v158 = v195
		v160 = v200
		goto L25
	} else {
		goto L30
	}
L30:
	;
	goto L26
L31:
	;
	v211 = int32(-1)
	v212 = v49
	v215 = v50
	goto L34
L32:
	;
	v254 = v49
	v257 = v50
	goto L33
L33:
	;
	v269 = v65 - int32(10)
	v270 = v257
	v272 = v67
	goto L39
L34:
	;
	v225 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212-int32(2))), 0, 2))))
	v226 = int32(8)
	v232 = (v225<<(uint(v226)%32) | int32(base.Ui32(v225)>>(uint(v226)%32))) & int32(65535)
	if base.Ui32(v232) < base.Ui32(int32(116)) {
		v337 = v211
		goto L11
	} else {
		goto L36
	}
L35:
	;
	v254 = v246
	v257 = v245
	goto L33
L36:
	;
	v235 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+int32(40))), 0, 2))))
	v236 = int32(8)
	if base.Ui32((v235<<(uint(v236)%32)|int32(base.Ui32(v235)>>(uint(v236)%32)))&int32(65535)) < base.Ui32(v232) {
		v337 = v211
		goto L11
	} else {
		goto L37
	}
L37:
	;
	v245 = v215 - int32(1)
	v246 = v232 + v64
	v249 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246-int32(6))), 0, 1))))
	if v249&int32(15) == int32(0) {
		v212 = v246
		v215 = v245
		goto L34
	} else {
		goto L38
	}
L38:
	;
	goto L35
L39:
	;
	v278 = int32(-1)
	v279 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 2))))
	v280 = int32(8)
	v286 = (v279<<(uint(v280)%32) | int32(base.Ui32(v279)>>(uint(v280)%32))) & int32(65535)
	if base.Ui32(v286) < base.Ui32(int32(99)) {
		v337 = v278
		goto L11
	} else {
		goto L41
	}
L40:
	;
	v337 = v278
	goto L11
L41:
	;
	v289 = v269 & v63
	v292 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289+int32(40))), 0, 2))))
	v293 = int32(8)
	if base.Ui32((v292<<(uint(v293)%32)|int32(base.Ui32(v292)>>(uint(v293)%32)))&int32(65535)) < base.Ui32(v286) {
		v337 = v278
		goto L11
	} else {
		goto L42
	}
L42:
	;
	v301 = v286 + v289
	v304 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301-int32(6))), 0, 1))))
	v307 = v270 + v304&int32(15)
	if v254 == v301 {
		v317 = v307
		goto L12
	} else {
		goto L43
	}
L43:
	;
	v309 = int32(2)
	v312 = v272 - v309
	if base.Ui32(v80) < base.Ui32(v312) {
		v269 = v269 - v309
		v270 = v307
		v272 = v312
		goto L39
	} else {
		goto L44
	}
L44:
	;
	goto L40
L45:
	;
	v328 = v317
	goto L47
L46:
	;
	v328 = v325
	goto L47
L47:
	;
	v337 = v328 - int32(1)
	goto L11
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v8
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 168, 4)))
	v347 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 42, 1))))
	if int32(0) <= v347 {
		goto L51
	} else {
		goto L52
	}
L49:
	;
	goto L50
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v28
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 168, 4)))
	if l1 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L51:
	;
	v350 = int32(101)
	goto L53
L52:
	;
	v350 = int32(99)
	goto L53
L53:
	;
	v351 = v344 + v350
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v351
	if l1 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v355 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351-int32(2))), 0, 2))))
	v356 = int32(8)
	v362 = (v355<<(uint(v356)%32) | int32(base.Ui32(v355)>>(uint(v356)%32))) & int32(65535)
	v364 = int32(0)
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v368 = (v364 - v366) & v351
	v369 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 42, 1))))
	if v369 < v364 {
		goto L59
	} else {
		goto L60
	}
L55:
	;
	goto L56
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
	goto L3
L57:
	;
	v400 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v400
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v368 + v379
	return v400
L58:
	;
	v396 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v396
	return v396
L59:
	;
	if v355 == int32(0) {
		goto L58
	} else {
		goto L62
	}
L60:
	;
	v379 = v362
	v380 = int32(116)
	goto L61
L61:
	;
	if base.Ui32(v379) < base.Ui32(v380) {
		goto L58
	} else {
		goto L63
	}
L62:
	;
	v379 = (v366 - int32(1)) & (v362 + v351)
	v380 = int32(112)
	goto L61
L63:
	;
	v384 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368+int32(40))), 0, 2))))
	v385 = int32(8)
	if base.Ui32(v379) <= base.Ui32((v384<<(uint(v385)%32)|int32(base.Ui32(v384)>>(uint(v385)%32)))&int32(65535)) {
		goto L57
	} else {
		goto L64
	}
L64:
	;
	goto L58
L65:
	;
	v413 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 42, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v28 + int32(1)
	if int32(0) <= v413 {
		goto L68
	} else {
		goto L69
	}
L66:
	;
	goto L67
L67:
	;
	if v28 != 0 {
		goto L72
	} else {
		goto L73
	}
L68:
	;
	v421 = int32(116)
	goto L70
L69:
	;
	v421 = int32(112)
	goto L70
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v410 + v421
	return int32(1)
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v654
	goto L3
L72:
	;
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v440 = v410 + v437 - int32(10)
	v441 = int32(0)
	v442 = v441 - v437
	v443 = v440 & v442
	v444 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 0, 2))))
	v445 = int32(8)
	v455 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 42, 1))))
	if v455 < v441 {
		goto L76
	} else {
		goto L77
	}
L73:
	;
	goto L74
L74:
	;
	v637 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 42, 1))))
	if int32(0) <= v637 {
		goto L103
	} else {
		goto L104
	}
L75:
	;
	v654 = v626
	goto L71
L76:
	;
	v458 = int32(-5)
	goto L78
L77:
	;
	v458 = int32(-6)
	goto L78
L78:
	;
	v460 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443+(v444<<(uint(v445)%32)|int32(base.Ui32(v444)>>(uint(v445)%32)))&int32(65535)+v458)), 0, 1))))
	v462 = v460 & int32(15)
	if base.Ui32(v28) < base.Ui32(v462) {
		v626 = int32(0)
		goto L75
	} else {
		goto L79
	}
L79:
	;
	v466 = v28
	v467 = v410
	v468 = v410
	v470 = int32(0)
	v471 = v462
	goto L80
L80:
	;
	v479 = int32(2)
	v480 = v468 - v479
	v482 = v467 - v479
	v484 = v470 - int32(1)
	v485 = v466 - v471
	v486 = int32(12)
	v488 = (v468 + v437 - v486) & v442
	v491 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467+v437-v486)), 0, 2))))
	v492 = int32(8)
	v502 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 42, 1))))
	if v502 < int32(0) {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	if v484 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L82:
	;
	v505 = int32(-5)
	goto L84
L83:
	;
	v505 = int32(-6)
	goto L84
L84:
	;
	v507 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488+(v491<<(uint(v492)%32)|int32(base.Ui32(v491)>>(uint(v492)%32)))&int32(65535)+v505)), 0, 1))))
	v509 = v507 & int32(15)
	if base.Ui32(v509) <= base.Ui32(v485) {
		v466 = v485
		v467 = v482
		v468 = v480
		v470 = v484
		v471 = v509
		goto L80
	} else {
		goto L85
	}
L85:
	;
	goto L81
L86:
	;
	v654 = int32(0)
	goto L71
L87:
	;
	goto L88
L88:
	;
	v515 = int32(8)
	v521 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482+v437-v515)), 0, 2))))
	v529 = (v480+v437-v515)&v442 + (v521<<(uint(v515)%32)|int32(base.Ui32(v521)>>(uint(v515)%32)))&int32(65535)
	v530 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 42, 1))))
	if int32(0) <= v530 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v541 = v529
	v542 = v466 ^ int32(-1) + v471
	goto L92
L90:
	;
	goto L91
L91:
	;
	v583 = v466 ^ int32(-1) + v471
	v584 = v529
	goto L97
L92:
	;
	v552 = int32(0)
	v553 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541-int32(2))), 0, 2))))
	v554 = int32(8)
	v560 = (v553<<(uint(v554)%32) | int32(base.Ui32(v553)>>(uint(v554)%32))) & int32(65535)
	if base.Ui32(v560) < base.Ui32(int32(116)) {
		v626 = v552
		goto L75
	} else {
		goto L94
	}
L93:
	;
	v626 = v572
	goto L75
L94:
	;
	v563 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410+int32(40))), 0, 2))))
	v564 = int32(8)
	if base.Ui32((v563<<(uint(v564)%32)|int32(base.Ui32(v563)>>(uint(v564)%32)))&int32(65535)) < base.Ui32(v560) {
		v626 = v552
		goto L75
	} else {
		goto L95
	}
L95:
	;
	v572 = v410 + v560
	v574 = v542 + int32(1)
	if v574 != 0 {
		v541 = v572
		v542 = v574
		goto L92
	} else {
		goto L96
	}
L96:
	;
	goto L93
L97:
	;
	v594 = int32(0)
	v597 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584-int32(2))), 0, 2))))
	if v597 == v594 {
		v626 = v594
		goto L75
	} else {
		goto L99
	}
L98:
	;
	v626 = v620
	goto L75
L99:
	;
	v600 = int32(8)
	v608 = (v437 - int32(1)) & (v584 + (v597<<(uint(v600)%32)|int32(base.Ui32(v597)>>(uint(v600)%32)))&int32(65535))
	if base.Ui32(v608) < base.Ui32(int32(112)) {
		v626 = v594
		goto L75
	} else {
		goto L100
	}
L100:
	;
	v611 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410+int32(40))), 0, 2))))
	v612 = int32(8)
	if base.Ui32((v611<<(uint(v612)%32)|int32(base.Ui32(v611)>>(uint(v612)%32)))&int32(65535)) < base.Ui32(v608) {
		v626 = v594
		goto L75
	} else {
		goto L101
	}
L101:
	;
	v620 = v410 + v608
	v622 = v583 + int32(1)
	if v622 != 0 {
		v583 = v622
		v584 = v620
		goto L97
	} else {
		goto L102
	}
L102:
	;
	goto L98
L103:
	;
	v640 = int32(101)
	goto L105
L104:
	;
	v640 = int32(99)
	goto L105
L105:
	;
	v654 = v410 + v640
	goto L71
}
func F__ZN13cmp_item_real3cmpEP4Item(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 float64
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 float64
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	v6 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 128, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32) float64)(m, l1)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
		if v14 != 0 {
			v19 = int32(-1)
		} else {
			v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))))
			if v17 != 0 {
				v18 = int32(-1)
			} else {
				v18 = base.F64_ne(v6, v9)
			}
			v19 = v18
		}
		return v19
	}
}
func F__ZN13cmp_item_time9make_sameEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v16, v16__h uint64
	_, _ = v16, v16__h
	v3 = m.G0
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v6 = F_alloc_root(m, v4, int32(24))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		m.ExcPending = 0
		m.G0 = v3
		F__ZSt9terminatev(m)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v6 != 0 {
			v16, v16__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v6, int32(8), v16, v16__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = int32(18521900)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16242748)
		} else {
		}
		return v6
	}
}
func F__ZN14LockMultiGuardC2ERN10lock_sys_t10hash_tableE9page_id_tS3_(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v35 int64
	_ = v35
	var v38 int32
	_ = v38
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v120 int32
	_ = v120
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v165 int32
	_ = v165
	goto L1
L1:
	;
	v9 = int32(27587584)
	goto L7
L2:
	;
	v35 = int64(32)
	v38 = int32(1048577)
	if v30 != 0 {
		goto L11
	} else {
		goto L12
	}
L4:
	;
	goto L2
L5:
	;
	v30 = v28
	goto L4
L6:
	;
	v28 = int32(10)
	goto L5
L7:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587584, 0, 4)))
	switch v16&int32(2147483647) - int32(2147483646) {
	case 0:
		v28 = int32(6)
		goto L5
	case 1:
		goto L6
	default:
		goto L9
	}
L8:
	;
	v30 = int32(0)
	goto L4
L9:
	;
	v24 = base.AtomicRmwCmpxchg32(m, v9, int32(0), v16, v16+int32(1))
	if v24 != v16 {
		goto L7
	} else {
		goto L10
	}
L10:
	;
	goto L8
L11:
	;
	F__ZN9srw_lock_ILb1EE7rd_waitEv(m, int32(27587584))
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v55 = base.I32_rem_u_s(base.I32_wrap_i64(l2)+base.I32_wrap_i64(int64(base.Ui64(l2)>>(uint(v35)%64)))*v38, v54)
	v56 = int32(2)
	v59 = int32(15)
	v60 = base.I32_div_u_s(v55, v59)
	v64 = int32(4)
	v65 = v53 + v55<<(uint(v56)%32) + v60<<(uint(v56)%32) + v64
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v65
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v69 = base.I32_rem_u_s(base.I32_wrap_i64(l3)+base.I32_wrap_i64(int64(base.Ui64(l3)>>(uint(v35)%64)))*v38, v68)
	v74 = base.I32_div_u_s(v69, v59)
	v79 = v67 + v69<<(uint(v56)%32) + v74<<(uint(v56)%32) + v64
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v79
	v81 = int32(-64)
	v82 = v79 & v81
	v84 = v65 & v81
	v85 = base.B2i32(base.Ui32(v82) < base.Ui32(v84))
	if base.Ui32(v82) < base.Ui32(v84) {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	return int32(0)
L15:
	;
	goto L13
L16:
	;
	v86 = v82
	goto L18
L17:
	;
	v86 = v84
	goto L18
L18:
	;
	v87 = int32(0)
	v90 = base.AtomicRmwCmpxchg32(m, v86, v87, v87, int32(-2147483648))
	if v90 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v92 = F___pthread_mutex_lock(m, int32(27587616))
	mBase = m.M
	v93 = int32(0)
	v96 = base.AtomicRmwCmpxchg32(m, v86, v93, v93, int32(-2147483648))
	if v96 != 0 {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	goto L21
L21:
	;
	if v84 == v82 {
		goto L29
	} else {
		goto L30
	}
L22:
	;
	goto L25
L23:
	;
	goto L24
L24:
	;
	v120 = F___pthread_mutex_unlock(m, int32(27587616))
	mBase = m.M
	goto L21
L25:
	;
	v107 = F___pthread_cond_timedwait(m, int32(27587640), int32(27587616), int32(0))
	mBase = m.M
	goto L27
L26:
	;
	goto L24
L27:
	;
	v108 = int32(0)
	v111 = base.AtomicRmwCmpxchg32(m, v86, v108, v108, int32(-2147483648))
	if v111 != 0 {
		goto L25
	} else {
		goto L28
	}
L28:
	;
	goto L26
L29:
	;
	return l0
L30:
	;
	if base.Ui32(v82) < base.Ui32(v84) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v129 = v84
	goto L33
L32:
	;
	v129 = v82
	goto L33
L33:
	;
	v130 = int32(0)
	v133 = base.AtomicRmwCmpxchg32(m, v129, v130, v130, int32(-2147483648))
	if v133 == v130 {
		goto L29
	} else {
		goto L34
	}
L34:
	;
	v137 = F___pthread_mutex_lock(m, int32(27587616))
	mBase = m.M
	v138 = int32(0)
	v141 = base.AtomicRmwCmpxchg32(m, v129, v138, v138, int32(-2147483648))
	if v141 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	goto L38
L36:
	;
	goto L37
L37:
	;
	v165 = F___pthread_mutex_unlock(m, int32(27587616))
	mBase = m.M
	goto L29
L38:
	;
	v152 = F___pthread_cond_timedwait(m, int32(27587640), int32(27587616), int32(0))
	mBase = m.M
	goto L40
L39:
	;
	goto L37
L40:
	;
	v153 = int32(0)
	v156 = base.AtomicRmwCmpxchg32(m, v129, v153, v153, int32(-2147483648))
	if v156 != 0 {
		goto L38
	} else {
		goto L41
	}
L41:
	;
	goto L39
}
func F__ZN15Cached_item_strD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16772740)
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 1))))
	if v8 == int32(1) {
		v11 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 1))) = uint8(v11)
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
		F_my_free(m, v13)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 1))))
			if v22 == int32(1) {
				v25 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 1))) = uint8(v25)
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				F_my_free(m, v27)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return
				}
			} else {
				return
			}
		}
	} else {
		v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 1))))
		if v22 == int32(1) {
			v25 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 1))) = uint8(v25)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			F_my_free(m, v27)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return
			}
		} else {
			return
		}
	}
}
func F__ZN15Filesort_buffer17alloc_sort_bufferEjj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	v14 = ((l2+int32(4))*l1 + int32(7)) & int32(-8)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v15 != 0 {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
		if base.Ui32(v14) <= base.Ui32(v16) {
			v42 = v15
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = l1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v14
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v42 + v14 - int32(4)
			return v42
		} else {
			F_my_free(m, v15)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460220, 0, 4)))
				v25 = F_my_malloc(m, v14, int32(65536))
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v25
					if v25 != 0 {
						v42 = v25
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = int64(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = l2
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = l1
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v14
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v42 + v14 - int32(4)
						return v42
					} else {
						v28 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v28
						return v28
					}
				}
			}
		}
	} else {
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460220, 0, 4)))
		v35 = F_my_malloc(m, v14, int32(65536))
		mBase = m.M
		v36 = m.ExcPending
		if v36 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v35
			if v35 != 0 {
				v42 = v35
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = int64(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = l2
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = l1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v14
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v42 + v14 - int32(4)
				return v42
			} else {
				v38 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v38
				return v38
			}
		}
	}
}
func F__ZN15Query_log_event9is_commitEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8728740, 0, 1))))
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 1))))
	if v7 == int32(0) {
		v30 = v6
		v31 = v7
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return base.B2i32(v31-v30 == int32(0))
L2:
	;
	goto L1
L3:
	;
	if v6 != v7 {
		v30 = v6
		v31 = v7
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v15 = v2 + int32(1)
	v16 = int32(8728741)
	goto L5
L5:
	;
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
	if v20 == int32(0) {
		v30 = v19
		v31 = v20
		goto L2
	} else {
		goto L7
	}
L6:
	;
	v30 = v19
	v31 = v20
	goto L2
L7:
	;
	v23 = int32(1)
	if v19 == v20 {
		v15 = v15 + v23
		v16 = v16 + v23
		goto L5
	} else {
		goto L8
	}
L8:
	;
	goto L6
}
func F__ZN15TRP_INDEX_MERGE10make_quickEP5PARAMbP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int64
	_ = v52
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v73 int64
	_ = v73
	var v78 int64
	_ = v78
	var v80 float64
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	v9 = m.G0
	v11 = F__Znwm(m, int32(216))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v15 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 4))) = v15
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 1))) = uint8(v15)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 52, 4))) = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(16757452)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 168, 4))) = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 112, 4))) = v15
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 64, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 56, 4))) = int32(18586424)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 8))) = int64(64)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 108, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 4))) = v11 + int32(56)
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v38
	goto L3
L3:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414860, 0, 4)))
	v45 = v11 + int32(72)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 2284, 4)))
	F__Z14init_sql_allocjP11st_mem_rootjjm(m, v43, v45, v46, int32(0), int32(65536))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(16763928)
	v78 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8))) = v78
	v80 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8))) = v80
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v82 == v83 {
		v154 = v11
		goto L16
	} else {
		goto L17
	}
L5:
	;
	v51 = int32(m.ExcTag)
	v52 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v9
	goto L7
L6:
	;
	goto L4
L7:
	;
	F__Z15end_read_recordP11READ_RECORD(m, v11+int32(112))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	if v11 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L9:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L1
	} else {
		goto L11
	}
L10:
	;
	goto L8
L11:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L12:
	;
	{
		m.ExcTag = uint32(v51)
		m.ExcVals[0] = uint64(v52)
		m.ExcPending = 1
	}
	goto L1
L13:
	;
	F_dlfree(m, v11)
	mBase = m.M
	goto L12
L14:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v66 == int32(0) {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v70 = F_malloc_usable_size(m, v11)
	mBase = m.M
	v73 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v70))
	goto L13
L16:
	;
	return v154
L17:
	;
	v89 = v82
	goto L18
L18:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
	v97 = m.T0[v96].(func(*base.Module, int32, int32, int32, int32) int32)(m, v93, l1, int32(0), v45)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L1
	} else {
		goto L21
	}
L19:
	;
	v154 = v11
	goto L16
L20:
	;
	v149 = v89 + int32(4)
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v149 != v150 {
		v89 = v149
		goto L18
	} else {
		goto L38
	}
L21:
	;
	if v97 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 4, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 112, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 28, 4)))
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v103*int32(120))), 9, 1))))
	if v107&int32(2) != 0 {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	goto L24
L24:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4)))
	m.T0[v143].(func(*base.Module, int32))(m, v11)
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L1
	} else {
		goto L37
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 68, 4))) = v97
	goto L20
L26:
	;
	goto L27
L27:
	;
	goto L28
L28:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 108, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 20, 4)))
	v114 = F_alloc_root(m, v112, int32(8))
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	if v114 != 0 {
		goto L33
	} else {
		goto L34
	}
L30:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L1
	} else {
		goto L32
	}
L31:
	;
	goto L29
L32:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 4, 4))) = v97
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4))) = int32(18586424)
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4))) = v114
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 4))) = v128
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 64, 4))) = v130 + int32(1)
	goto L20
L34:
	;
	goto L35
L35:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4))) = int32(0)
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 4, 4)))
	m.T0[v138].(func(*base.Module, int32))(m, v97)
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L1
	} else {
		goto L36
	}
L36:
	;
	goto L24
L37:
	;
	v154 = int32(0)
	goto L16
L38:
	;
	goto L19
}
func F__ZN15Temporal_hybridC2EP3THDP4Item11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 332, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, l1, l0, l3)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		if v7 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(-2)
		} else {
		}
		return l0
	}
}
func F__ZN15trx_i_s_cache_t3addERK9ib_lock_tt(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int64
	_ = v39
	var v41 int32
	_ = v41
	var v42 int64
	_ = v42
	var v50 int64
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v67 int64
	_ = v67
	var v68 int32
	_ = v68
	var v70 int64
	_ = v70
	var v77 int64
	_ = v77
	var v80 int64
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int64
	_ = v88
	var v94 int32
	_ = v94
	var v97 int64
	_ = v97
	var v100 int64
	_ = v100
	var v101 int64
	_ = v101
	var v105 int32
	_ = v105
	var v107 int64
	_ = v107
	var v108 int64
	_ = v108
	var v110 int64
	_ = v110
	var v115 int64
	_ = v115
	var v122 int64
	_ = v122
	var v123 int64
	_ = v123
	var v128 int64
	_ = v128
	var v135 int64
	_ = v135
	var v136 int64
	_ = v136
	var v141 int64
	_ = v141
	var v148 int64
	_ = v148
	var v149 int64
	_ = v149
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v156 int64
	_ = v156
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v209 int32
	_ = v209
	var v214 int32
	_ = v214
	var v220 int32
	_ = v220
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v233 int32
	_ = v233
	var v238 int32
	_ = v238
	var v244 int32
	_ = v244
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v257 int32
	_ = v257
	var v262 int32
	_ = v262
	var v268 int32
	_ = v268
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v285 int32
	_ = v285
	var v286 int64
	_ = v286
	var v287 int32
	_ = v287
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v332 int32
	_ = v332
	var v337 int32
	_ = v337
	var v343 int32
	_ = v343
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v360 int32
	_ = v360
	var v361 int64
	_ = v361
	var v367 int32
	_ = v367
	var v370 int32
	_ = v370
	var v373 int64
	_ = v373
	var v374 int32
	_ = v374
	var v376 int64
	_ = v376
	var v383 int64
	_ = v383
	var v386 int64
	_ = v386
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v394 int64
	_ = v394
	var v400 int32
	_ = v400
	var v403 int64
	_ = v403
	var v406 int64
	_ = v406
	var v407 int64
	_ = v407
	var v411 int32
	_ = v411
	var v413 int64
	_ = v413
	var v414 int64
	_ = v414
	var v416 int64
	_ = v416
	var v421 int64
	_ = v421
	var v428 int64
	_ = v428
	var v429 int64
	_ = v429
	var v434 int64
	_ = v434
	var v441 int64
	_ = v441
	var v442 int64
	_ = v442
	var v447 int64
	_ = v447
	var v454 int64
	_ = v454
	var v455 int64
	_ = v455
	var v457 int32
	_ = v457
	var v462 int64
	_ = v462
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v479 int64
	_ = v479
	var v489 int32
	_ = v489
	var v512 int64
	_ = v512
	var v514 int64
	_ = v514
	var v515 int32
	_ = v515
	var v516 int64
	_ = v516
	var v518 int32
	_ = v518
	var v526 int32
	_ = v526
	var v549 int64
	_ = v549
	var v551 int32
	_ = v551
	var v553 int64
	_ = v553
	var v554 int64
	_ = v554
	var v556 int32
	_ = v556
	var v571 int32
	_ = v571
	var v606 int32
	_ = v606
	var v620 int32
	_ = v620
	var v621 int32
	_ = v621
	var v622 int32
	_ = v622
	var v625 int32
	_ = v625
	var v626 int64
	_ = v626
	var v628 int32
	_ = v628
	var v630 int32
	_ = v630
	var v636 int32
	_ = v636
	var v639 int32
	_ = v639
	var v642 int32
	_ = v642
	var v645 int32
	_ = v645
	var v647 int32
	_ = v647
	var v650 int32
	_ = v650
	var v652 int32
	_ = v652
	var v653 int32
	_ = v653
	var v656 int32
	_ = v656
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v662 int32
	_ = v662
	var v667 int32
	_ = v667
	var v669 int32
	_ = v669
	var v670 int32
	_ = v670
	var v674 int32
	_ = v674
	var v678 int32
	_ = v678
	var v679 int32
	_ = v679
	var v680 int32
	_ = v680
	var v681 int32
	_ = v681
	var v686 int32
	_ = v686
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v693 int64
	_ = v693
	var v696 int32
	_ = v696
	var v703 int32
	_ = v703
	var v707 int32
	_ = v707
	var v708 int32
	_ = v708
	var v723 int32
	_ = v723
	var v726 int32
	_ = v726
	var v730 int32
	_ = v730
	var v747 int32
	_ = v747
	var v750 int32
	_ = v750
	var v754 int32
	_ = v754
	var v756 int32
	_ = v756
	var v758 int64
	_ = v758
	var v759 int32
	_ = v759
	var v760 int32
	_ = v760
	var v766 int32
	_ = v766
	var v768 int32
	_ = v768
	var v769 int32
	_ = v769
	var v771 int32
	_ = v771
	var v775 int32
	_ = v775
	var v779 int32
	_ = v779
	var v782 int32
	_ = v782
	var v783 int32
	_ = v783
	var v791 int32
	_ = v791
	var v794 int32
	_ = v794
	var v799 int32
	_ = v799
	var v800 int32
	_ = v800
	var v807 int32
	_ = v807
	var v808 int32
	_ = v808
	var v818 int32
	_ = v818
	var v819 int32
	_ = v819
	var v822 int32
	_ = v822
	var v823 int32
	_ = v823
	var v831 int32
	_ = v831
	var v836 int32
	_ = v836
	var v837 int32
	_ = v837
	var v845 int32
	_ = v845
	var v851 int32
	_ = v851
	var v853 int32
	_ = v853
	var v860 int32
	_ = v860
	var v861 int32
	_ = v861
	var v867 int32
	_ = v867
	var v868 int32
	_ = v868
	var v871 int32
	_ = v871
	var v880 int32
	_ = v880
	var v885 int32
	_ = v885
	var v892 int32
	_ = v892
	var v893 int32
	_ = v893
	var v896 int32
	_ = v896
	var v905 int32
	_ = v905
	var v910 int32
	_ = v910
	var v913 int32
	_ = v913
	var v918 int32
	_ = v918
	var v921 int32
	_ = v921
	var v922 int32
	_ = v922
	var v927 int32
	_ = v927
	var v929 int32
	_ = v929
	var v930 int32
	_ = v930
	var v964 int32
	_ = v964
	var v965 int32
	_ = v965
	var v973 int32
	_ = v973
	var v977 int32
	_ = v977
	var v980 int32
	_ = v980
	var v986 int32
	_ = v986
	var v989 int32
	_ = v989
	var v993 int32
	_ = v993
	var v994 int32
	_ = v994
	var v995 int32
	_ = v995
	var v996 int32
	_ = v996
	var v1000 int32
	_ = v1000
	var v1002 int32
	_ = v1002
	var v1011 int32
	_ = v1011
	var v1012 int32
	_ = v1012
	var v1013 int32
	_ = v1013
	var v1018 int32
	_ = v1018
	var v1019 int32
	_ = v1019
	var v1021 int32
	_ = v1021
	var v1030 int32
	_ = v1030
	var v1031 int32
	_ = v1031
	var v1033 int32
	_ = v1033
	var v1035 int32
	_ = v1035
	var v1036 int32
	_ = v1036
	var v1037 int32
	_ = v1037
	var v1040 int32
	_ = v1040
	var v1051 int64
	_ = v1051
	var v1054 int32
	_ = v1054
	var v1058 int64
	_ = v1058
	var v1060 int32
	_ = v1060
	var v1061 int64
	_ = v1061
	var v1064 int32
	_ = v1064
	var v1068 int64
	_ = v1068
	var v1071 int64
	_ = v1071
	var v1074 int64
	_ = v1074
	var v1077 int64
	_ = v1077
	var v1080 int64
	_ = v1080
	var v1083 int64
	_ = v1083
	var v1086 int64
	_ = v1086
	var v1089 int64
	_ = v1089
	var v1092 int64
	_ = v1092
	var v1095 int64
	_ = v1095
	var v1098 int64
	_ = v1098
	var v1101 int64
	_ = v1101
	var v1104 int64
	_ = v1104
	var v1107 int64
	_ = v1107
	var v1112 int64
	_ = v1112
	var v1116 int32
	_ = v1116
	var v1117 int32
	_ = v1117
	var v1118 int32
	_ = v1118
	var v1120 int32
	_ = v1120
	var v1122 int32
	_ = v1122
	var v1124 int32
	_ = v1124
	var v1126 int32
	_ = v1126
	var v1135 int32
	_ = v1135
	var v1137 int32
	_ = v1137
	var v1143 int32
	_ = v1143
	var v1148 int32
	_ = v1148
	var v1151 int32
	_ = v1151
	var v1152 int32
	_ = v1152
	var v1153 int32
	_ = v1153
	var v1154 int32
	_ = v1154
	var v1157 int32
	_ = v1157
	var v1159 int32
	_ = v1159
	var v1163 int32
	_ = v1163
	var v1173 int32
	_ = v1173
	var v1176 int32
	_ = v1176
	var v1181 int32
	_ = v1181
	var v1201 int32
	_ = v1201
	var v1204 int32
	_ = v1204
	var v1212 int32
	_ = v1212
	var v1222 int32
	_ = v1222
	var v1228 int32
	_ = v1228
	var v1229 int32
	_ = v1229
	var v1232 int32
	_ = v1232
	var v1235 int32
	_ = v1235
	var v1264 int32
	_ = v1264
	var v1274 int32
	_ = v1274
	var v1305 int32
	_ = v1305
	var v1308 int32
	_ = v1308
	var v1309 int32
	_ = v1309
	var v1312 int32
	_ = v1312
	var v1313 int32
	_ = v1313
	var v1314 int32
	_ = v1314
	var v1316 int32
	_ = v1316
	var v1332 int32
	_ = v1332
	var v1336 int32
	_ = v1336
	var v1339 int32
	_ = v1339
	var v1342 int32
	_ = v1342
	var v1346 int32
	_ = v1346
	var v1367 int32
	_ = v1367
	var v1368, v1368__h uint64
	_, _ = v1368, v1368__h
	var v1370, v1370__h uint64
	_, _ = v1370, v1370__h
	var v1371 int32
	_ = v1371
	var v1373 int32
	_ = v1373
	var v1375 int32
	_ = v1375
	var v1387 int32
	_ = v1387
	var v1388, v1388__h uint64
	_, _ = v1388, v1388__h
	var v1391, v1391__h uint64
	_, _ = v1391, v1391__h
	var v1394, v1394__h uint64
	_, _ = v1394, v1394__h
	var v1397, v1397__h uint64
	_, _ = v1397, v1397__h
	var v1401, v1401__h uint64
	_, _ = v1401, v1401__h
	var v1420, v1420__h uint64
	_, _ = v1420, v1420__h
	var v1423, v1423__h uint64
	_, _ = v1423, v1423__h
	var v1426, v1426__h uint64
	_, _ = v1426, v1426__h
	var v1429, v1429__h uint64
	_, _ = v1429, v1429__h
	var v1430 int32
	_ = v1430
	var v1431, v1431__h uint64
	_, _ = v1431, v1431__h
	var v1434, v1434__h uint64
	_, _ = v1434, v1434__h
	var v1440, v1440__h uint64
	_, _ = v1440, v1440__h
	var v1448 int32
	_ = v1448
	var v1463 int32
	_ = v1463
	var v1467 int32
	_ = v1467
	var v1470 int32
	_ = v1470
	var v1473 int32
	_ = v1473
	var v1477 int32
	_ = v1477
	var v1480, v1480__h uint64
	_, _ = v1480, v1480__h
	var v1498 int32
	_ = v1498
	var v1499, v1499__h uint64
	_, _ = v1499, v1499__h
	var v1503, v1503__h uint64
	_, _ = v1503, v1503__h
	var v1504 int32
	_ = v1504
	var v1506 int32
	_ = v1506
	var v1508 int32
	_ = v1508
	var v1521, v1521__h uint64
	_, _ = v1521, v1521__h
	var v1538 int32
	_ = v1538
	var v1539, v1539__h uint64
	_, _ = v1539, v1539__h
	var v1542, v1542__h uint64
	_, _ = v1542, v1542__h
	var v1545, v1545__h uint64
	_, _ = v1545, v1545__h
	var v1548, v1548__h uint64
	_, _ = v1548, v1548__h
	var v1551, v1551__h uint64
	_, _ = v1551, v1551__h
	var v1554, v1554__h uint64
	_, _ = v1554, v1554__h
	var v1557, v1557__h uint64
	_, _ = v1557, v1557__h
	var v1560, v1560__h uint64
	_, _ = v1560, v1560__h
	var v1563 int32
	_ = v1563
	var v1568 int32
	_ = v1568
	var v1570 int32
	_ = v1570
	var v1576 int32
	_ = v1576
	var v1577 int32
	_ = v1577
	var v1583 int32
	_ = v1583
	var v1604 int32
	_ = v1604
	var v1611 int32
	_ = v1611
	var v1612 int32
	_ = v1612
	var v1613 int32
	_ = v1613
	var v1638 int32
	_ = v1638
	var v1639 int32
	_ = v1639
	var v1641 int32
	_ = v1641
	var v1644 int32
	_ = v1644
	var v1646 int32
	_ = v1646
	var v1648 int32
	_ = v1648
	var v1651 int32
	_ = v1651
	var v1652 int32
	_ = v1652
	var v1653 int32
	_ = v1653
	var v1686 int32
	_ = v1686
	var v1687 int32
	_ = v1687
	var v1688 int32
	_ = v1688
	var v1713 int32
	_ = v1713
	var v1714 int32
	_ = v1714
	var v1716 int32
	_ = v1716
	var v1718 int32
	_ = v1718
	var v1722 int32
	_ = v1722
	var v1725 int32
	_ = v1725
	var v1727 int32
	_ = v1727
	var v1731 int32
	_ = v1731
	var v1734 int32
	_ = v1734
	var v1740 int32
	_ = v1740
	var v1743 int32
	_ = v1743
	var v1748 int32
	_ = v1748
	var v1750 int32
	_ = v1750
	var v1754 int32
	_ = v1754
	var v1755 int32
	_ = v1755
	var v1761 int32
	_ = v1761
	var v1781 int32
	_ = v1781
	var v1782 int32
	_ = v1782
	var v1785 int32
	_ = v1785
	var v1786 int32
	_ = v1786
	var v1788 int32
	_ = v1788
	var v1790 int32
	_ = v1790
	var v1793 int32
	_ = v1793
	var v1799 int32
	_ = v1799
	var v1800 int32
	_ = v1800
	var v1801 int32
	_ = v1801
	var v1807 int32
	_ = v1807
	var v1808 int32
	_ = v1808
	var v1809 int32
	_ = v1809
	var v1834 int32
	_ = v1834
	var v1835 int32
	_ = v1835
	var v1837 int32
	_ = v1837
	var v1841 int32
	_ = v1841
	var v1844 int32
	_ = v1844
	var v1846 int32
	_ = v1846
	var v1849 int32
	_ = v1849
	var v1850 int32
	_ = v1850
	var v1853 int32
	_ = v1853
	var v1857 int32
	_ = v1857
	var v1860 int32
	_ = v1860
	var v1865 int32
	_ = v1865
	var v1867 int32
	_ = v1867
	var v1871 int32
	_ = v1871
	var v1900 int32
	_ = v1900
	var v1908 int32
	_ = v1908
	var v1909 int32
	_ = v1909
	var v1912 int32
	_ = v1912
	var v1915 int32
	_ = v1915
	var v1917 int32
	_ = v1917
	var v1921 int32
	_ = v1921
	var v1929 int32
	_ = v1929
	var v1930 int32
	_ = v1930
	var v1932 int32
	_ = v1932
	var v1957 int32
	_ = v1957
	var v1960 int32
	_ = v1960
	var v1968 int32
	_ = v1968
	var v1978 int32
	_ = v1978
	var v1984 int32
	_ = v1984
	var v1985 int32
	_ = v1985
	var v1988 int32
	_ = v1988
	var v1991 int32
	_ = v1991
	var v2020 int32
	_ = v2020
	var v2054 int32
	_ = v2054
	var v2089 int32
	_ = v2089
	var v2094 int32
	_ = v2094
	var v2099 int32
	_ = v2099
	var v2101 int32
	_ = v2101
	var v2102 int32
	_ = v2102
	var v2104 int32
	_ = v2104
	var v2114 int32
	_ = v2114
	var v2115 int32
	_ = v2115
	var v2118 int32
	_ = v2118
	var v2148 int32
	_ = v2148
	var v2150 int32
	_ = v2150
	var v2182 int32
	_ = v2182
	var v2213 int32
	_ = v2213
	var v2214 int64
	_ = v2214
	var v2218 int32
	_ = v2218
	var v2221 int32
	_ = v2221
	var v2224 int32
	_ = v2224
	var v2227 int32
	_ = v2227
	var v2230 int32
	_ = v2230
	var v2232 int32
	_ = v2232
	var v2233 int32
	_ = v2233
	var v2271 int32
	_ = v2271
	var v2272 int32
	_ = v2272
	var v2281 int32
	_ = v2281
	var v2283 int32
	_ = v2283
	var v2314 int32
	_ = v2314
	var v2316 int32
	_ = v2316
	var v2350 int64
	_ = v2350
	var v2369 int32
	_ = v2369
	v2 = l1
	v31 = m.G0
	v33 = v31 - int32(9520)
	m.G0 = v33
	goto L8
L1:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L2:
	;
	m.G0 = v33 + int32(9520)
	return v2369
L3:
	;
	v2350 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v660)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 40, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 32, 8))) = v2350
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 0, 4))) = v620
	v2369 = v620
	goto L2
L4:
	;
	v2314 = int32(27620160)
	v2316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27620160, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27620160, 0, 4))) = v2316 - int32(1)
	v2369 = v622
	goto L2
L5:
	;
	v2281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 28, 4)))
	F__ZN5mtr_tD2Ev(m, v707)
	mBase = m.M
	v2283 = m.ExcPending
	if v2283 != 0 {
		goto L345
	} else {
		goto L348
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 28, 4))) = v2232
	if v2232 != 0 {
		goto L3
	} else {
		goto L347
	}
L7:
	;
	v2272 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 28, 4))) = v2272
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 24, 2))) = uint16(v2272)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 12, 4))) = v2272
	goto L3
L8:
	;
	if v2 == int32(65535) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	m.ExcPending = 0
	m.G0 = v33
	F__ZSt9terminatev(m)
	mBase = m.M
	v2271 = m.ExcPending
	if v2271 != 0 {
		goto L345
	} else {
		goto L346
	}
L11:
	;
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621124, 0, 4)))
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621120, 0, 4)))
	v473 = base.I32_rem_u_s(v468, v472)
	v476 = v470 + v473<<(uint(int32(2))%32)
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 0, 4)))
	if v477 != 0 {
		goto L59
	} else {
		goto L60
	}
L12:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v468 = v38
	goto L11
L13:
	;
	goto L14
L14:
	;
	v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 8))) = v39
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 72, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 8))) = v42
	v50 = base.I64_extend_i32_u(v2 ^ int32(-1))
	v51 = v33 + int32(16)
	v55 = (v33 + int32(15)) & int32(-16)
	if base.Ui32(v51) < base.Ui32(v55) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	v468 = base.I32_wrap_i64(v462) ^ int32(-1)
	goto L11
L16:
	;
	v159 = v51 - v155
	if int32(16) <= v159 {
		goto L34
	} else {
		goto L35
	}
L17:
	;
	v155 = v33
	v156 = v50
	goto L16
L18:
	;
	goto L19
L19:
	;
	if v33 == v55 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v155 = v33
	v156 = v50
	goto L16
L21:
	;
	goto L22
L22:
	;
	v58 = int32(0)
	v61 = (v58 - v33) & int32(3)
	if v61 == v58 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v33-v55) {
		v155 = v55
		v156 = v88
		goto L16
	} else {
		goto L30
	}
L24:
	;
	v85 = v33
	v88 = v50
	goto L23
L25:
	;
	goto L26
L26:
	;
	v64 = v33
	v67 = v50
	v68 = v61
	goto L27
L27:
	;
	v70 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 1))))
	v77 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v70^v67&int64(255))<<(uint(int32(2))%32))), 16323072, 4))))
	v80 = v77 ^ int64(base.Ui64(v67)>>(uint(int64(8))%64))
	v81 = int32(1)
	v82 = v64 + v81
	v84 = v68 - v81
	if v84 != 0 {
		v64 = v82
		v67 = v80
		v68 = v84
		goto L27
	} else {
		goto L29
	}
L28:
	;
	v85 = v82
	v88 = v80
	goto L23
L29:
	;
	goto L28
L30:
	;
	v94 = v85
	v97 = v88
	goto L31
L31:
	;
	v100 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 1))))
	v101 = int64(255)
	v105 = int32(2)
	v107 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v100^v97&v101)<<(uint(v105)%32))), 16323072, 4))))
	v108 = int64(8)
	v110 = v107 ^ int64(base.Ui64(v97)>>(uint(v108)%64))
	v115 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94+int32(1))), 0, 1))))
	v122 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v115^v110&v101)<<(uint(v105)%32))), 16323072, 4))))
	v123 = int64(base.Ui64(v110)>>(uint(v108)%64)) ^ v122
	v128 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94+v105)), 0, 1))))
	v135 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v128^v123&v101)<<(uint(v105)%32))), 16323072, 4))))
	v136 = int64(base.Ui64(v123)>>(uint(v108)%64)) ^ v135
	v141 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94+int32(3))), 0, 1))))
	v148 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v141^v136&v101)<<(uint(v105)%32))), 16323072, 4))))
	v149 = int64(base.Ui64(v136)>>(uint(v108)%64)) ^ v148
	v151 = v94 + int32(4)
	if v151 != v55 {
		v94 = v151
		v97 = v149
		goto L31
	} else {
		goto L33
	}
L32:
	;
	v155 = v55
	v156 = v149
	goto L16
L33:
	;
	goto L32
L34:
	;
	v164 = base.I32_wrap_i64(v156)
	v166 = v155
	v168 = v51 - v155
	goto L37
L35:
	;
	v285 = v155
	v286 = v156
	v287 = v159
	goto L36
L36:
	;
	if int32(8) <= v287 {
		goto L40
	} else {
		goto L41
	}
L37:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+int32(12))), 0, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+int32(8))), 0, 4)))
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+int32(4))), 0, 4)))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
	v180 = v179 ^ v164
	v181 = int32(6)
	v183 = int32(1020)
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v180)>>(uint(v181)%32))&v183)), 16325120, 4)))
	v186 = int32(255)
	v188 = int32(2)
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180&v186<<(uint(v188)%32))), 16324096, 4)))
	v192 = int32(14)
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v180)>>(uint(v192)%32))&v183)), 16326144, 4)))
	v198 = int32(22)
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v180)>>(uint(v198)%32))&v183)), 16323072, 4)))
	v204 = v178 ^ (v185 ^ v190 ^ v196 ^ v202)
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v204)>>(uint(v181)%32))&v183)), 16325120, 4)))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204&v186<<(uint(v188)%32))), 16324096, 4)))
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v204)>>(uint(v192)%32))&v183)), 16326144, 4)))
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v204)>>(uint(v198)%32))&v183)), 16323072, 4)))
	v228 = v175 ^ (v209 ^ v214 ^ v220 ^ v226)
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v228)>>(uint(v181)%32))&v183)), 16325120, 4)))
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228&v186<<(uint(v188)%32))), 16324096, 4)))
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v228)>>(uint(v192)%32))&v183)), 16326144, 4)))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v228)>>(uint(v198)%32))&v183)), 16323072, 4)))
	v252 = v172 ^ (v233 ^ v238 ^ v244 ^ v250)
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v252)>>(uint(v181)%32))&v183)), 16325120, 4)))
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252&v186<<(uint(v188)%32))), 16324096, 4)))
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v252)>>(uint(v192)%32))&v183)), 16326144, 4)))
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v252)>>(uint(v198)%32))&v183)), 16323072, 4)))
	v275 = v257 ^ v262 ^ v268 ^ v274
	v276 = int32(16)
	v277 = v166 + v276
	v279 = v168 - v276
	if int32(15) < v279 {
		v164 = v275
		v166 = v277
		v168 = v279
		goto L37
	} else {
		goto L39
	}
L38:
	;
	v285 = v277
	v286 = base.I64_extend_i32_u(v275)
	v287 = v279
	goto L36
L39:
	;
	goto L38
L40:
	;
	v293 = base.I32_wrap_i64(v286)
	v295 = v285
	v297 = v51 - v285
	goto L43
L41:
	;
	v360 = v285
	v361 = v286
	goto L42
L42:
	;
	if v360 == v51 {
		v462 = v361
		goto L46
	} else {
		goto L47
	}
L43:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295+int32(4))), 0, 4)))
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 4)))
	v303 = v302 ^ v293
	v304 = int32(6)
	v306 = int32(1020)
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v303)>>(uint(v304)%32))&v306)), 16325120, 4)))
	v309 = int32(255)
	v311 = int32(2)
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303&v309<<(uint(v311)%32))), 16324096, 4)))
	v315 = int32(14)
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v303)>>(uint(v315)%32))&v306)), 16326144, 4)))
	v321 = int32(22)
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v303)>>(uint(v321)%32))&v306)), 16323072, 4)))
	v327 = v301 ^ (v308 ^ v313 ^ v319 ^ v325)
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v327)>>(uint(v304)%32))&v306)), 16325120, 4)))
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327&v309<<(uint(v311)%32))), 16324096, 4)))
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v327)>>(uint(v315)%32))&v306)), 16326144, 4)))
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v327)>>(uint(v321)%32))&v306)), 16323072, 4)))
	v350 = v332 ^ v337 ^ v343 ^ v349
	v351 = int32(8)
	v352 = v295 + v351
	v354 = v297 - v351
	if int32(7) < v354 {
		v293 = v350
		v295 = v352
		v297 = v354
		goto L43
	} else {
		goto L45
	}
L44:
	;
	v360 = v352
	v361 = base.I64_extend_i32_u(v350)
	goto L42
L45:
	;
	goto L44
L46:
	;
	goto L15
L47:
	;
	v367 = (v51 - v360) & int32(3)
	if v367 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v360-v51) {
		v462 = v394
		goto L46
	} else {
		goto L55
	}
L49:
	;
	v391 = v360
	v394 = v361
	goto L48
L50:
	;
	goto L51
L51:
	;
	v370 = v360
	v373 = v361
	v374 = v367
	goto L52
L52:
	;
	v376 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 0, 1))))
	v383 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v376^v373&int64(255))<<(uint(int32(2))%32))), 16323072, 4))))
	v386 = v383 ^ int64(base.Ui64(v373)>>(uint(int64(8))%64))
	v387 = int32(1)
	v388 = v370 + v387
	v390 = v374 - v387
	if v390 != 0 {
		v370 = v388
		v373 = v386
		v374 = v390
		goto L52
	} else {
		goto L54
	}
L53:
	;
	v391 = v388
	v394 = v386
	goto L48
L54:
	;
	goto L53
L55:
	;
	v400 = v391
	v403 = v394
	goto L56
L56:
	;
	v406 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 0, 1))))
	v407 = int64(255)
	v411 = int32(2)
	v413 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v406^v403&v407)<<(uint(v411)%32))), 16323072, 4))))
	v414 = int64(8)
	v416 = v413 ^ int64(base.Ui64(v403)>>(uint(v414)%64))
	v421 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400+int32(1))), 0, 1))))
	v428 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v421^v416&v407)<<(uint(v411)%32))), 16323072, 4))))
	v429 = int64(base.Ui64(v416)>>(uint(v414)%64)) ^ v428
	v434 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400+v411)), 0, 1))))
	v441 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v434^v429&v407)<<(uint(v411)%32))), 16323072, 4))))
	v442 = int64(base.Ui64(v429)>>(uint(v414)%64)) ^ v441
	v447 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400+int32(3))), 0, 1))))
	v454 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v447^v442&v407)<<(uint(v411)%32))), 16323072, 4))))
	v455 = int64(base.Ui64(v442)>>(uint(v414)%64)) ^ v454
	v457 = v400 + int32(4)
	if v457 != v51 {
		v400 = v457
		v403 = v455
		goto L56
	} else {
		goto L58
	}
L57:
	;
	v462 = v455
	goto L46
L58:
	;
	goto L57
L59:
	;
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v479 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 72, 8)))
	if v2 == int32(65535) {
		goto L63
	} else {
		goto L64
	}
L60:
	;
	v606 = v476
	goto L61
L61:
	;
	v620 = F__ZL28table_cache_create_empty_rowP17i_s_table_cache_tP15trx_i_s_cache_t(m, int32(27620160))
	mBase = m.M
	v621 = m.ExcPending
	if v621 != 0 {
		goto L10
	} else {
		goto L80
	}
L62:
	;
	v606 = v571 + int32(40)
	goto L61
L63:
	;
	v489 = v477
	goto L66
L64:
	;
	goto L65
L65:
	;
	v526 = v477
	goto L73
L66:
	;
	v512 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 0, 8)))
	if v479 == v512 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v514 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 32, 8)))
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v516 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v515)), 0, 8)))
	if v514 == v516 {
		v2369 = v489
		goto L2
	} else {
		goto L71
	}
L69:
	;
	goto L70
L70:
	;
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 40, 4)))
	if v518 != 0 {
		v489 = v518
		goto L66
	} else {
		goto L72
	}
L71:
	;
	goto L70
L72:
	;
	v571 = v489
	goto L62
L73:
	;
	v549 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 0, 8)))
	if v549 != v479 {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	v571 = v526
	goto L62
L75:
	;
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 40, 4)))
	if v556 != 0 {
		v526 = v556
		goto L73
	} else {
		goto L79
	}
L76:
	;
	v551 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 24, 2))))
	if v551 != v2 {
		goto L75
	} else {
		goto L77
	}
L77:
	;
	v553 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 16, 8)))
	v554 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	if v553 == v554 {
		v2369 = v526
		goto L2
	} else {
		goto L78
	}
L78:
	;
	goto L75
L79:
	;
	goto L74
L80:
	;
	v622 = int32(0)
	if v620 == v622 {
		v2369 = v622
		goto L2
	} else {
		goto L81
	}
L81:
	;
	v625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v626 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 72, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 0, 8))) = v626
	v628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v630 = v628 & int32(512)
	switch v628 & int32(7) {
	case 0:
		goto L85
	case 1:
		goto L84
	case 2:
		goto L87
	case 3:
		goto L86
	case 4:
		v647 = int32(9)
		goto L82
	default:
		goto L83
	}
L82:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 26, 1))) = uint8(v647)
	v650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621128, 0, 4)))
	v652 = l0 + int32(40)
	v653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v656&int32(8) != 0 {
		goto L100
	} else {
		goto L101
	}
L83:
	;
	v647 = int32(0)
	goto L82
L84:
	;
	if v630 != 0 {
		goto L97
	} else {
		goto L98
	}
L85:
	;
	if v630 != 0 {
		goto L94
	} else {
		goto L95
	}
L86:
	;
	if v630 != 0 {
		goto L91
	} else {
		goto L92
	}
L87:
	;
	if v630 != 0 {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v636 = int32(2)
	goto L90
L89:
	;
	v636 = int32(1)
	goto L90
L90:
	;
	v647 = v636
	goto L82
L91:
	;
	v639 = int32(4)
	goto L93
L92:
	;
	v639 = int32(3)
	goto L93
L93:
	;
	v647 = v639
	goto L82
L94:
	;
	v642 = int32(6)
	goto L96
L95:
	;
	v642 = int32(5)
	goto L96
L96:
	;
	v647 = v642
	goto L82
L97:
	;
	v645 = int32(8)
	goto L99
L98:
	;
	v645 = int32(7)
	goto L99
L99:
	;
	v647 = v645
	goto L82
L100:
	;
	v659 = v652
	goto L102
L101:
	;
	v659 = v653 + int32(16)
	goto L102
L102:
	;
	v660 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659)), 0, 4)))
	v661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v660)), 12, 4)))
	v662 = F_strlen(m, v661)
	mBase = m.M
	v667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621132, 0, 4)))
	v669 = F__Z21ha_storage_put_memlimP12ha_storage_tPKvmm(m, v650, v661, v662+int32(1), int32(16777216)-v667)
	mBase = m.M
	v670 = m.ExcPending
	if v670 != 0 {
		goto L10
	} else {
		goto L103
	}
L103:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 8, 4))) = v669
	if v669 == int32(0) {
		goto L4
	} else {
		goto L104
	}
L104:
	;
	v674 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))))
	if v674&int32(8) != 0 {
		goto L7
	} else {
		goto L105
	}
L105:
	;
	v678 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621128, 0, 4)))
	v679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v679)), 12, 4)))
	v681 = F_strlen(m, v680)
	mBase = m.M
	v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621132, 0, 4)))
	v688 = F__Z21ha_storage_put_memlimP12ha_storage_tPKvmm(m, v678, v680, v681+int32(1), int32(16777216)-v686)
	mBase = m.M
	v689 = m.ExcPending
	if v689 != 0 {
		goto L10
	} else {
		goto L106
	}
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 12, 4))) = v688
	if v688 == int32(0) {
		goto L4
	} else {
		goto L107
	}
L107:
	;
	v693 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 24, 2))) = uint16(v2)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 16, 8))) = v693
	v696 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))))
	if v696&int32(8) != 0 {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8895211), int32(8702975), int32(565))
	mBase = m.M
	v703 = m.ExcPending
	if v703 != 0 {
		goto L10
	} else {
		goto L111
	}
L109:
	;
	goto L110
L110:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v2) {
		goto L112
	} else {
		goto L113
	}
L111:
	;
	goto L1
L112:
	;
	v707 = v33 + int32(8800)
	v708 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 688, 4))) = v708
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 160, 4))) = v708
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 12, 4))) = v708
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 20, 4))) = v33 + int32(8832)
	v723 = v33 + int32(8964)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 176, 4))) = v723
	v726 = v33 + int32(8972)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 168, 4))) = v726
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 164, 4))) = v726
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 172, 4))) = v723
	goto L115
L113:
	;
	goto L114
L114:
	;
	v2221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621128, 0, 4)))
	if v2 != 0 {
		goto L338
	} else {
		goto L339
	}
L115:
	;
	goto L116
L116:
	;
	v730 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 688, 4))) = v730
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 160, 4))) = v730
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 4, 2))) = uint16(v730)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 0, 4))) = v730
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 16, 4))) = v730
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 712, 4))) = v730
	v747 = v33 + int32(8964)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 176, 4))) = v747
	v750 = v33 + int32(8972)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 168, 4))) = v750
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 164, 4))) = v750
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 172, 4))) = v747
	v754 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 6, 1))))
	v756 = v754 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 6, 1))) = uint8(v756)
	goto L119
L118:
	;
	v2213 = int32(m.ExcTag)
	v2214 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v33
	F__ZN5mtr_tD2Ev(m, v707)
	mBase = m.M
	v2218 = m.ExcPending
	if v2218 != 0 {
		goto L10
	} else {
		goto L337
	}
L119:
	;
	v758 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 0, 8)))
	v759 = F__Z16buf_page_try_get9page_id_tP5mtr_t(m, v758, v707)
	mBase = m.M
	v760 = m.ExcPending
	if v760 != 0 {
		goto L118
	} else {
		goto L120
	}
L120:
	;
	if v759 == int32(0) {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 28, 4))) = int32(0)
	F__ZN5mtr_t6commitEv(m, v707)
	mBase = m.M
	v766 = m.ExcPending
	if v766 != 0 {
		goto L118
	} else {
		goto L124
	}
L122:
	;
	goto L123
L123:
	;
	v769 = int32(300)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8192, 2))) = uint16(v769)
	v771 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v759)), 168, 4)))
	v775 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 42, 1))))
	if v775 < int32(0) {
		goto L128
	} else {
		goto L129
	}
L124:
	;
	F__ZN5mtr_tD2Ev(m, v707)
	mBase = m.M
	v768 = m.ExcPending
	if v768 != 0 {
		goto L118
	} else {
		goto L125
	}
L125:
	;
	goto L3
L126:
	;
	v893 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v896 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v893+int32(28))), 0, 4)))
	if v896&int32(1047552) == int32(0) {
		goto L150
	} else {
		goto L151
	}
L127:
	;
	v892 = v885
	goto L126
L128:
	;
	v779 = v771 + int32(99)
	v782 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771+int32(95))), 0, 2))))
	v783 = int32(8)
	v791 = int32(base.Ui32((v782<<(uint(v783)%32)|int32(base.Ui32(v782)>>(uint(v783)%32)))&int32(65528)) >> (uint(int32(3)) % 32))
	if v2 == v791 {
		v885 = v779
		goto L127
	} else {
		goto L131
	}
L129:
	;
	goto L130
L130:
	;
	v836 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771+int32(96))), 0, 2))))
	v837 = int32(8)
	v845 = int32(base.Ui32((v836<<(uint(v837)%32)|int32(base.Ui32(v836)>>(uint(v837)%32)))&int32(65528)) >> (uint(int32(3)) % 32))
	if v845 == v2 {
		goto L141
	} else {
		goto L142
	}
L131:
	;
	v794 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v799 = v791
	v800 = v779
	goto L132
L132:
	;
	if v799 == int32(1) {
		goto L134
	} else {
		goto L135
	}
L133:
	;
	v885 = v819
	goto L127
L134:
	;
	v892 = int32(0)
	goto L126
L135:
	;
	goto L136
L136:
	;
	v807 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v800-int32(2))), 0, 2))))
	v808 = int32(8)
	if v807 != 0 {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	v818 = (v794 - int32(1)) & (v800 + (v807<<(uint(v808)%32)|int32(base.Ui32(v807)>>(uint(v808)%32)))&int32(65535))
	goto L139
L138:
	;
	v818 = int32(0)
	goto L139
L139:
	;
	v819 = v771 + v818
	v822 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819-int32(4))), 0, 2))))
	v823 = int32(8)
	v831 = int32(base.Ui32((v822<<(uint(v823)%32)|int32(base.Ui32(v822)>>(uint(v823)%32)))&int32(65528)) >> (uint(int32(3)) % 32))
	if v2 != v831 {
		v799 = v831
		v800 = v819
		goto L132
	} else {
		goto L140
	}
L140:
	;
	goto L133
L141:
	;
	v892 = v771 + int32(101)
	goto L126
L142:
	;
	goto L143
L143:
	;
	v851 = v845
	v853 = int32(101)
	goto L144
L144:
	;
	if v851 == int32(1) {
		goto L146
	} else {
		goto L147
	}
L145:
	;
	v885 = v868
	goto L127
L146:
	;
	v892 = int32(0)
	goto L126
L147:
	;
	goto L148
L148:
	;
	v860 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771+v853-int32(2))), 0, 2))))
	v861 = int32(8)
	v867 = (v860<<(uint(v861)%32) | int32(base.Ui32(v860)>>(uint(v861)%32))) & int32(65535)
	v868 = v771 + v867
	v871 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v868-int32(5))), 0, 2))))
	v880 = int32(base.Ui32((v871<<(uint(v861)%32)|int32(base.Ui32(v871)>>(uint(v861)%32)))&int32(65528)) >> (uint(int32(3)) % 32))
	if v2 != v880 {
		v851 = v880
		v853 = v867
		goto L144
	} else {
		goto L149
	}
L149:
	;
	goto L145
L150:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8824238), int32(8702975), int32(617))
	mBase = m.M
	v905 = m.ExcPending
	if v905 != 0 {
		goto L118
	} else {
		goto L153
	}
L151:
	;
	goto L152
L152:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8796, 4))) = int32(0)
	v910 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v893)), 32, 4)))
	v913 = int32(1023)
	v918 = int32(base.Ui32(v896)>>(uint(int32(10))%32)) & v913
	v921 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v892, v893, v33-int32(-8192), int32(base.Ui32(v910)>>(uint(int32(20))%32))&v913, v918, v33+int32(8796))
	mBase = m.M
	v922 = m.ExcPending
	if v922 != 0 {
		goto L118
	} else {
		goto L154
	}
L153:
	;
	goto L1
L154:
	;
	v927 = int32(0)
	v929 = v927
	v930 = v927
	goto L155
L155:
	;
	if base.Ui32(v929) < base.Ui32(v918) {
		goto L157
	} else {
		goto L158
	}
L156:
	;
	v2094 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621128, 0, 4)))
	v2099 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621132, 0, 4)))
	v2101 = F__Z21ha_storage_put_memlimP12ha_storage_tPKvmm(m, v2094, v33, v930+int32(1), int32(16777216)-v2099)
	mBase = m.M
	v2102 = m.ExcPending
	if v2102 != 0 {
		goto L118
	} else {
		goto L324
	}
L157:
	;
	if v930 == int32(8192) {
		v2089 = int32(-1)
		goto L160
	} else {
		goto L161
	}
L158:
	;
	goto L159
L159:
	;
	goto L156
L160:
	;
	v929 = v929 + int32(1)
	v930 = v930 + v2089
	goto L155
L161:
	;
	v964 = int32(8192) - v930
	v965 = v930 + v33
	if v929 == int32(0) {
		goto L163
	} else {
		goto L164
	}
L162:
	;
	v1000 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v921+int32(6)+v929<<(uint(int32(1))%32))), 0, 2))))
	v1002 = v1000 & int32(49152)
	if v1002 == int32(32768) {
		v1011 = int32(-1)
		goto L169
	} else {
		goto L170
	}
L163:
	;
	v993 = v965
	v994 = v964
	v995 = int32(0)
	v996 = int32(-1)
	goto L162
L164:
	;
	goto L165
L165:
	;
	if base.Ui32(v964) <= base.Ui32(int32(2)) {
		goto L166
	} else {
		goto L167
	}
L166:
	;
	v973 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v965)), 0, 1))) = uint8(v973)
	v2089 = v973
	goto L160
L167:
	;
	goto L168
L168:
	;
	v977 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8930940, 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v965)), 2, 1))) = uint8(v977)
	v980 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8930938, 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v965)), 0, 2))) = uint16(v980)
	v986 = int32(1)
	v989 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v921+int32(4)+v929<<(uint(v986)%32))), 0, 2))))
	v993 = v965 + int32(2)
	v994 = int32(8190) - v930
	v995 = v989 & int32(16383)
	v996 = v986
	goto L162
L169:
	;
	v1012 = v995 + v892
	v1013 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v893)), 40, 4)))
	v1018 = int32(0)
	v1019 = m.G0
	v1021 = v1019 - int32(16)
	m.G0 = v1021
	if v994 == v1018 {
		v2054 = v1018
		goto L174
	} else {
		goto L175
	}
L170:
	;
	if v1002 == int32(49152) {
		goto L171
	} else {
		goto L172
	}
L171:
	;
	v1011 = int32(-2)
	goto L169
L172:
	;
	goto L173
L173:
	;
	v1011 = v1000&int32(16383) - v995
	goto L169
L174:
	;
	m.G0 = v1021 + int32(16)
	v2089 = v2054 + v996
	goto L160
L175:
	;
	if v1011 == int32(-1) {
		goto L176
	} else {
		goto L177
	}
L176:
	;
	v1030 = F_snprintf(m, v993, v994, int32(8761110), int32(0))
	mBase = m.M
	v1031 = m.ExcPending
	if v1031 != 0 {
		goto L118
	} else {
		goto L179
	}
L177:
	;
	goto L178
L178:
	;
	v1036 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1013+v929*int32(12))), 0, 4)))
	v1037 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 4, 1))))
	if base.Ui32(int32(13)) < base.Ui32(v1037) {
		goto L184
	} else {
		goto L185
	}
L179:
	;
	v1033 = v1030 + int32(1)
	if base.Ui32(v994) < base.Ui32(v1033) {
		goto L180
	} else {
		goto L181
	}
L180:
	;
	v1035 = v994
	goto L182
L181:
	;
	v1035 = v1033
	goto L182
L182:
	;
	v2054 = v1035
	goto L174
L183:
	;
	v1909 = int32(0)
	switch v994 - int32(1) {
	case 0, 1:
		v1915 = v1909
		goto L305
	case 2:
		goto L306
	default:
		goto L304
	}
L184:
	;
	if base.Ui32(int32(3)) <= base.Ui32(v994) {
		goto L250
	} else {
		goto L251
	}
L185:
	;
	v1040 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 0, 4)))
	if int32(1)<<(uint(v1037)%32)&int32(12294) == int32(0) {
		goto L186
	} else {
		goto L187
	}
L186:
	;
	if v1037 != int32(6) {
		goto L184
	} else {
		goto L189
	}
L187:
	;
	goto L188
L188:
	;
	v1124 = int32(base.Ui32(v1040) >> (uint(int32(16)) % 32))
	v1126 = v1124 & int32(32767)
	if base.Ui32(v1126) <= base.Ui32(int32(62)) {
		goto L217
	} else {
		goto L218
	}
L189:
	;
	if base.Ui32(int32(8)) < base.Ui32(v1011) {
		goto L184
	} else {
		goto L190
	}
L190:
	;
	v1051 = int64(0)
	v1054 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1012)), 0, 1))))
	if int32(0) <= base.I32_extend8_s(v1054) {
		goto L192
	} else {
		goto L193
	}
L191:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1021)), 0, 8))) = v1112
	if v1060 != 0 {
		goto L208
	} else {
		goto L209
	}
L192:
	;
	v1058 = int64(-256)
	goto L194
L193:
	;
	v1058 = v1051
	goto L194
L194:
	;
	v1060 = v1040 & int32(512)
	if v1060 != 0 {
		goto L195
	} else {
		goto L196
	}
L195:
	;
	v1061 = v1051
	goto L197
L196:
	;
	v1061 = v1058
	goto L197
L197:
	;
	if v1060 != 0 {
		goto L198
	} else {
		goto L199
	}
L198:
	;
	v1064 = v1054
	goto L200
L199:
	;
	v1064 = v1054 ^ int32(128)
	goto L200
L200:
	;
	v1068 = v1061 | base.I64_extend_i32_u(v1064)&int64(255)
	if base.Ui32(v1011) < base.Ui32(int32(2)) {
		v1112 = v1068
		goto L191
	} else {
		goto L201
	}
L201:
	;
	v1071 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1012)), 1, 1))))
	v1074 = v1071 | v1068<<(uint(int64(8))%64)
	if v1011 == int32(2) {
		v1112 = v1074
		goto L191
	} else {
		goto L202
	}
L202:
	;
	v1077 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1012)), 2, 1))))
	v1080 = v1077 | v1074<<(uint(int64(8))%64)
	if v1011 == int32(3) {
		v1112 = v1080
		goto L191
	} else {
		goto L203
	}
L203:
	;
	v1083 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1012)), 3, 1))))
	v1086 = v1083 | v1080<<(uint(int64(8))%64)
	if v1011 == int32(4) {
		v1112 = v1086
		goto L191
	} else {
		goto L204
	}
L204:
	;
	v1089 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1012)), 4, 1))))
	v1092 = v1089 | v1086<<(uint(int64(8))%64)
	if v1011 == int32(5) {
		v1112 = v1092
		goto L191
	} else {
		goto L205
	}
L205:
	;
	v1095 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1012)), 5, 1))))
	v1098 = v1095 | v1092<<(uint(int64(8))%64)
	if v1011 == int32(6) {
		v1112 = v1098
		goto L191
	} else {
		goto L206
	}
L206:
	;
	v1101 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1012)), 6, 1))))
	v1104 = v1101 | v1098<<(uint(int64(8))%64)
	if v1011 == int32(7) {
		v1112 = v1104
		goto L191
	} else {
		goto L207
	}
L207:
	;
	v1107 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1012)), 7, 1))))
	v1112 = v1107 | v1104<<(uint(int64(8))%64)
	goto L191
L208:
	;
	v1116 = int32(8427357)
	goto L210
L209:
	;
	v1116 = int32(8664913)
	goto L210
L210:
	;
	v1117 = F_snprintf(m, v993, v994, v1116, v1021)
	mBase = m.M
	v1118 = m.ExcPending
	if v1118 != 0 {
		goto L118
	} else {
		goto L211
	}
L211:
	;
	v1120 = v1117 + int32(1)
	if base.Ui32(v994) < base.Ui32(v1120) {
		goto L212
	} else {
		goto L213
	}
L212:
	;
	v1122 = v994
	goto L214
L213:
	;
	v1122 = v1120
	goto L214
L214:
	;
	v2054 = v1122
	goto L174
L215:
	;
	v1135 = m.G0
	v1137 = v1135 - int32(8208)
	m.G0 = v1137
	v1143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v1148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1124&int32(32767)<<(uint(int32(2))%32))), 18919296, 4)))
	v1151 = F_my_convert(m, v1137+int32(16), int32(8192), v1143, v1012, v1011, v1148, v1137+int32(12))
	mBase = m.M
	v1152 = m.ExcPending
	if v1152 != 0 {
		goto L118
	} else {
		goto L223
	}
L216:
	;
	if v1126 == int32(33) {
		goto L183
	} else {
		goto L222
	}
L217:
	;
	switch v1126 {
	case 0:
		goto L184
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10:
		goto L215
	case 11:
		goto L183
	default:
		goto L216
	}
L218:
	;
	goto L219
L219:
	;
	switch v1126 - int32(63) {
	case 0:
		goto L184
	case 1, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19:
		goto L215
	case 2, 20:
		goto L183
	default:
		goto L220
	}
L220:
	;
	if v1126 != int32(254) {
		goto L215
	} else {
		goto L221
	}
L221:
	;
	goto L183
L222:
	;
	goto L215
L223:
	;
	v1153 = int32(0)
	switch v994 {
	case 0:
		v1274 = v994
		goto L224
	case 1, 2:
		v1157 = v1153
		goto L226
	case 3:
		goto L227
	default:
		goto L225
	}
L224:
	;
	m.G0 = v1137 + int32(8208)
	v2054 = v1274
	goto L174
L225:
	;
	v1163 = int32(39)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v993)), 0, 1))) = uint8(v1163)
	if v1151 == int32(0) {
		goto L230
	} else {
		goto L231
	}
L226:
	;
	v1159 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1157+v993)), 0, 1))) = uint8(v1159)
	v1274 = v1157 | int32(1)
	goto L224
L227:
	;
	if v1151 != 0 {
		v1157 = v1153
		goto L226
	} else {
		goto L228
	}
L228:
	;
	v1154 = int32(10023)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v993)), 0, 2))) = uint16(v1154)
	v1157 = int32(2)
	goto L226
L229:
	;
	v1264 = int32(39)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1235+v993)), 0, 2))) = uint16(v1264)
	v1274 = v1235 + int32(2)
	goto L224
L230:
	;
	v1235 = int32(1)
	goto L229
L231:
	;
	goto L232
L232:
	;
	v1173 = int32(1)
	v1176 = v1151
	v1181 = v1137 + int32(16)
	goto L233
L233:
	;
	v1201 = v994 - v1173
	if v1201 == int32(2) {
		v1235 = v1173
		goto L229
	} else {
		goto L235
	}
L234:
	;
	v1235 = v1228
	goto L229
L235:
	;
	v1204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1181)), 0, 1))))
	if v1204 == int32(92) {
		goto L238
	} else {
		goto L239
	}
L236:
	;
	v1229 = int32(1)
	v1232 = v1176 - v1229
	if v1232 != 0 {
		v1173 = v1228
		v1176 = v1232
		v1181 = v1181 + v1229
		goto L233
	} else {
		goto L244
	}
L237:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1222+v993)), 0, 1))) = uint8(v1204)
	v1228 = v1222 + int32(1)
	goto L236
L238:
	;
	if base.Ui32(v1201) < base.Ui32(int32(4)) {
		v1235 = v1173
		goto L229
	} else {
		goto L243
	}
L239:
	;
	if v1204 == int32(39) {
		goto L238
	} else {
		goto L240
	}
L240:
	;
	if v1204 != 0 {
		v1222 = v1173
		goto L237
	} else {
		goto L241
	}
L241:
	;
	if base.Ui32(v1201) < base.Ui32(int32(4)) {
		v1235 = v1173
		goto L229
	} else {
		goto L242
	}
L242:
	;
	v1212 = int32(12380)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1173+v993)), 0, 2))) = uint16(v1212)
	v1228 = v1173 + int32(2)
	goto L236
L243:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1173+v993)), 0, 1))) = uint8(v1204)
	v1222 = v1173 + int32(1)
	goto L237
L244:
	;
	goto L234
L245:
	;
	v1900 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1871-v1313&base.B2i32(v994&int32(1) == v1900))), 0, 1))) = uint8(v1900)
	if base.Ui32(v1308) <= base.Ui32(v1312) {
		goto L301
	} else {
		goto L302
	}
L246:
	;
	v1781 = int32(1)
	v1782 = v1761 | v1781
	if v1314&v1781 != 0 {
		goto L294
	} else {
		goto L295
	}
L247:
	;
	v1754 = v1316
	v1755 = v1012
	v1761 = v1018
	goto L246
L248:
	;
	v1604 = v1314 & int32(3)
	if v1604 == int32(0) {
		goto L284
	} else {
		goto L285
	}
L249:
	;
	v1576 = v1316
	v1577 = v1012
	v1583 = v1018
	goto L248
L250:
	;
	v1305 = int32(30768)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v993)), 0, 2))) = uint16(v1305)
	v1308 = v994 - int32(2)
	v1309 = int32(1)
	v1312 = v1011 << (uint(v1309) % 32)
	v1313 = base.B2i32(base.Ui32(v1308) <= base.Ui32(v1312))
	if base.Ui32(v1308) <= base.Ui32(v1312) {
		goto L253
	} else {
		goto L254
	}
L251:
	;
	goto L252
L252:
	;
	v1570 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v993)), 0, 1))) = uint8(v1570)
	v2054 = int32(1)
	goto L174
L253:
	;
	v1314 = int32(base.Ui32(v1308) >> (uint(v1309) % 32))
	goto L255
L254:
	;
	v1314 = v1011
	goto L255
L255:
	;
	v1316 = v993 + int32(2)
	if v1316&int32(1) != 0 {
		goto L256
	} else {
		goto L257
	}
L256:
	;
	if v1314 == int32(0) {
		goto L259
	} else {
		goto L260
	}
L257:
	;
	goto L258
L258:
	;
	if v1314 == int32(0) {
		goto L271
	} else {
		goto L272
	}
L259:
	;
	v1871 = v1316
	goto L245
L260:
	;
	goto L261
L261:
	;
	if base.Ui32(v1314) < base.Ui32(int32(8)) {
		goto L247
	} else {
		goto L262
	}
L262:
	;
	if base.Ui32(v1316) < base.Ui32(v1012+v1314) {
		goto L263
	} else {
		goto L264
	}
L263:
	;
	if base.Ui32(v1012) < base.Ui32(v993+v1314<<(uint(int32(1))%32)+int32(2)) {
		goto L247
	} else {
		goto L266
	}
L264:
	;
	goto L265
L265:
	;
	v1332 = v1314 & int32(-8)
	v1336 = v1316 + v1332<<(uint(int32(1))%32)
	v1339 = v1316
	v1342 = v1012
	v1346 = v1332
	goto L267
L266:
	;
	goto L265
L267:
	;
	v1367 = int32(0)
	v1368, v1368__h = base.Simd_p_v128_load64_zero(m, v1342, v1367)
	v1370, v1370__h = base.Simd_p_fx184(m, v1368, v1368__h)
	v1371 = int32(3)
	v1373 = int32(1)
	v1375 = int32(2)
	v1387 = int32(16862128)
	v1388, v1388__h = base.Simd_p_v128_load16_splat(m, base.Simd_p_i32x4_extract_lane(v1370, v1370__h, v1367)<<(uint(v1373)%32), v1387)
	v1391, v1391__h = base.Simd_p_v128_load16_lane(m, base.Simd_p_i32x4_extract_lane(v1370, v1370__h, v1373)<<(uint(v1373)%32), v1387, v1373, v1388, v1388__h)
	v1394, v1394__h = base.Simd_p_v128_load16_lane(m, base.Simd_p_i32x4_extract_lane(v1370, v1370__h, v1375)<<(uint(v1373)%32), v1387, v1375, v1391, v1391__h)
	v1397, v1397__h = base.Simd_p_v128_load16_lane(m, base.Simd_p_i32x4_extract_lane(v1370, v1370__h, v1371)<<(uint(v1373)%32), v1387, v1371, v1394, v1394__h)
	v1401, v1401__h = base.Simd_p_fx463(m, v1368, v1368__h, v1370, v1370__h)
	v1420, v1420__h = base.Simd_p_v128_load16_lane(m, base.Simd_p_i32x4_extract_lane(v1401, v1401__h, v1367)<<(uint(v1373)%32), v1387, int32(4), v1397, v1397__h)
	v1423, v1423__h = base.Simd_p_v128_load16_lane(m, base.Simd_p_i32x4_extract_lane(v1401, v1401__h, v1373)<<(uint(v1373)%32), v1387, int32(5), v1420, v1420__h)
	v1426, v1426__h = base.Simd_p_v128_load16_lane(m, base.Simd_p_i32x4_extract_lane(v1401, v1401__h, v1375)<<(uint(v1373)%32), v1387, int32(6), v1423, v1423__h)
	v1429, v1429__h = base.Simd_p_v128_load16_lane(m, base.Simd_p_i32x4_extract_lane(v1401, v1401__h, v1371)<<(uint(v1373)%32), v1387, int32(7), v1426, v1426__h)
	v1430 = int32(8)
	v1434, v1434__h = 0xff00ff00ff00ff, 0xff00ff00ff00ff
	base.Simd_p_fx464(m, v1339, v1429, v1429__h, v1397, v1397__h, v1434, v1434__h)
	v1448 = v1346 - v1430
	if v1448 != 0 {
		v1339 = v1339 + int32(16)
		v1342 = v1342 + v1430
		v1346 = v1448
		goto L267
	} else {
		goto L269
	}
L268:
	;
	if v1314 == v1332 {
		v1871 = v1336
		goto L245
	} else {
		goto L270
	}
L269:
	;
	goto L268
L270:
	;
	v1754 = v1336
	v1755 = v1012 + v1332
	v1761 = v1332
	goto L246
L271:
	;
	v1871 = v1316
	goto L245
L272:
	;
	goto L273
L273:
	;
	if base.Ui32(v1314) < base.Ui32(int32(8)) {
		goto L249
	} else {
		goto L274
	}
L274:
	;
	if base.Ui32(v1316) < base.Ui32(v1012+v1314) {
		goto L275
	} else {
		goto L276
	}
L275:
	;
	if base.Ui32(v1012) < base.Ui32(v993+v1314<<(uint(int32(1))%32)+int32(2)) {
		goto L249
	} else {
		goto L278
	}
L276:
	;
	goto L277
L277:
	;
	v1463 = v1314 & int32(-8)
	v1467 = v1316 + v1463<<(uint(int32(1))%32)
	v1470 = v1316
	v1473 = v1012
	v1477 = v1463
	v1480, v1480__h = 0x0, 0x0
	goto L279
L278:
	;
	goto L277
L279:
	;
	v1498 = int32(0)
	v1499, v1499__h = base.Simd_p_v128_load64_zero(m, v1473, v1498)
	v1503, v1503__h = base.Simd_p_fx463(m, v1499, v1499__h, v1480, v1480__h)
	v1504 = int32(3)
	v1506 = int32(1)
	v1508 = int32(2)
	v1521, v1521__h = base.Simd_p_fx184(m, v1499, v1499__h)
	v1538 = int32(16862128)
	v1539, v1539__h = base.Simd_p_v128_load16_splat(m, base.Simd_p_i32x4_extract_lane(v1521, v1521__h, v1498)<<(uint(v1506)%32), v1538)
	v1542, v1542__h = base.Simd_p_v128_load16_lane(m, base.Simd_p_i32x4_extract_lane(v1521, v1521__h, v1506)<<(uint(v1506)%32), v1538, v1506, v1539, v1539__h)
	v1545, v1545__h = base.Simd_p_v128_load16_lane(m, base.Simd_p_i32x4_extract_lane(v1521, v1521__h, v1508)<<(uint(v1506)%32), v1538, v1508, v1542, v1542__h)
	v1548, v1548__h = base.Simd_p_v128_load16_lane(m, base.Simd_p_i32x4_extract_lane(v1521, v1521__h, v1504)<<(uint(v1506)%32), v1538, v1504, v1545, v1545__h)
	v1551, v1551__h = base.Simd_p_v128_load16_lane(m, base.Simd_p_i32x4_extract_lane(v1503, v1503__h, v1498)<<(uint(v1506)%32), v1538, int32(4), v1548, v1548__h)
	v1554, v1554__h = base.Simd_p_v128_load16_lane(m, base.Simd_p_i32x4_extract_lane(v1503, v1503__h, v1506)<<(uint(v1506)%32), v1538, int32(5), v1551, v1551__h)
	v1557, v1557__h = base.Simd_p_v128_load16_lane(m, base.Simd_p_i32x4_extract_lane(v1503, v1503__h, v1508)<<(uint(v1506)%32), v1538, int32(6), v1554, v1554__h)
	v1560, v1560__h = base.Simd_p_v128_load16_lane(m, base.Simd_p_i32x4_extract_lane(v1503, v1503__h, v1504)<<(uint(v1506)%32), v1538, int32(7), v1557, v1557__h)
	base.Simd_p_v128_store(m, v1470, v1498, v1560, v1560__h)
	v1563 = int32(8)
	v1568 = v1477 - v1563
	if v1568 != 0 {
		v1470 = v1470 + int32(16)
		v1473 = v1473 + v1563
		v1477 = v1568
		v1480, v1480__h = v1521, v1521__h
		goto L279
	} else {
		goto L281
	}
L280:
	;
	if v1314 == v1463 {
		v1871 = v1467
		goto L245
	} else {
		goto L282
	}
L281:
	;
	goto L280
L282:
	;
	v1576 = v1467
	v1577 = v1012 + v1463
	v1583 = v1463
	goto L248
L283:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v1583-v1314) {
		v1871 = v1652
		goto L245
	} else {
		goto L290
	}
L284:
	;
	v1651 = v1583
	v1652 = v1576
	v1653 = v1577
	goto L283
L285:
	;
	goto L286
L286:
	;
	v1611 = v1576
	v1612 = v1577
	v1613 = v1604
	goto L287
L287:
	;
	v1638 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1612)), 0, 1))))
	v1639 = int32(1)
	v1641 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1638<<(uint(v1639)%32))), 16862128, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1611)), 0, 2))) = uint16(v1641)
	v1644 = v1612 + v1639
	v1646 = v1611 + int32(2)
	v1648 = v1613 - v1639
	if v1648 != 0 {
		v1611 = v1646
		v1612 = v1644
		v1613 = v1648
		goto L287
	} else {
		goto L289
	}
L288:
	;
	v1651 = v1604 + v1583
	v1652 = v1646
	v1653 = v1644
	goto L283
L289:
	;
	goto L288
L290:
	;
	v1686 = v1652
	v1687 = v1653
	v1688 = v1314 - v1651
	goto L291
L291:
	;
	v1713 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1687)), 0, 1))))
	v1714 = int32(1)
	v1716 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1713<<(uint(v1714)%32))), 16862128, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1686)), 0, 2))) = uint16(v1716)
	v1718 = int32(2)
	v1722 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1687+v1714)), 0, 1))))
	v1725 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1722<<(uint(v1714)%32))), 16862128, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1686+v1718)), 0, 2))) = uint16(v1725)
	v1727 = int32(4)
	v1731 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1687+v1718)), 0, 1))))
	v1734 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1731<<(uint(v1714)%32))), 16862128, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1686+v1727)), 0, 2))) = uint16(v1734)
	v1740 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1687+int32(3))), 0, 1))))
	v1743 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1740<<(uint(v1714)%32))), 16862128, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1686+int32(6))), 0, 2))) = uint16(v1743)
	v1748 = v1686 + int32(8)
	v1750 = v1688 - v1727
	if v1750 != 0 {
		v1686 = v1748
		v1687 = v1687 + v1727
		v1688 = v1750
		goto L291
	} else {
		goto L293
	}
L292:
	;
	v1871 = v1748
	goto L245
L293:
	;
	goto L292
L294:
	;
	v1785 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1755)), 0, 1))))
	v1786 = int32(1)
	v1788 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1785<<(uint(v1786)%32))), 16862128, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1754)), 0, 1))) = uint8(v1788)
	v1790 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1755)), 0, 1))))
	v1793 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1790<<(uint(v1786)%32))), 16862129, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1754)), 1, 1))) = uint8(v1793)
	v1799 = v1754 + int32(2)
	v1800 = v1755 + v1786
	v1801 = v1782
	goto L296
L295:
	;
	v1799 = v1754
	v1800 = v1755
	v1801 = v1761
	goto L296
L296:
	;
	if v1782 == v1314 {
		v1871 = v1799
		goto L245
	} else {
		goto L297
	}
L297:
	;
	v1807 = v1799
	v1808 = v1800
	v1809 = v1314 - v1801
	goto L298
L298:
	;
	v1834 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1808)), 0, 1))))
	v1835 = int32(1)
	v1837 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1834<<(uint(v1835)%32))), 16862128, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1807)), 0, 1))) = uint8(v1837)
	v1841 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1808)), 0, 1))))
	v1844 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1841<<(uint(v1835)%32))), 16862129, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1807+v1835)), 0, 1))) = uint8(v1844)
	v1846 = int32(2)
	v1849 = v1808 + v1835
	v1850 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1849)), 0, 1))))
	v1853 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1850<<(uint(v1835)%32))), 16862128, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1807+v1846)), 0, 1))) = uint8(v1853)
	v1857 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1849)), 0, 1))))
	v1860 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1857<<(uint(v1835)%32))), 16862129, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1807+int32(3))), 0, 1))) = uint8(v1860)
	v1865 = v1807 + int32(4)
	v1867 = v1809 - v1846
	if v1867 != 0 {
		v1807 = v1865
		v1808 = v1808 + v1846
		v1809 = v1867
		goto L298
	} else {
		goto L300
	}
L299:
	;
	v1871 = v1865
	goto L245
L300:
	;
	goto L299
L301:
	;
	v1908 = v994
	goto L303
L302:
	;
	v1908 = v1312 + int32(3)
	goto L303
L303:
	;
	v2054 = v1908
	goto L174
L304:
	;
	v1921 = int32(39)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v993)), 0, 1))) = uint8(v1921)
	if v1011 == int32(0) {
		goto L309
	} else {
		goto L310
	}
L305:
	;
	v1917 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1915+v993)), 0, 1))) = uint8(v1917)
	v2054 = v1915 | int32(1)
	goto L174
L306:
	;
	if v1011 != 0 {
		v1915 = v1909
		goto L305
	} else {
		goto L307
	}
L307:
	;
	v1912 = int32(10023)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v993)), 0, 2))) = uint16(v1912)
	v1915 = int32(2)
	goto L305
L308:
	;
	v2020 = int32(39)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1991+v993)), 0, 2))) = uint16(v2020)
	v2054 = v1991 + int32(2)
	goto L174
L309:
	;
	v1991 = int32(1)
	goto L308
L310:
	;
	goto L311
L311:
	;
	v1929 = int32(1)
	v1930 = v1011
	v1932 = v1012
	goto L312
L312:
	;
	v1957 = v994 - v1929
	if v1957 == int32(2) {
		v1991 = v1929
		goto L308
	} else {
		goto L314
	}
L313:
	;
	v1991 = v1984
	goto L308
L314:
	;
	v1960 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1932)), 0, 1))))
	if v1960 == int32(92) {
		goto L317
	} else {
		goto L318
	}
L315:
	;
	v1985 = int32(1)
	v1988 = v1930 - v1985
	if v1988 != 0 {
		v1929 = v1984
		v1930 = v1988
		v1932 = v1932 + v1985
		goto L312
	} else {
		goto L323
	}
L316:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1978+v993)), 0, 1))) = uint8(v1960)
	v1984 = v1978 + int32(1)
	goto L315
L317:
	;
	if base.Ui32(v1957) < base.Ui32(int32(4)) {
		v1991 = v1929
		goto L308
	} else {
		goto L322
	}
L318:
	;
	if v1960 == int32(39) {
		goto L317
	} else {
		goto L319
	}
L319:
	;
	if v1960 != 0 {
		v1978 = v1929
		goto L316
	} else {
		goto L320
	}
L320:
	;
	if base.Ui32(v1957) < base.Ui32(int32(4)) {
		v1991 = v1929
		goto L308
	} else {
		goto L321
	}
L321:
	;
	v1968 = int32(12380)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1929+v993)), 0, 2))) = uint16(v1968)
	v1984 = v1929 + int32(2)
	goto L315
L322:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1929+v993)), 0, 1))) = uint8(v1960)
	v1978 = v1929 + int32(1)
	goto L316
L323:
	;
	goto L313
L324:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 28, 4))) = v2101
	v2104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8796, 4)))
	if v2104 == int32(0) {
		goto L325
	} else {
		goto L326
	}
L325:
	;
	F__ZN5mtr_t6commitEv(m, v707)
	mBase = m.M
	v2182 = m.ExcPending
	if v2182 != 0 {
		goto L118
	} else {
		goto L336
	}
L326:
	;
	if v33-int32(-8192) == v921 {
		goto L327
	} else {
		goto L328
	}
L327:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8582574), int32(8702975), int32(642))
	mBase = m.M
	v2114 = m.ExcPending
	if v2114 != 0 {
		goto L118
	} else {
		goto L330
	}
L328:
	;
	goto L329
L329:
	;
	v2115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2104)), 8, 4)))
	if v2115 == int32(0) {
		goto L325
	} else {
		goto L331
	}
L330:
	;
	goto L1
L331:
	;
	v2118 = v2115
	goto L332
L332:
	;
	v2148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2118)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v2104, v2118)
	mBase = m.M
	v2150 = m.ExcPending
	if v2150 != 0 {
		goto L118
	} else {
		goto L334
	}
L333:
	;
	goto L325
L334:
	;
	if v2148 != 0 {
		v2118 = v2148
		goto L332
	} else {
		goto L335
	}
L335:
	;
	goto L333
L336:
	;
	goto L5
L337:
	;
	{
		m.ExcTag = uint32(v2213)
		m.ExcVals[0] = uint64(v2214)
		m.ExcPending = 1
	}
	goto L10
L338:
	;
	v2224 = int32(8660819)
	goto L340
L339:
	;
	v2224 = int32(8660797)
	goto L340
L340:
	;
	if v2 != 0 {
		goto L341
	} else {
		goto L342
	}
L341:
	;
	v2227 = int32(23)
	goto L343
L342:
	;
	v2227 = int32(22)
	goto L343
L343:
	;
	v2230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621132, 0, 4)))
	v2232 = F__Z21ha_storage_put_memlimP12ha_storage_tPKvmm(m, v2221, v2224, v2227, int32(16777216)-v2230)
	mBase = m.M
	v2233 = m.ExcPending
	if v2233 != 0 {
		goto L10
	} else {
		goto L344
	}
L344:
	;
	goto L6
L345:
	;
	return int32(0)
L346:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L347:
	;
	goto L4
L348:
	;
	if v2281 != 0 {
		goto L3
	} else {
		goto L349
	}
L349:
	;
	goto L4
}
func F__ZN16Cached_item_real3cmpEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 float64
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 float64
	_ = v15
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 128, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) float64)(m, v4)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 74, 1))))
		v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
		if v12 != v13 {
			*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v7
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v12)
			return int32(1)
		} else {
			v15 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
			if base.F64_ne(v7, v15) != 0 {
				*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v7
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v12)
				return int32(1)
			} else {
				return int32(0)
			}
		}
	}
}
func F__ZN16Global_read_lock34make_global_read_lock_block_commitEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	v4 = int32(1)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v5 == v4 {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2128, 4)))
		v14 = F__ZN11MDL_context19upgrade_shared_lockEP10MDL_ticket13enum_mdl_typed(m, l1+int32(296), v10, int32(6), base.F64_convert_i32_u(v12))
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			if v14 != 0 {
				v21 = v4
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(2)
				v21 = int32(0)
			}
			return v21
		}
	} else {
		v21 = int32(0)
		return v21
	}
}
func F__ZN16Json_schema_enumD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16747884)
	F_my_hash_free(m, l0+int32(32))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		m.ExcPending = 0
		m.G0 = v3
		F__ZSt9terminatev(m)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		return l0
	}
}
func F__ZN16Log_event_writer10write_dataEPKhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	if l2 == int32(0) {
		return int32(0)
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		if v10 != 0 {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			v12 = F_crc32_z(m, v11, l1, l2)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v12
		} else {
		}
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v15 = int32(1)
		v17 = l0 + v14>>(uint(v15)%32)
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v14&v15 != 0 {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+v18)), 0, 4)))
			v24 = v23
		} else {
			v24 = v18
		}
		v25 = m.T0[v24].(func(*base.Module, int32, int32, int32) int32)(m, v17, l1, l2)
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return int32(0)
		} else {
			return v25
		}
	}
}
func F__ZN16Opt_hints_global21append_hint_argumentsEP3THD14opt_hints_enumP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	if l2 == int32(6) {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
		m.T0[v9].(func(*base.Module, int32, int32, int32))(m, v7, l1, l3)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return
		} else {
			return
		}
	} else {
		return
	}
}
func F__ZN16Protocol_discard14store_longlongExb(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	return int32(0)
}
func F__ZN16Rowid_seq_cursor4nextEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int64
	_ = v5
	var v6 int64
	_ = v6
	var v7 int64
	_ = v7
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v22 int32
	_ = v22
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v4 != 0 {
		v5 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 8, 8)))
		v6 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
		v7 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))))
		if base.Ui64(v6*v7) < base.Ui64(v5) {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v6 + int64(1)
			return int32(0)
		} else {
			return int32(-1)
		}
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
		if v12 != v13 {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v12 + v22
			return int32(0)
		} else {
			return int32(-1)
		}
	}
}
func F__ZN17Aggregator_simple5setupEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 904, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32, int32) int32)(m, v3, l1)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F__ZN17Gis_multi_polygon13init_from_wkbEPKcjN8Geometry12wkbByteOrderEP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v107 int32
	_ = v107
	v6 = int32(0)
	if base.Ui32(l2) < base.Ui32(int32(4)) {
		v107 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v107
L2:
	;
	if l3 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v25 = int32(4)
	v26 = l4 + v25
	v29 = F__ZN13Binary_string7reserveEmm(m, v26, v25, int32(512))
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v24 = v11
	goto L3
L5:
	;
	goto L6
L6:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v18 = int32(8)
	v24 = int32(base.Ui32((v12^base.I32_rotr(v12, int32(16)))&int32(-16711936))>>(uint(v18)%32)) ^ base.I32_rotr(v12, v18)
	goto L3
L7:
	;
	return int32(0)
L8:
	;
	if v29 != 0 {
		v107 = v6
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v34)), 0, 4))) = v24
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	v38 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v37 + v38
	v42 = l1 + v38
	if v24 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v45 = v24
	v47 = l2 - int32(4)
	v48 = v42
	goto L13
L11:
	;
	v95 = v42
	goto L12
L12:
	;
	v107 = v95 - l1
	goto L1
L13:
	;
	if base.Ui32(v47) < base.Ui32(int32(5)) {
		v107 = v6
		goto L1
	} else {
		goto L15
	}
L14:
	;
	v95 = v89
	goto L12
L15:
	;
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 1))))
	if base.Ui32(int32(1)) < base.Ui32(v55) {
		v107 = v6
		goto L1
	} else {
		goto L16
	}
L16:
	;
	v60 = F__ZN13Binary_string7reserveEmm(m, v26, int32(5), int32(512))
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L7
	} else {
		goto L17
	}
L17:
	;
	if v60 != 0 {
		v107 = v6
		goto L1
	} else {
		goto L18
	}
L18:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	v63 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v62 + v63
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62+v66)), 0, 1))) = uint8(v63)
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+v71)), 0, 4))) = int32(3)
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v75 + int32(4)
	v79 = int32(5)
	v80 = v48 + v79
	v82 = v47 - v79
	v83 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 1))))
	v84 = F__ZN11Gis_polygon13init_from_wkbEPKcjN8Geometry12wkbByteOrderEP6String(m, l4, v80, v82, v83, l4)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L7
	} else {
		goto L19
	}
L19:
	;
	if v84 == int32(0) {
		v107 = v6
		goto L1
	} else {
		goto L20
	}
L20:
	;
	v89 = v84 + v80
	v91 = v45 - int32(1)
	if v91 != 0 {
		v45 = v91
		v47 = v82 - v84
		v48 = v89
		goto L13
	} else {
		goto L21
	}
L21:
	;
	goto L14
}
func F__ZN17TRP_ROR_INTERSECT10make_quickEP5PARAMbP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59, v59__h uint64
	_, _ = v59, v59__h
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int64
	_ = v76
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v89 int64
	_ = v89
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v219 int64
	_ = v219
	var v221 float64
	_ = v221
	v11 = m.G0
	v13 = F__Znwm(m, int32(112))
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if l2 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))))
	v22 = base.B2i32(v19 == int32(0))
	goto L5
L4:
	;
	v22 = int32(0)
	goto L5
L5:
	;
	v23 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4))) = v23
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 1))) = uint8(v23)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(16757540)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 109, 1))) = uint8(v23)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 108, 1))) = uint8(v22)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 104, 4))) = v18
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 4))) = int32(18586424)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 8))) = int64(64)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 56, 4))) = v13 + int32(52)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 4))) = v43
	goto L6
L6:
	;
	if l3 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 44, 4))) = v71
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v93 != v94 {
		goto L22
	} else {
		goto L23
	}
L8:
	;
	v75 = int32(m.ExcTag)
	v76 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	if v13 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L9:
	;
	if l3 != 0 {
		goto L14
	} else {
		goto L15
	}
L10:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414860, 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2284, 4)))
	F__Z14init_sql_allocjP11st_mem_rootjjm(m, v48, v13+int32(68), v51, int32(0), int32(65536))
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L8
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 100, 4))) = int32(0)
	v59, v59__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v13, int32(84), v59, v59__h)
	base.Simd_p_v128_store(m, v13, int32(68), v59, v59__h)
	v65 = v17
	goto L9
L13:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4)))
	v65 = v56
	goto L9
L14:
	;
	v68 = l3
	goto L16
L15:
	;
	v68 = v13 + int32(68)
	goto L16
L16:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 396, 4)))
	v71 = F_alloc_root(m, v68, v70)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L8
	} else {
		goto L17
	}
L17:
	;
	goto L7
L18:
	;
	{
		m.ExcTag = uint32(v75)
		m.ExcVals[0] = uint64(v76)
		m.ExcPending = 1
	}
	goto L1
L19:
	;
	F_dlfree(m, v13)
	mBase = m.M
	goto L18
L20:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v82 == int32(0) {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v86 = F_malloc_usable_size(m, v13)
	mBase = m.M
	v89 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v86))
	goto L19
L22:
	;
	v101 = v93
	goto L25
L23:
	;
	goto L24
L24:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v200 != 0 {
		goto L55
	} else {
		goto L56
	}
L25:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 24, 4)))
	v111 = F__Z16get_quick_selectP5PARAMjP7SEL_ARGjjP11st_mem_root(m, l1, v107, v108, int32(72), int32(0), v68)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L1
	} else {
		goto L28
	}
L26:
	;
	goto L24
L27:
	;
	v187 = v101 + int32(4)
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v187 != v188 {
		v101 = v187
		goto L25
	} else {
		goto L54
	}
L28:
	;
	if v111 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v113 = m.G0
	goto L33
L30:
	;
	goto L31
L31:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 4, 4)))
	m.T0[v181].(func(*base.Module, int32))(m, v13)
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L1
	} else {
		goto L53
	}
L32:
	;
	if v173 == int32(0) {
		goto L27
	} else {
		goto L52
	}
L33:
	;
	v114 = m.G1
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+int32(372))), 0, 4)))
	goto L36
L34:
	;
	v127 = int32(1)
	if v119 == int32(0) {
		v170 = v127
		goto L39
	} else {
		goto L40
	}
L35:
	;
	m.ExcPending = 0
	m.G0 = v113
	F__ZSt9terminatev(m)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L1
	} else {
		goto L38
	}
L36:
	;
	v119 = F_thd_alloc(m, v117, int32(8))
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L35
	} else {
		goto L37
	}
L37:
	;
	goto L34
L38:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L39:
	;
	v173 = v170
	goto L32
L40:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 32, 4)))
	v131 = F_alloc_root(m, v68, v130)
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L1
	} else {
		goto L41
	}
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 4, 4))) = v131
	if v131 == int32(0) {
		v170 = v127
		goto L39
	} else {
		goto L42
	}
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4))) = v111
	goto L43
L43:
	;
	v137 = m.G1
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+int32(372))), 0, 4)))
	goto L46
L44:
	;
	if v142 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L45:
	;
	m.ExcPending = 0
	m.G0 = v113
	F__ZSt9terminatev(m)
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L1
	} else {
		goto L48
	}
L46:
	;
	v142 = F_thd_alloc(m, v140, int32(8))
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L45
	} else {
		goto L47
	}
L47:
	;
	goto L44
L48:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L49:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4))) = int32(0)
	v173 = int32(1)
	goto L32
L50:
	;
	goto L51
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4))) = v119
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4))) = int32(18586424)
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4))) = v142
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 56, 4)))
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 56, 4))) = v162
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 4))) = v164 + int32(1)
	v170 = int32(0)
	goto L39
L52:
	;
	goto L31
L53:
	;
	return int32(0)
L54:
	;
	goto L26
L55:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 4)))
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 24, 4)))
	v205 = F__Z16get_quick_selectP5PARAMjP7SEL_ARGjjP11st_mem_root(m, l1, v201, v202, int32(72), int32(0), v68)
	mBase = m.M
	v206 = m.ExcPending
	if v206 != 0 {
		goto L1
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	v219 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8))) = v219
	v221 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 8))) = v221
	return v13
L58:
	;
	if v205 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 4, 4)))
	m.T0[v210].(func(*base.Module, int32))(m, v13)
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L1
	} else {
		goto L62
	}
L60:
	;
	goto L61
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 64, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 4))) = v205
	goto L57
L62:
	;
	return int32(0)
}
func F__ZN17binlog_cache_data24init_file_reserved_bytesEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v56 int32
	_ = v56
	v4 = m.G0
	v6 = v4 - int32(544)
	m.G0 = v6
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	if v8 != int32(-1) {
		v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27470920, 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4))) = v48
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = base.I64_extend_i32_u(v48)
		v56 = int32(0)
		m.G0 = v6 + int32(544)
		return v56
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 8))) = base.I64_extend_i32_u(l0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4))) = l0 + int32(120)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4))) = v11
		v24 = F_snprintf(m, v6+int32(32), int32(512), int32(8425194), v6+int32(16))
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return int32(0)
		} else {
			v32 = F_my_open(m, v6+int32(32), int32(335548416), int32(16))
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = v32
				if int32(0) <= v32 {
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27470920, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4))) = v48
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = base.I64_extend_i32_u(v48)
					v56 = int32(0)
					m.G0 = v6 + int32(544)
					return v56
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = v6 + int32(32)
					F__Z15sql_print_errorPKcz(m, int32(8510519), v6)
					mBase = m.M
					v42 = m.ExcPending
					if v42 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = int32(-1)
						v56 = int32(1)
						m.G0 = v6 + int32(544)
						return v56
					}
				}
			}
		}
	}
}
func F__ZN17group_commit_lock7acquireEyPK19completion_callback(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int64
	_ = v15
	var v18 int64
	_ = v18
	var v21 int64
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v82 int64
	_ = v82
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v106 int64
	_ = v106
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v148 int64
	_ = v148
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v160 int64
	_ = v160
	var v163 int64
	_ = v163
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v309 int32
	_ = v309
	var v313 int32
	_ = v313
	var v314 int64
	_ = v314
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v328 int32
	_ = v328
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v15 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(24), 8)))))
	if base.Ui64(v15) < base.Ui64(l1) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v12 + int32(16)
	return v328
L2:
	;
	v32 = m.G1
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(488))), 0, 1))))
	if v35 != 0 {
		goto L12
	} else {
		goto L13
	}
L3:
	;
	v18 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(32), 8)))))
	if base.Ui64(v18) < base.Ui64(l1) {
		goto L2
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v23 = int32(1)
	if l2 == int32(0) {
		v328 = v23
		goto L1
	} else {
		goto L8
	}
L6:
	;
	v21 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(24), 8)))))
	if base.Ui64(v21) < base.Ui64(l1) {
		goto L2
	} else {
		goto L7
	}
L7:
	;
	goto L5
L8:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	m.T0[v27].(func(*base.Module, int32))(m, v26)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	return int32(0)
L10:
	;
	v328 = v23
	goto L1
L11:
	;
	v66 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 88, 1))) = uint8(v66)
	v71 = v64 + int32(8)
	goto L19
L12:
	;
	v36 = m.G1
	v38 = v36 + int32(392)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 8))) = l1
	v64 = v38
	goto L11
L13:
	;
	goto L14
L14:
	;
	v40 = m.G1
	v42 = v40 + int32(488)
	v43 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))) = uint8(v43)
	v48 = F___cxa_thread_atexit(m, int32(12554), int32(0), int32(8388608))
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L9
	} else {
		goto L15
	}
L15:
	;
	v51 = v40 + int32(392)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 8))) = l1
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
	if v53 != 0 {
		v64 = v51
		goto L11
	} else {
		goto L16
	}
L16:
	;
	v54 = m.G1
	v57 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(488))), 0, 1))) = uint8(v57)
	v62 = F___cxa_thread_atexit(m, int32(12554), int32(0), int32(8388608))
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L9
	} else {
		goto L17
	}
L17:
	;
	v64 = v51
	goto L11
L18:
	;
	v328 = v321
	goto L1
L19:
	;
	v77 = int32(0)
	goto L22
L20:
	;
	v321 = v297
	goto L18
L21:
	;
	v313 = int32(m.ExcTag)
	v314 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	if v309 != 0 {
		goto L94
	} else {
		goto L95
	}
L22:
	;
	v82 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(24), 8)))))
	if base.Ui64(l1) <= base.Ui64(v82) {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	v297 = int32(1)
	if l2 == int32(0) {
		v321 = v297
		goto L18
	} else {
		goto L92
	}
L24:
	;
	goto L23
L25:
	;
	v84 = m.G1
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84+int32(488))), 0, 1))))
	if v87 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	goto L27
L27:
	;
	F__ZNSt3__25mutex4lockEv(m, l0)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		v309 = v77
		goto L21
	} else {
		goto L33
	}
L28:
	;
	v90 = m.G1
	v93 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+int32(488))), 0, 1))) = uint8(v93)
	v98 = F___cxa_thread_atexit(m, int32(12554), int32(0), int32(8388608))
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		v309 = v77
		goto L21
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 88, 1))))
	if v100 != int32(1) {
		goto L24
	} else {
		goto L32
	}
L31:
	;
	goto L30
L32:
	;
	goto L27
L33:
	;
	v106 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(24), 8)))))
	if base.Ui64(l1) <= base.Ui64(v106) {
		goto L38
	} else {
		goto L39
	}
L34:
	;
	v175 = m.G1
	v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175+int32(488))), 0, 1))))
	if v178 != 0 {
		goto L63
	} else {
		goto L64
	}
L35:
	;
	F__ZNSt3__25mutex6unlockEv(m, l0)
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		v309 = v171
		goto L21
	} else {
		goto L61
	}
L36:
	;
	if l2 == int32(0) {
		goto L34
	} else {
		goto L55
	}
L37:
	;
	v141 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))) = uint8(v141)
	v144 = int32(0)
	if l2 == v144 {
		v171 = v141
		v172 = v144
		goto L35
	} else {
		goto L53
	}
L38:
	;
	v108 = m.G1
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+int32(488))), 0, 1))))
	if v111 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	goto L40
L40:
	;
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))))
	if v139 != 0 {
		goto L36
	} else {
		goto L52
	}
L41:
	;
	v114 = m.G1
	v117 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+int32(488))), 0, 1))) = uint8(v117)
	v122 = F___cxa_thread_atexit(m, int32(12554), int32(0), int32(8388608))
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		v309 = v77
		goto L21
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v124 = int32(1)
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 88, 1))))
	if v125 == v124 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	goto L43
L45:
	;
	v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))))
	if v128 != int32(1) {
		goto L37
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	F__ZNSt3__25mutex6unlockEv(m, l0)
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		v309 = v77
		goto L21
	} else {
		goto L49
	}
L48:
	;
	goto L47
L49:
	;
	if l2 == int32(0) {
		v321 = v124
		goto L18
	} else {
		goto L50
	}
L50:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	m.T0[v136].(func(*base.Module, int32))(m, v135)
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		v309 = v77
		goto L21
	} else {
		goto L51
	}
L51:
	;
	v321 = v124
	goto L18
L52:
	;
	goto L37
L53:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = l1
	v148 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v148
	F__ZNSt3__26vectorI11st_point_2dNS_9allocatorIS1_EEE9push_backB8ne200100ERKS1_(m, l0+int32(48), v12)
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		v309 = v141
		goto L21
	} else {
		goto L54
	}
L54:
	;
	v171 = v141
	v172 = v144
	goto L35
L55:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if v156 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v160 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(32), 8)))))
	if base.Ui64(v160) < base.Ui64(l1) {
		goto L34
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = l1
	v163 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v163
	v165 = int32(1)
	F__ZNSt3__26vectorI11st_point_2dNS_9allocatorIS1_EEE9push_backB8ne200100ERKS1_(m, l0+int32(48), v12)
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		v309 = v165
		goto L21
	} else {
		goto L60
	}
L59:
	;
	goto L58
L60:
	;
	v171 = v165
	v172 = int32(2)
	goto L35
L61:
	;
	v321 = v172
	goto L18
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v64
	F__ZNSt3__25mutex6unlockEv(m, l0)
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		v309 = v220
		goto L21
	} else {
		goto L73
	}
L63:
	;
	v179 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 88, 1))) = uint8(v179)
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 84, 4))) = v181
	v220 = v77
	goto L62
L64:
	;
	goto L65
L65:
	;
	v183 = m.G1
	v185 = v183 + int32(488)
	v186 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 1))) = uint8(v186)
	v191 = F___cxa_thread_atexit(m, int32(12554), int32(0), int32(8388608))
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		v309 = v185
		goto L21
	} else {
		goto L66
	}
L66:
	;
	v193 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 88, 1))) = uint8(v193)
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v196 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 1))))
	if v196 != 0 {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 84, 4))) = v195
	v220 = v185
	goto L62
L68:
	;
	goto L69
L69:
	;
	v198 = m.G1
	v200 = v198 + int32(488)
	v201 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 1))) = uint8(v201)
	v206 = F___cxa_thread_atexit(m, int32(12554), int32(0), int32(8388608))
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		v309 = v200
		goto L21
	} else {
		goto L70
	}
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 84, 4))) = v195
	v209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 1))))
	if v209 != 0 {
		v220 = v200
		goto L62
	} else {
		goto L71
	}
L71:
	;
	v210 = m.G1
	v213 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210+int32(488))), 0, 1))) = uint8(v213)
	v218 = F___cxa_thread_atexit(m, int32(12554), int32(0), int32(8388608))
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		v309 = v200
		goto L21
	} else {
		goto L72
	}
L72:
	;
	v220 = v200
	goto L62
L73:
	;
	v225 = int32(0)
	F_thd_wait_begin(m, v225, int32(9))
	mBase = m.M
	v229 = m.ExcPending
	if v229 != 0 {
		v309 = v225
		goto L21
	} else {
		goto L74
	}
L74:
	;
	v230 = m.G1
	v233 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230+int32(488))), 0, 1))))
	if v233 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v236 = m.G1
	v239 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236+int32(488))), 0, 1))) = uint8(v239)
	v244 = F___cxa_thread_atexit(m, int32(12554), int32(0), int32(8388608))
	mBase = m.M
	v245 = m.ExcPending
	if v245 != 0 {
		v309 = v225
		goto L21
	} else {
		goto L78
	}
L76:
	;
	goto L77
L77:
	;
	v246 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 1))) = uint8(v246)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v71
	F__ZNSt3__25mutex4lockEv(m, v71)
	mBase = m.M
	v250 = m.ExcPending
	if v250 != 0 {
		v309 = v225
		goto L21
	} else {
		goto L79
	}
L78:
	;
	goto L77
L79:
	;
	v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 1))))
	if v251 != 0 {
		goto L82
	} else {
		goto L83
	}
L80:
	;
	F_thd_wait_end(m, int32(0))
	mBase = m.M
	v296 = m.ExcPending
	if v296 != 0 {
		v309 = v225
		goto L21
	} else {
		goto L91
	}
L81:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	F__ZNSt3__25mutex6unlockEv(m, v282)
	mBase = m.M
	v284 = m.ExcPending
	if v284 != 0 {
		v309 = v225
		goto L21
	} else {
		goto L90
	}
L82:
	;
	v252 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 1))) = uint8(v252)
	goto L81
L83:
	;
	goto L84
L84:
	;
	goto L85
L85:
	;
	F__ZNSt3__218condition_variable4waitERNS_11unique_lockINS_5mutexEEE(m, v64+int32(32), v12)
	mBase = m.M
	v264 = m.ExcPending
	if v264 != 0 {
		v309 = v225
		goto L21
	} else {
		goto L87
	}
L86:
	;
	v268 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 1))) = uint8(v268)
	v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 1))))
	if v270 != int32(1) {
		goto L80
	} else {
		goto L89
	}
L87:
	;
	v265 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 1))))
	if v265 != int32(1) {
		goto L85
	} else {
		goto L88
	}
L88:
	;
	goto L86
L89:
	;
	goto L81
L90:
	;
	goto L80
L91:
	;
	v77 = v225
	goto L22
L92:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	m.T0[v301].(func(*base.Module, int32))(m, v300)
	mBase = m.M
	v303 = m.ExcPending
	if v303 != 0 {
		v309 = v77
		goto L21
	} else {
		goto L93
	}
L93:
	;
	goto L20
L94:
	;
	F__ZNSt3__25mutex6unlockEv(m, l0)
	mBase = m.M
	v318 = m.ExcPending
	if v318 != 0 {
		goto L9
	} else {
		goto L97
	}
L95:
	;
	goto L96
L96:
	;
	{
		m.ExcTag = uint32(v313)
		m.ExcVals[0] = uint64(v314)
		m.ExcPending = 1
	}
	goto L9
L97:
	;
	goto L96
}
func F__ZN18Incident_log_event13get_data_sizeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	return v2 + int32(3)
}
func F__ZN18Incident_log_eventD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	v4 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16755792)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v7 != 0 {
		F_my_free(m, v7)
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			m.ExcPending = 0
			m.G0 = v4
			F__ZSt9terminatev(m)
			mBase = m.M
			v15 = m.ExcPending
			if v15 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16752116)
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			if v18 == int32(0) {
				F_my_free(m, l0)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					mBase = m.M
					v41 = m.ExcPending
					if v41 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return
				}
			} else {
				v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 42, 1))))
				if v21&int32(1) == int32(0) {
					F_my_free(m, l0)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						m.ExcPending = 0
						m.G0 = v4
						F__ZSt9terminatev(m)
						mBase = m.M
						v41 = m.ExcPending
						if v41 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return
					}
				} else {
					F_my_free(m, v18)
					mBase = m.M
					v27 = m.ExcPending
					if v27 != 0 {
						m.ExcPending = 0
						m.G0 = v4
						F__ZSt9terminatev(m)
						mBase = m.M
						v33 = m.ExcPending
						if v33 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						F_my_free(m, l0)
						mBase = m.M
						v35 = m.ExcPending
						if v35 != 0 {
							m.ExcPending = 0
							m.G0 = v4
							F__ZSt9terminatev(m)
							mBase = m.M
							v41 = m.ExcPending
							if v41 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							return
						}
					}
				}
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16752116)
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		if v18 == int32(0) {
			F_my_free(m, l0)
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				m.ExcPending = 0
				m.G0 = v4
				F__ZSt9terminatev(m)
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return
			}
		} else {
			v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 42, 1))))
			if v21&int32(1) == int32(0) {
				F_my_free(m, l0)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					mBase = m.M
					v41 = m.ExcPending
					if v41 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return
				}
			} else {
				F_my_free(m, v18)
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					F_my_free(m, l0)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						m.ExcPending = 0
						m.G0 = v4
						F__ZSt9terminatev(m)
						mBase = m.M
						v41 = m.ExcPending
						if v41 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return
					}
				}
			}
		}
	}
}
func F__ZN18Select_materialize24send_result_set_metadataER4ListI4ItemEj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int64
	_ = v54
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v83, v83__h uint64
	_, _ = v83, v83__h
	var v86 int64
	_ = v86
	var v118 int32
	_ = v118
	var v129 int64
	_ = v129
	var v162 int32
	_ = v162
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int64
	_ = v298
	var v302 int32
	_ = v302
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int64
	_ = v311
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v369 int32
	_ = v369
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v397, v397__h uint64
	_, _ = v397, v397__h
	var v401, v401__h uint64
	_, _ = v401, v401__h
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v441 int32
	_ = v441
	v4 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(48)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1428, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 152, 4)))
	if v23 == v4 {
		goto L7
	} else {
		goto L8
	}
L1:
	;
	m.G0 = v15 + int32(48)
	return v441
L2:
	;
	v52 = int32(0)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v54 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 1904, 8)))
	v59 = int32(1)
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 80, 4)))
	v64 = m.T0[v63].(func(*base.Module, int32, int32, int32, int32, int64, int32, int32, int32, int32, int32) int32)(m, l0, v18, v51, v52, v54|int64(4096), int32(16786528), v52, v59, v59, v52)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L17
	} else {
		goto L18
	}
L3:
	;
	goto L14
L4:
	;
	v51 = v17 + int32(1460)
	goto L2
L5:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 24, 4)))
	if base.Ui32(int32(2)) < base.Ui32(v37-int32(1)) {
		goto L3
	} else {
		goto L13
	}
L6:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	if v33 == int32(0) {
		goto L3
	} else {
		goto L12
	}
L7:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 144, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 388, 4)))
	if v27 == int32(0) {
		goto L6
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	if v32 != 0 {
		v36 = v32
		goto L5
	} else {
		goto L11
	}
L10:
	;
	v51 = v26 + int32(744)
	goto L2
L11:
	;
	goto L4
L12:
	;
	v36 = v33
	goto L5
L13:
	;
	goto L4
L14:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 144, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 328, 4)))
	v51 = v47
	goto L2
L17:
	;
	return int32(0)
L18:
	;
	if v64 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v74 = F_alloc_root(m, v70+int32(560), int32(1576))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L17
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v441 = int32(1)
	goto L1
L22:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v77 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 16, 2))) = uint16(v77)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 12, 4))) = v77
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4))) = v77
	v83, v83__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v74, int32(20), v83, v83__h)
	v86 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 56, 8))) = v86
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = int32(16785196)
	base.Simd_p_v128_store(m, v74, int32(64), v83, v83__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 80, 4))) = v77
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 608, 8))) = v86
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 100, 4))) = v77
	base.Simd_p_v128_store(m, v74, int32(616), v83, v83__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 792, 4))) = v77
	base.Simd_p_v128_store(m, v74, int32(124), v83, v83__h)
	base.Simd_p_v128_store(m, v74, int32(140), v83, v83__h)
	base.Simd_p_v128_store(m, v74, int32(484), v83, v83__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 804, 4))) = v77
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 788, 4))) = v74 + int32(784)
	v118 = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 784, 4))) = v118
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4))) = v76 + int32(560)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1424, 8))) = v86
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1408, 4))) = v77
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1372, 8))) = v86
	v129 = int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1364, 8))) = v129
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1356, 8))) = v129
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1324, 8))) = v86
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1316, 8))) = v129
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1308, 8))) = v129
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 876, 4))) = v77
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 860, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 800, 4))) = v74 + int32(796)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 796, 4))) = v118
	base.Simd_p_v128_store(m, v74, int32(1440), v83, v83__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1456, 1))) = uint8(v77)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1488, 4))) = v77
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1500, 4))) = v77
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1512, 4))) = v77
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1504, 4))) = v118
	v162 = v74 + int32(1504)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1508, 4))) = v162
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1524, 4))) = v77
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1520, 4))) = v74 + int32(1516)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1516, 4))) = v118
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1556, 4))) = v77
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1544, 4))) = v76
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1532, 4))) = v77
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1548, 4))) = v118
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1552, 4))) = v74 + int32(1548)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1568, 1))) = uint8(v77)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1560, 8))) = v86
	v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1528, 1))))
	v187 = v185 & int32(79)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1528, 1))) = uint8(v187)
	v190 = v74 + int32(56)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 32, 8))) = v86
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 40, 1))) = uint8(v77)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 1440, 4))) = v77
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 1400, 1))) = uint8(v77)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 1392, 8))) = v86
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 1384, 8))) = int64(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 24, 4))) = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 1456, 4))) = v77
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 1432, 8))) = v86
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 1368, 4))) = v77
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 1352, 4))) = v77
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 1448, 4))) = v118
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 1472, 1))) = uint8(v77)
	base.Simd_p_v128_store(m, v190, int32(1408), v83, v83__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 1360, 8))) = v86
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 1452, 4))) = v162
	v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 41, 1))))
	v227 = v225 & int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 41, 1))) = uint8(v227)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 1424, 4))) = v77
	v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 1480, 1))))
	v233 = v231 & int32(240)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 1480, 1))) = uint8(v233)
	goto L23
L23:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1544, 4)))
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1484, 4))) = v236
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4))) = v74
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 1428, 4)))
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v242 = m.G0
	v244 = v242 - int32(96)
	m.G0 = v244
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 76, 4))) = int32(16782440)
	v249 = v244 + int32(76)
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 8, 4))) = v250
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 4, 4))) = v252
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 12, 4))) = v254
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 20, 4))) = v256
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 16, 4))) = v258
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 24, 4))) = v260
	goto L24
L24:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1544, 4)))
	v264 = v74 + int32(1548)
	v265 = F__ZNK5TABLE14fill_item_listEP4ListI4ItemE(m, v262, v264)
	mBase = m.M
	v266 = m.ExcPending
	if v266 != 0 {
		goto L17
	} else {
		goto L26
	}
L25:
	;
	m.G0 = v244 + int32(96)
	if v369 == int32(0) {
		v441 = v4
		goto L1
	} else {
		goto L49
	}
L26:
	;
	if v265 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 4, 4)))
	if v270 != 0 {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	goto L29
L29:
	;
	v354 = v244 + int32(76)
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4))) = v355
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4))) = v357
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 12, 4))) = v359
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 20, 4))) = v361
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 16, 4))) = v363
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 24, 4))) = v365
	goto L48
L30:
	;
	v275 = v270
	v278 = v264
	v279 = v269
	goto L33
L31:
	;
	goto L32
L32:
	;
	v329 = int32(1)
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 4)))
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 28, 4)))
	v333 = m.T0[v332].(func(*base.Module, int32, int32, int32) int32)(m, v241, v264, v329)
	mBase = m.M
	v334 = m.ExcPending
	if v334 != 0 {
		goto L17
	} else {
		goto L45
	}
L33:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 4)))
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 4, 4)))
	v287 = F__ZN10Send_fieldC2EP3THDP4Item(m, v244+int32(4), v240, v275)
	mBase = m.M
	v288 = m.ExcPending
	if v288 != 0 {
		goto L17
	} else {
		goto L35
	}
L34:
	;
	goto L32
L35:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 28, 4)))
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 20, 4)))
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 24, 4)))
	v296 = F_strmake_root(m, v294, v295, v289)
	mBase = m.M
	v297 = m.ExcPending
	if v297 != 0 {
		goto L17
	} else {
		goto L36
	}
L36:
	;
	if v296 != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v298 = base.I64_extend_i32_u(v289) << (uint(int64(32)) % 64)
	goto L39
L38:
	;
	v298 = int64(0)
	goto L39
L39:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 112, 8))) = v298 | base.I64_extend_i32_u(v296)
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 36, 4)))
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 20, 4)))
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 32, 4)))
	v309 = F_strmake_root(m, v307, v308, v302)
	mBase = m.M
	v310 = m.ExcPending
	if v310 != 0 {
		goto L17
	} else {
		goto L40
	}
L40:
	;
	if v309 != 0 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v311 = base.I64_extend_i32_u(v302) << (uint(int64(32)) % 64)
	goto L43
L42:
	;
	v311 = int64(0)
	goto L43
L43:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 120, 8))) = v311 | base.I64_extend_i32_u(v309)
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 4)))
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 4, 4)))
	if v316 != 0 {
		v275 = v316
		v278 = v283
		v279 = v315
		goto L33
	} else {
		goto L44
	}
L44:
	;
	goto L34
L45:
	;
	v336 = v244 + int32(76)
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4))) = v337
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4))) = v339
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 12, 4))) = v341
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 20, 4))) = v343
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 16, 4))) = v345
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 24, 4))) = v347
	goto L46
L46:
	;
	if v333 != 0 {
		v369 = v329
		goto L25
	} else {
		goto L47
	}
L47:
	;
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 16248, 4)))
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 556, 4)))
	v369 = base.B2i32(v350 == int32(5))
	goto L25
L48:
	;
	v369 = int32(1)
	goto L25
L49:
	;
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
	if v385 != 0 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 0, 4)))
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 16, 4)))
	v388 = m.T0[v387].(func(*base.Module, int32) int32)(m, v385)
	mBase = m.M
	v389 = m.ExcPending
	if v389 != 0 {
		goto L17
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	v413 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4))) = v413
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v413
	goto L21
L53:
	;
	if v388 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 0, 4)))
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 28, 4)))
	m.T0[v391].(func(*base.Module, int32))(m, v385)
	mBase = m.M
	v393 = m.ExcPending
	if v393 != 0 {
		goto L17
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4))) = v394
	base.Simd_p_fx441(m, v385, v15)
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 0, 4)))
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 8, 4)))
	m.T0[v405].(func(*base.Module, int32))(m, v385)
	mBase = m.M
	v407 = m.ExcPending
	if v407 != 0 {
		goto L17
	} else {
		goto L58
	}
L57:
	;
	goto L56
L58:
	;
	F_free_root(m, v15+int32(8), int32(0))
	mBase = m.M
	v412 = m.ExcPending
	if v412 != 0 {
		goto L17
	} else {
		goto L59
	}
L59:
	;
	goto L52
}
func F__ZN18spatial_index_info6insertEyP10btr_pcur_tRbP16mem_block_info_tP5mtr_t(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int64
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v135 int32
	_ = v135
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v227 int32
	_ = v227
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v279 int32
	_ = v279
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v302 int32
	_ = v302
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v322 int32
	_ = v322
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v421 int32
	_ = v421
	var v424 int32
	_ = v424
	var v427 int32
	_ = v427
	var v430 int32
	_ = v430
	var v432 int32
	_ = v432
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v453 int32
	_ = v453
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v466 int32
	_ = v466
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v474 int64
	_ = v474
	var v475 int64
	_ = v475
	var v477 int64
	_ = v477
	var v479 int64
	_ = v479
	var v482 int64
	_ = v482
	var v484 int64
	_ = v484
	var v486 int64
	_ = v486
	var v488 int64
	_ = v488
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v518 int32
	_ = v518
	var v523 int32
	_ = v523
	var v528 int32
	_ = v528
	var v529 int64
	_ = v529
	var v535 int32
	_ = v535
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v541 int32
	_ = v541
	var v546 int32
	_ = v546
	var v554 int32
	_ = v554
	var v559 int32
	_ = v559
	var v562 int32
	_ = v562
	v7 = int32(0)
	v10 = int64(0)
	v13 = m.G0
	v15 = v13 - int32(896)
	m.G0 = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 892, 4))) = l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 880, 4))) = v7
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 872, 8))) = v10
	v22, v22__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v15, int32(856), v22, v22__h)
	base.Simd_p_v128_store(m, v15, int32(840), v22, v22__h)
	v29 = v15 + int32(120)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 688, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 160, 4))) = v7
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 12, 4))) = v30
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 704, 8))) = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 20, 4))) = v15 + int32(152)
	v45 = v15 + int32(284)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 176, 4))) = v45
	v48 = v15 + int32(292)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 168, 4))) = v48
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 164, 4))) = v48
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 172, 4))) = v45
	goto L1
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = int32(0)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v54 != v55 {
		goto L2
	} else {
		goto L3
	}
L2:
	;
	v68 = v54
	goto L5
L3:
	;
	v554 = v7
	v559 = v54
	goto L4
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v559
	F__ZN5mtr_tD2Ev(m, v29)
	mBase = m.M
	v562 = m.ExcPending
	if v562 != 0 {
		goto L97
	} else {
		goto L100
	}
L5:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
	goto L8
L6:
	;
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v554 = v541
	v559 = v546
	goto L4
L7:
	;
	goto L6
L8:
	;
	v72 = base.AtomicLoad32_8u(m, int32(27746204), int32(0))
	if v72 == int32(1) {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	v538 = v68 + int32(4)
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v538 != v539 {
		v68 = v538
		goto L5
	} else {
		goto L99
	}
L10:
	;
	v528 = int32(m.ExcTag)
	v529 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	F__ZN5mtr_tD2Ev(m, v29)
	mBase = m.M
	v535 = m.ExcPending
	if v535 != 0 {
		goto L97
	} else {
		goto L98
	}
L11:
	;
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	if v75 == int32(1) {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	v243 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 688, 4))) = v243
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 160, 4))) = v243
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 2))) = uint16(v243)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v243
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4))) = v243
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 712, 4))) = v243
	v260 = v15 + int32(284)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 176, 4))) = v260
	v263 = v15 + int32(292)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 168, 4))) = v263
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 164, 4))) = v263
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 172, 4))) = v260
	v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 6, 1))))
	v269 = v267 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 6, 1))) = uint8(v269)
	goto L49
L14:
	;
	v78 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 48, 4))) = v78
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v90 = F__Z24page_dir_find_owner_slotPKh(m, v80)
	mBase = m.M
	if v90 <= v78 {
		v227 = v78
		goto L18
	} else {
		goto L19
	}
L15:
	;
	goto L16
L16:
	;
	F__Z14log_free_checkv(m)
	mBase = m.M
	v241 = m.ExcPending
	if v241 != 0 {
		goto L10
	} else {
		goto L48
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v227
	if v227 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L18:
	;
	goto L17
L19:
	;
	v94 = int32(0) - v89
	v95 = v94 & v80
	v100 = int32(8)
	v101 = v95 + v89 - v90<<(uint(int32(1))%32) - v100
	v102 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 2))))
	v107 = v102<<(uint(v100)%32) | int32(base.Ui32(v102)>>(uint(v100)%32))
	v109 = v107 & int32(65535)
	if base.Ui32(v109) < base.Ui32(int32(99)) {
		v227 = v78
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v112 = v94 & v101
	v115 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+int32(40))), 0, 2))))
	v116 = int32(8)
	if base.Ui32((v115<<(uint(v116)%32)|int32(base.Ui32(v115)>>(uint(v116)%32)))&int32(65535)) < base.Ui32(v109) {
		v227 = v78
		goto L18
	} else {
		goto L21
	}
L21:
	;
	v126 = v112 + v107&int32(65535)
	v127 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 42, 1))))
	if v127 < int32(0) {
		goto L26
	} else {
		goto L27
	}
L22:
	;
	v227 = v215
	goto L18
L23:
	;
	v183 = v126
	goto L38
L24:
	;
	v179 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 64, 2))))
	if v179 != 0 {
		v215 = v135
		goto L22
	} else {
		goto L37
	}
L25:
	;
	v176 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 64, 2))))
	if v176 == int32(0) {
		v215 = v135
		goto L22
	} else {
		goto L36
	}
L26:
	;
	v135 = v126
	goto L29
L27:
	;
	goto L28
L28:
	;
	if v80 != v126 {
		goto L23
	} else {
		goto L35
	}
L29:
	;
	v144 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135-int32(2))), 0, 2))))
	if v144 == int32(0) {
		v227 = v78
		goto L18
	} else {
		goto L31
	}
L30:
	;
	v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135-int32(3))), 0, 1))))
	switch v171 & int32(7) {
	case 0, 4:
		goto L25
	case 1:
		goto L24
	case 2:
		v215 = v135
		goto L22
	default:
		v227 = v78
		goto L18
	}
L31:
	;
	v147 = int32(8)
	v155 = (v89 - int32(1)) & (v135 + (v144<<(uint(v147)%32)|int32(base.Ui32(v144)>>(uint(v147)%32)))&int32(65535))
	if base.Ui32(v155) < base.Ui32(int32(99)) {
		v227 = v78
		goto L18
	} else {
		goto L32
	}
L32:
	;
	v158 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+int32(40))), 0, 2))))
	v159 = int32(8)
	if base.Ui32((v158<<(uint(v159)%32)|int32(base.Ui32(v158)>>(uint(v159)%32)))&int32(65535)) < base.Ui32(v155) {
		v227 = v78
		goto L18
	} else {
		goto L33
	}
L33:
	;
	v167 = v155 + v95
	if v80 != v167 {
		v135 = v167
		goto L29
	} else {
		goto L34
	}
L34:
	;
	goto L30
L35:
	;
	v215 = int32(0)
	goto L22
L36:
	;
	v227 = v78
	goto L18
L37:
	;
	v227 = v78
	goto L18
L38:
	;
	v192 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183-int32(2))), 0, 2))))
	v193 = int32(8)
	v199 = (v192<<(uint(v193)%32) | int32(base.Ui32(v192)>>(uint(v193)%32))) & int32(65535)
	if base.Ui32(v199) < base.Ui32(int32(101)) {
		v227 = v78
		goto L18
	} else {
		goto L40
	}
L39:
	;
	v215 = v183
	goto L22
L40:
	;
	v202 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+int32(40))), 0, 2))))
	v203 = int32(8)
	if base.Ui32((v202<<(uint(v203)%32)|int32(base.Ui32(v202)>>(uint(v203)%32)))&int32(65535)) < base.Ui32(v199) {
		v227 = v78
		goto L18
	} else {
		goto L41
	}
L41:
	;
	v211 = v199 + v95
	if v80 != v211 {
		v183 = v211
		goto L38
	} else {
		goto L42
	}
L42:
	;
	goto L39
L43:
	;
	v541 = int32(37)
	goto L7
L44:
	;
	goto L45
L45:
	;
	F__Z23btr_pcur_store_positionP10btr_pcur_tP5mtr_t(m, l2)
	mBase = m.M
	v234 = m.ExcPending
	if v234 != 0 {
		goto L10
	} else {
		goto L46
	}
L46:
	;
	F__ZN5mtr_t6commitEv(m, l5)
	mBase = m.M
	v236 = m.ExcPending
	if v236 != 0 {
		goto L10
	} else {
		goto L47
	}
L47:
	;
	v237 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v237)
	goto L16
L48:
	;
	goto L13
L49:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 16, 4)))
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 28, 4)))
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 32, 4)))
	if v274 != 0 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4))) = v273
	goto L52
L51:
	;
	goto L52
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 840, 4))) = v271
	v279 = int32(0)
	F__Z17rtr_init_rtr_infoP8rtr_infobP9btr_cur_tP12dict_index_tb(m, v15+int32(16), v279, v15+int32(840), v271, v279)
	mBase = m.M
	v284 = m.ExcPending
	if v284 != 0 {
		goto L10
	} else {
		goto L53
	}
L53:
	;
	v286 = v15 + int32(840)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 40, 4))) = v15 + int32(16)
	v294 = F__Z15rtr_search_leafP9btr_cur_tP9que_thr_tPK8dtuple_t14btr_latch_modeP5mtr_t15page_cur_mode_t(m, v286, int32(0), v69, int32(2), v29)
	mBase = m.M
	v295 = m.ExcPending
	if v295 != 0 {
		goto L10
	} else {
		goto L55
	}
L54:
	;
	if v361 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L55:
	;
	if v294 != 0 {
		v361 = v294
		goto L54
	} else {
		goto L56
	}
L56:
	;
	v296 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 103, 1))))
	if v296&int32(1) == int32(0) {
		v361 = v294
		goto L54
	} else {
		goto L57
	}
L57:
	;
	F__ZN5mtr_t6commitEv(m, v29)
	mBase = m.M
	v302 = m.ExcPending
	if v302 != 0 {
		goto L10
	} else {
		goto L58
	}
L58:
	;
	F__Z18rtr_clean_rtr_infoP8rtr_infob(m, v15+int32(16), int32(1))
	mBase = m.M
	v307 = m.ExcPending
	if v307 != 0 {
		goto L10
	} else {
		goto L59
	}
L59:
	;
	v310 = int32(0)
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	F__Z17rtr_init_rtr_infoP8rtr_infobP9btr_cur_tP12dict_index_tb(m, v15+int32(16), v310, v15+int32(840), v313, v310)
	mBase = m.M
	v316 = m.ExcPending
	if v316 != 0 {
		goto L10
	} else {
		goto L60
	}
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(840))), 40, 4))) = v15 + int32(16)
	v322 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 688, 4))) = v322
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 160, 4))) = v322
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 2))) = uint16(v322)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v322
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4))) = v322
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 712, 4))) = v322
	v339 = v15 + int32(284)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 176, 4))) = v339
	v342 = v15 + int32(292)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 168, 4))) = v342
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 164, 4))) = v342
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 172, 4))) = v339
	v346 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 6, 1))))
	v348 = v346 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 6, 1))) = uint8(v348)
	goto L61
L61:
	;
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 16, 4)))
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 28, 4)))
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 32, 4)))
	if v353 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4))) = v352
	goto L64
L63:
	;
	goto L64
L64:
	;
	v359 = F__Z15rtr_search_leafP9btr_cur_tP9que_thr_tPK8dtuple_t14btr_latch_modeP5mtr_t15page_cur_mode_t(m, v15+int32(840), int32(0), v69, int32(10), v29)
	mBase = m.M
	v360 = m.ExcPending
	if v360 != 0 {
		goto L10
	} else {
		goto L65
	}
L65:
	;
	v361 = v359
	goto L54
L66:
	;
	v375 = int32(0)
	v377 = F__Z25btr_cur_optimistic_insertmP9btr_cur_tPPtPP16mem_block_info_tP8dtuple_tPPhPP9big_rec_tmP9que_thr_tP5mtr_t(m, int32(23), v15+int32(840), v15+int32(12), v15+int32(892), v69, v15+int32(884), v15+int32(888), v375, v375, v29)
	mBase = m.M
	v378 = m.ExcPending
	if v378 != 0 {
		goto L10
	} else {
		goto L69
	}
L67:
	;
	v379 = v361
	goto L68
L68:
	;
	if v379 == int32(1000) {
		goto L71
	} else {
		goto L72
	}
L69:
	;
	v379 = v377
	goto L68
L70:
	;
	F__ZN5mtr_t6commitEv(m, v29)
	mBase = m.M
	v518 = m.ExcPending
	if v518 != 0 {
		goto L10
	} else {
		goto L95
	}
L71:
	;
	F__ZN5mtr_t6commitEv(m, v29)
	mBase = m.M
	v383 = m.ExcPending
	if v383 != 0 {
		goto L10
	} else {
		goto L74
	}
L72:
	;
	v457 = v379
	goto L73
L73:
	;
	if v457 != 0 {
		v513 = v457
		goto L70
	} else {
		goto L84
	}
L74:
	;
	v384 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 688, 4))) = v384
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 160, 4))) = v384
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 2))) = uint16(v384)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v384
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4))) = v384
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 712, 4))) = v384
	v401 = v15 + int32(284)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 176, 4))) = v401
	v404 = v15 + int32(292)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 168, 4))) = v404
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 164, 4))) = v404
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 172, 4))) = v401
	v408 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 6, 1))))
	v410 = v408 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 6, 1))) = uint8(v410)
	goto L75
L75:
	;
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 16, 4)))
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 28, 4)))
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 32, 4)))
	if v415 != 0 {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4))) = v414
	goto L78
L77:
	;
	goto L78
L78:
	;
	F__Z18rtr_clean_rtr_infoP8rtr_infob(m, v15+int32(16), int32(1))
	mBase = m.M
	v421 = m.ExcPending
	if v421 != 0 {
		goto L10
	} else {
		goto L79
	}
L79:
	;
	v424 = int32(0)
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	F__Z17rtr_init_rtr_infoP8rtr_infobP9btr_cur_tP12dict_index_tb(m, v15+int32(16), v424, v15+int32(840), v427, v424)
	mBase = m.M
	v430 = m.ExcPending
	if v430 != 0 {
		goto L10
	} else {
		goto L80
	}
L80:
	;
	v432 = v15 + int32(840)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 40, 4))) = v15 + int32(16)
	v440 = F__Z15rtr_search_leafP9btr_cur_tP9que_thr_tPK8dtuple_t14btr_latch_modeP5mtr_t15page_cur_mode_t(m, v432, int32(0), v69, int32(10), v29)
	mBase = m.M
	v441 = m.ExcPending
	if v441 != 0 {
		goto L10
	} else {
		goto L81
	}
L81:
	;
	if v440 != 0 {
		v513 = v440
		goto L70
	} else {
		goto L82
	}
L82:
	;
	v453 = int32(0)
	v455 = F__Z26btr_cur_pessimistic_insertmP9btr_cur_tPPtPP16mem_block_info_tP8dtuple_tPPhPP9big_rec_tmP9que_thr_tP5mtr_t(m, int32(23), v15+int32(840), v15+int32(12), v15+int32(892), v69, v15+int32(884), v15+int32(888), v453, v453, v29)
	mBase = m.M
	v456 = m.ExcPending
	if v456 != 0 {
		goto L10
	} else {
		goto L83
	}
L83:
	;
	v457 = v455
	goto L73
L84:
	;
	v458 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 103, 1))))
	if v458 == int32(1) {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v463 = F__Z19rtr_ins_enlarge_mbrP9btr_cur_tP5mtr_t(m, v15+int32(840), v29)
	mBase = m.M
	v464 = m.ExcPending
	if v464 != 0 {
		goto L10
	} else {
		goto L88
	}
L86:
	;
	goto L87
L87:
	;
	v466 = int32(0)
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 852, 4)))
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 172, 4)))
	if v469 != 0 {
		goto L90
	} else {
		goto L91
	}
L88:
	;
	if v463 != 0 {
		v513 = v463
		goto L70
	} else {
		goto L89
	}
L89:
	;
	goto L87
L90:
	;
	v472 = v468 + int32(172)
	goto L92
L91:
	;
	v472 = v466
	goto L92
L92:
	;
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 168, 4)))
	v474 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 56, 8)))
	v475 = int64(56)
	v477 = int64(65280)
	v479 = int64(40)
	v482 = int64(16711680)
	v484 = int64(24)
	v486 = int64(4278190080)
	v488 = int64(8)
	if base.Ui64(l1) <= base.Ui64(v474<<(uint(v475)%64)|v474&v477<<(uint(v479)%64)|(v474&v482<<(uint(v484)%64)|v474&v486<<(uint(v488)%64))|(int64(base.Ui64(v474)>>(uint(v488)%64))&v486|int64(base.Ui64(v474)>>(uint(v484)%64))&v482|(int64(base.Ui64(v474)>>(uint(v479)%64))&v477|int64(base.Ui64(v474)>>(uint(v475)%64))))) {
		v513 = v466
		goto L70
	} else {
		goto L93
	}
L93:
	;
	F__Z19page_set_max_trx_idP11buf_block_tP14page_zip_des_tyP5mtr_t(m, v468, v472, l1, v29)
	mBase = m.M
	v512 = m.ExcPending
	if v512 != 0 {
		goto L10
	} else {
		goto L94
	}
L94:
	;
	v513 = v466
	goto L70
L95:
	;
	F__Z18rtr_clean_rtr_infoP8rtr_infob(m, v15+int32(16), int32(1))
	mBase = m.M
	v523 = m.ExcPending
	if v523 != 0 {
		goto L10
	} else {
		goto L96
	}
L96:
	;
	goto L9
L97:
	;
	return int32(0)
L98:
	;
	{
		m.ExcTag = uint32(v528)
		m.ExcVals[0] = uint64(v529)
		m.ExcPending = 1
	}
	goto L97
L99:
	;
	v541 = v513
	goto L7
L100:
	;
	m.G0 = v15 + int32(896)
	return v554
}
func F__ZN18table_value_constr8optimizeEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v90 int64
	_ = v90
	var v96, v96__h uint64
	_, _ = v96, v96__h
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v191 int32
	_ = v191
	var v195 int64
	_ = v195
	var v199 int32
	_ = v199
	var v200 int64
	_ = v200
	var v201 int64
	_ = v201
	var v203 int64
	_ = v203
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v218 int32
	_ = v218
	var v222 int32
	_ = v222
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v249 int32
	_ = v249
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	F__Z34create_explain_query_if_not_existsP3LEXP11st_mem_root(m, v10, v11)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(1)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 588, 4)))
	if v19 == int32(-1) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	return v249
L4:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v243 = F__ZN13st_select_lex31optimize_unflattened_subqueriesEb(m, v241, int32(1))
	mBase = m.M
	v244 = m.ExcPending
	if v244 != 0 {
		goto L1
	} else {
		goto L50
	}
L5:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 2352, 4)))
	if v23 == int32(0) {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 44, 4)))
	if base.Ui32(v19) < base.Ui32(v27) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	if v34 != 0 {
		goto L4
	} else {
		goto L11
	}
L8:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 40, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+v19<<(uint(int32(2))%32))), 0, 4)))
	v34 = v33
	goto L10
L9:
	;
	v34 = int32(0)
	goto L10
L10:
	;
	goto L7
L11:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 2352, 4)))
	v38 = m.G0
	v40 = v38 - int32(16)
	m.G0 = v40
	goto L12
L12:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v44 = F_alloc_root(m, v42, int32(168))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	if v44 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L14:
	;
	m.ExcPending = 0
	m.G0 = v40
	F__ZSt9terminatev(m)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L1
	} else {
		goto L16
	}
L15:
	;
	goto L13
L16:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L17:
	;
	m.G0 = v40 + int32(16)
	if v222 != 0 {
		v249 = int32(1)
		goto L3
	} else {
		goto L49
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(0)
	v222 = int32(1)
	goto L17
L19:
	;
	goto L20
L20:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4058, 1))))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4))) = int32(16785752)
	v67 = F_alloc_root(m, v59, int32(64))
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L1
	} else {
		goto L21
	}
L21:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 32, 4)))
	v70 = int32(16)
	v76 = F_init_dynamic_array2(m, v69, v44+v70, int32(4), v67, v70, v70, int32(0))
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L1
	} else {
		goto L22
	}
L22:
	;
	v78 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 128, 4))) = v78
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 68, 4))) = v78
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 64, 1))) = uint8(v78)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 60, 4))) = v78
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4))) = int32(16951268)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 48, 4))) = v78
	v90 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 80, 8))) = v90
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 88, 2))) = uint16(v78)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 96, 8))) = v90
	v96, v96__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v44, int32(104), v96, v96__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 144, 8))) = v90
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 136, 4))) = v78
	v105 = int32(1)
	v106 = int32(base.Ui32(v58)>>(uint(int32(3))%32)) & v105
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 132, 1))) = uint8(v106)
	base.Simd_p_v128_store(m, v44, int32(152), v96, v96__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v44
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	F__ZN13st_select_lex16set_explain_typeEb(m, v112, v105)
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L1
	} else {
		goto L23
	}
L23:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 588, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 44, 4))) = v118
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 56, 4))) = v122
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 60, 4))) = v126
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v129 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 88, 1))) = uint8(v129)
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 89, 1))) = uint8(v129)
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 68, 4))) = int32(8677585)
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 8, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 1412, 4)))
	if v139 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 12, 4))) = int32(1)
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v144 = v143
	goto L26
L25:
	;
	v144 = v137
	goto L26
L26:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 12, 4)))
	if v145 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v148 = v145
	goto L30
L28:
	;
	goto L29
L29:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	F__ZN13Explain_query8add_nodeEP12Explain_node(m, v37, v175)
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L1
	} else {
		goto L34
	}
L30:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 12, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 588, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 12, 4))) = v157
	v163 = F_insert_dynamic(m, v155+int32(16), v40+int32(12))
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L1
	} else {
		goto L32
	}
L31:
	;
	goto L29
L32:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4)))
	if v165 != 0 {
		v148 = v165
		goto L30
	} else {
		goto L33
	}
L33:
	;
	goto L31
L34:
	;
	v178 = int32(0)
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 588, 4)))
	if v180 != int32(1) {
		v222 = v178
		goto L17
	} else {
		goto L35
	}
L35:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 8, 4)))
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 12, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4)))
	if v185 != 0 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v195 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 88, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 88, 8))) = v195 + int64(1)
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 68, 4)))
	v200 = F_my_timer_microseconds(m)
	mBase = m.M
	v201 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 104, 8)))
	v203 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 96, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 96, 8))) = v200 - v201 + v203
	F__Z24process_gap_time_trackerP3THDy(m, v199, v200)
	mBase = m.M
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 112, 4)))
	if v207 != 0 {
		goto L43
	} else {
		goto L44
	}
L37:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 24, 4)))
	if base.Ui32(int32(3)) <= base.Ui32(v186-int32(1)) {
		goto L36
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 152, 4)))
	if v191 != 0 {
		v222 = v178
		goto L17
	} else {
		goto L41
	}
L40:
	;
	v222 = v178
	goto L17
L41:
	;
	goto L36
L42:
	;
	v222 = v178
	goto L17
L43:
	;
	F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery(m, v199, v207, v200)
	mBase = m.M
	goto L45
L44:
	;
	goto L45
L45:
	;
	v209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 72, 1))))
	if v209 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 68, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 10628, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 10628, 4))) = v213 + int32(1)
	goto L48
L47:
	;
	goto L48
L48:
	;
	v218 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 72, 1))) = uint8(v218)
	goto L42
L49:
	;
	goto L4
L50:
	;
	v249 = v243
	goto L3
}
func F__ZN19FetchIndexRootPagesD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int64
	_ = v16
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v28 int64
	_ = v28
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16859464)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v5 != 0 {
		if v5 == int32(0) {
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v9 == int32(0) {
			} else {
				v13 = F_malloc_usable_size(m, v5)
				mBase = m.M
				v16 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v13))
			}
		}
		F_dlfree(m, v5)
		mBase = m.M
	} else {
	}
	if l0 == int32(0) {
	} else {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
		if v21 == int32(0) {
		} else {
			v25 = F_malloc_usable_size(m, l0)
			mBase = m.M
			v28 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v25))
		}
	}
	F_dlfree(m, l0)
	mBase = m.M
	return
}
func F__ZN19Gtid_list_log_eventD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	v4 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16752660)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	F_my_free(m, v7)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
		F_my_free(m, v10)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			m.ExcPending = 0
			m.G0 = v4
			F__ZSt9terminatev(m)
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16752116)
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			if v23 == int32(0) {
				return l0
			} else {
				v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 42, 1))))
				if v26&int32(1) == int32(0) {
					return l0
				} else {
					F_my_free(m, v23)
					mBase = m.M
					v32 = m.ExcPending
					if v32 != 0 {
						m.ExcPending = 0
						m.G0 = v4
						F__ZSt9terminatev(m)
						mBase = m.M
						v38 = m.ExcPending
						if v38 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return l0
					}
				}
			}
		}
	}
}
func F__ZN19Materialized_cursor4openEP13select_resultP4JOIN(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v142 int32
	_ = v142
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	v4 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1484, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = int32(16782440)
	v17 = v11 + int32(12)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v20
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = v22
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = v24
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v26
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = v28
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 4)))
	v36 = m.T0[v35].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+int32(1548), l0+int32(56))
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		return int32(0)
	} else {
		if v36 == int32(0) {
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1544, 4)))
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
			v45 = F__ZN7handler22ha_rnd_init_with_errorEb(m, v43, int32(1))
			mBase = m.M
			v46 = m.ExcPending
			if v46 != 0 {
				return int32(0)
			} else {
				v49 = base.B2i32(v45 != int32(0))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1568, 1))) = uint8(base.B2i32(v49 == int32(0)))
				v54 = v11 + int32(12)
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v55
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v57
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v59
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = v61
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v63
				v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = v65
				if v49 == int32(0) {
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10340, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10340, 4))) = v69 | int32(64)
					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 36, 4)))
					v75 = m.T0[v74].(func(*base.Module, int32) int32)(m, l1)
					mBase = m.M
					v76 = m.ExcPending
					if v76 != 0 {
						return int32(0)
					} else {
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1544, 4)))
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 588, 4)))
						if v83 == int32(0) {
						} else {
							v87 = v83 & int32(3)
							if base.Ui32(int32(4)) <= base.Ui32(v83) {
								v94 = int32(12)
								v97 = v4
								for {
									v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1544, 4)))
									v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 116, 4)))
									v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v94-int32(12))), 0, 4)))
									v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 12, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 16, 4))) = v107
									v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1544, 4)))
									v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 116, 4)))
									v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+v94-int32(8))), 0, 4)))
									v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 12, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 16, 4))) = v115
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1544, 4)))
									v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 116, 4)))
									v120 = int32(4)
									v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+v94-v120)), 0, 4)))
									v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 12, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 16, 4))) = v123
									v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1544, 4)))
									v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 116, 4)))
									v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126+v94)), 0, 4)))
									v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 12, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 16, 4))) = v129
									v134 = v97 + v120
									if v83&int32(-4) != v134 {
										v94 = v94 + int32(16)
										v97 = v134
										continue
									} else {
										break
									}
									break
								}
								if v87 == int32(0) {
								} else {
									v142 = v134
									v149 = v142 << (uint(int32(2)) % 32)
									v150 = v87
									for {
										v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1544, 4)))
										v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 116, 4)))
										v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+v149)), 0, 4)))
										v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 12, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 16, 4))) = v160
										v165 = v150 - int32(1)
										if v165 != 0 {
											v149 = v149 + int32(4)
											v150 = v165
											continue
										} else {
											break
										}
										break
									}
								}
							} else {
								v142 = v4
								v149 = v142 << (uint(int32(2)) % 32)
								v150 = v87
								for {
									v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1544, 4)))
									v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 116, 4)))
									v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+v149)), 0, 4)))
									v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 12, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 16, 4))) = v160
									v165 = v150 - int32(1)
									if v165 != 0 {
										v149 = v149 + int32(4)
										v150 = v165
										continue
									} else {
										break
									}
									break
								}
							}
						}
						m.G0 = v11 + int32(32)
						return v49
					}
				} else {
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 44, 4)))
					m.T0[v78].(func(*base.Module, int32))(m, l1)
					mBase = m.M
					v80 = m.ExcPending
					if v80 != 0 {
						return int32(0)
					} else {
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1544, 4)))
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 588, 4)))
						if v83 == int32(0) {
						} else {
							v87 = v83 & int32(3)
							if base.Ui32(int32(4)) <= base.Ui32(v83) {
								v94 = int32(12)
								v97 = v4
								for {
									v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1544, 4)))
									v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 116, 4)))
									v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v94-int32(12))), 0, 4)))
									v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 12, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 16, 4))) = v107
									v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1544, 4)))
									v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 116, 4)))
									v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+v94-int32(8))), 0, 4)))
									v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 12, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 16, 4))) = v115
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1544, 4)))
									v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 116, 4)))
									v120 = int32(4)
									v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+v94-v120)), 0, 4)))
									v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 12, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 16, 4))) = v123
									v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1544, 4)))
									v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 116, 4)))
									v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126+v94)), 0, 4)))
									v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 12, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 16, 4))) = v129
									v134 = v97 + v120
									if v83&int32(-4) != v134 {
										v94 = v94 + int32(16)
										v97 = v134
										continue
									} else {
										break
									}
									break
								}
								if v87 == int32(0) {
								} else {
									v142 = v134
									v149 = v142 << (uint(int32(2)) % 32)
									v150 = v87
									for {
										v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1544, 4)))
										v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 116, 4)))
										v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+v149)), 0, 4)))
										v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 12, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 16, 4))) = v160
										v165 = v150 - int32(1)
										if v165 != 0 {
											v149 = v149 + int32(4)
											v150 = v165
											continue
										} else {
											break
										}
										break
									}
								}
							} else {
								v142 = v4
								v149 = v142 << (uint(int32(2)) % 32)
								v150 = v87
								for {
									v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1544, 4)))
									v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 116, 4)))
									v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+v149)), 0, 4)))
									v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 12, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 16, 4))) = v160
									v165 = v150 - int32(1)
									if v165 != 0 {
										v149 = v149 + int32(4)
										v150 = v165
										continue
									} else {
										break
									}
									break
								}
							}
						}
						m.G0 = v11 + int32(32)
						return v49
					}
				}
			}
		} else {
			v49 = v4
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1568, 1))) = uint8(base.B2i32(v49 == int32(0)))
			v54 = v11 + int32(12)
			v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v55
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v57
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v59
			v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = v61
			v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v63
			v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 12, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = v65
			if v49 == int32(0) {
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10340, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10340, 4))) = v69 | int32(64)
				v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 36, 4)))
				v75 = m.T0[v74].(func(*base.Module, int32) int32)(m, l1)
				mBase = m.M
				v76 = m.ExcPending
				if v76 != 0 {
					return int32(0)
				} else {
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1544, 4)))
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
					v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 588, 4)))
					if v83 == int32(0) {
					} else {
						v87 = v83 & int32(3)
						if base.Ui32(int32(4)) <= base.Ui32(v83) {
							v94 = int32(12)
							v97 = v4
							for {
								v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1544, 4)))
								v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 116, 4)))
								v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v94-int32(12))), 0, 4)))
								v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 12, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 16, 4))) = v107
								v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1544, 4)))
								v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 116, 4)))
								v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+v94-int32(8))), 0, 4)))
								v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 12, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 16, 4))) = v115
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1544, 4)))
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 116, 4)))
								v120 = int32(4)
								v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+v94-v120)), 0, 4)))
								v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 12, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 16, 4))) = v123
								v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1544, 4)))
								v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 116, 4)))
								v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126+v94)), 0, 4)))
								v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 12, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 16, 4))) = v129
								v134 = v97 + v120
								if v83&int32(-4) != v134 {
									v94 = v94 + int32(16)
									v97 = v134
									continue
								} else {
									break
								}
								break
							}
							if v87 == int32(0) {
							} else {
								v142 = v134
								v149 = v142 << (uint(int32(2)) % 32)
								v150 = v87
								for {
									v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1544, 4)))
									v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 116, 4)))
									v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+v149)), 0, 4)))
									v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 12, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 16, 4))) = v160
									v165 = v150 - int32(1)
									if v165 != 0 {
										v149 = v149 + int32(4)
										v150 = v165
										continue
									} else {
										break
									}
									break
								}
							}
						} else {
							v142 = v4
							v149 = v142 << (uint(int32(2)) % 32)
							v150 = v87
							for {
								v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1544, 4)))
								v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 116, 4)))
								v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+v149)), 0, 4)))
								v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 12, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 16, 4))) = v160
								v165 = v150 - int32(1)
								if v165 != 0 {
									v149 = v149 + int32(4)
									v150 = v165
									continue
								} else {
									break
								}
								break
							}
						}
					}
					m.G0 = v11 + int32(32)
					return v49
				}
			} else {
				v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 44, 4)))
				m.T0[v78].(func(*base.Module, int32))(m, l1)
				mBase = m.M
				v80 = m.ExcPending
				if v80 != 0 {
					return int32(0)
				} else {
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1544, 4)))
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
					v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 588, 4)))
					if v83 == int32(0) {
					} else {
						v87 = v83 & int32(3)
						if base.Ui32(int32(4)) <= base.Ui32(v83) {
							v94 = int32(12)
							v97 = v4
							for {
								v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1544, 4)))
								v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 116, 4)))
								v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v94-int32(12))), 0, 4)))
								v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 12, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 16, 4))) = v107
								v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1544, 4)))
								v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 116, 4)))
								v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+v94-int32(8))), 0, 4)))
								v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 12, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 16, 4))) = v115
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1544, 4)))
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 116, 4)))
								v120 = int32(4)
								v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+v94-v120)), 0, 4)))
								v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 12, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 16, 4))) = v123
								v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1544, 4)))
								v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 116, 4)))
								v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126+v94)), 0, 4)))
								v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 12, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 16, 4))) = v129
								v134 = v97 + v120
								if v83&int32(-4) != v134 {
									v94 = v94 + int32(16)
									v97 = v134
									continue
								} else {
									break
								}
								break
							}
							if v87 == int32(0) {
							} else {
								v142 = v134
								v149 = v142 << (uint(int32(2)) % 32)
								v150 = v87
								for {
									v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1544, 4)))
									v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 116, 4)))
									v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+v149)), 0, 4)))
									v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 12, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 16, 4))) = v160
									v165 = v150 - int32(1)
									if v165 != 0 {
										v149 = v149 + int32(4)
										v150 = v165
										continue
									} else {
										break
									}
									break
								}
							}
						} else {
							v142 = v4
							v149 = v142 << (uint(int32(2)) % 32)
							v150 = v87
							for {
								v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1544, 4)))
								v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 116, 4)))
								v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+v149)), 0, 4)))
								v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 12, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 16, 4))) = v160
								v165 = v150 - int32(1)
								if v165 != 0 {
									v149 = v149 + int32(4)
									v150 = v165
									continue
								} else {
									break
								}
								break
							}
						}
					}
					m.G0 = v11 + int32(32)
					return v49
				}
			}
		}
	}
}
func F__ZN19Object_creation_ctx12set_n_backupEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
		m.T0[v11].(func(*base.Module, int32, int32))(m, l0, l1)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			return v6
		}
	}
}
func F__ZN19Sql_cmd_check_table7executeEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	v3 = int32(0)
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 132, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 324, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 504, 8))) = int64(677395519)
	v21 = F__ZL17mysql_admin_tableP3THDP10TABLE_LISTP15st_ha_check_optPK25st_mysql_const_lex_string13thr_lock_typebbjPFiS0_S2_S4_EM7handlerFiS0_S4_ESA_b(m, l1, v6, v4+int32(3168), int32(16825208), int32(6), v3, v3, int32(32), v3, int32(10920), v3, int32(10921), v3)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		return int32(0)
	} else {
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 132, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 324, 4))) = v6
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 8, 4))) = v6
		return v21
	}
}
func F__ZN19chunk_data_from_bufILj180EE9copy_dataEPhj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v6 == int32(0) {
		v25 = int32(0)
		v27 = int32(1)
	} else {
		if base.Ui32(v6) < base.Ui32(l3) {
			v12 = v6
		} else {
			v12 = l3
		}
		if v12 != 0 {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			base.MemoryCopy(m, l2, l1+v13+int32(12), v12)
		} else {
		}
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v18 - v12
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v21 + v12
		v25 = v12
		v27 = base.B2i32(v12 == v18)
	}
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v27)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v25
	return
}
