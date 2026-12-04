package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN9Item_cond17fix_after_pulloutEP13st_select_lexPP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v6 int64
	_ = v6
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int64
	_ = v34
	var v35 int32
	_ = v35
	var v36 int64
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int64
	_ = v57
	var v60 int64
	_ = v60
	var v63 int64
	_ = v63
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	v6 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8))) = int64(-1)
	v10 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v10)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = v6
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8))) = v6
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	if v17 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v22 = v17
	v24 = v16
	v26 = v16 + int32(4)
	goto L4
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 52, 4)))
	m.T0[v28].(func(*base.Module, int32, int32, int32, int32))(m, v22, l1, v26, l3)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	return
L7:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 236, 4)))
	v34 = m.T0[v33].(func(*base.Module, int32) int64)(m, v31)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = v34 | v36
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 284, 4)))
	v41 = m.T0[v40].(func(*base.Module, int32) int32)(m, v31)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))))
	v44 = v41 & v43
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v44)
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 284, 4)))
	v49 = m.T0[v48].(func(*base.Module, int32) int32)(m, v31)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L6
	} else {
		goto L10
	}
L10:
	;
	if v49 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v63 = int64(0)
	goto L13
L12:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 244, 4)))
	v53 = m.T0[v52].(func(*base.Module, int32) int64)(m, v31)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L6
	} else {
		goto L14
	}
L13:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8))) = v63
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4)))
	if v68 != 0 {
		v22 = v68
		v24 = v65
		v26 = v65 + int32(4)
		goto L4
	} else {
		goto L15
	}
L14:
	;
	v55 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v55)
	v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8))) = v53 | v57
	v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8)))
	v63 = v53 & v60
	goto L13
L15:
	;
	goto L5
}
func F__ZN9Item_cond18update_used_tablesEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int64
	_ = v19
	var v20 int32
	_ = v20
	var v21 int64
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	v4 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = int64(0)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v11 = v8
	goto L1
L1:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	if v12 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	return
L3:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 300, 4)))
	m.T0[v14].(func(*base.Module, int32))(m, v12)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	goto L2
L6:
	;
	return
L7:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 236, 4)))
	v19 = m.T0[v18].(func(*base.Module, int32) int64)(m, v12)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = v19 | v21
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 284, 4)))
	v26 = m.T0[v25].(func(*base.Module, int32) int32)(m, v12)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))))
	v29 = v26 & v28
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v29)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v11 = v31
	goto L1
}
func F__ZN9Item_condC2EP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v16 int32
	_ = v16
	var v23, v23__h uint64
	_, _ = v23, v23__h
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v39 int64
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v58 int64
	_ = v58
	var v60 int32
	_ = v60
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v90 int64
	_ = v90
	var v95 int64
	_ = v95
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int64
	_ = v107
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	v4 = int32(0)
	v6 = m.G0
	v7 = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v7
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))) = uint8(v4)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v4
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v7
	v23, v23__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(32), v23, v23__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 2))) = uint16(v4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 8))) = int64(-72057594037927932)
	v30 = int32(61)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))) = uint8(v30)
	if v16&int32(4096) != 0 {
		v36 = int32(223)
	} else {
		v36 = int32(255)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v36
	v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 8))) = v39
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v39
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l0
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 2320, 4)))
	if v46 == int32(0) {
	} else {
		v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 560, 4)))
		v50 = int32(1)
		if base.Ui32(v50) < base.Ui32(v49-v50) {
		} else {
			v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 512, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 512, 4))) = v54 + int32(1)
		}
	}
	v58 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8))) = v58
	v60 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 70, 2))) = uint16(v60)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(18522012)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16363304)
	v68 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v70 = v68 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v70)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8))) = v58
	v74 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v74)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = v58
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v60
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v60
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(16217100)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = l0 + int32(132)
	v90 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16216200)
	v95 = v90 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v95)>>(uint(int64(32))%64))) != 0 {
		v100 = int32(-1)
	} else {
		v100 = base.I32_wrap_i64(v95)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v100
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16216308, 0, 4)))
	m.T0[v103].(func(*base.Module, int32))(m, l0)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		v106 = int32(m.ExcTag)
		v107 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v6
		v110 = F__ZN16Item_basic_valueD2Ev(m, l0)
		mBase = m.M
		v113 = m.ExcPending
		if v113 != 0 {
		} else {
			{
				m.ExcTag = uint32(v106)
				m.ExcVals[0] = uint64(v107)
				m.ExcPending = 1
			}
		}
		return int32(0)
	} else {
		v115 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v115)
		return l0
	}
}
func F__ZN9Item_func22raise_numeric_overflowEPKc(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int64
	_ = v54
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	v3 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(288)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4))) = v3
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v12
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 2))) = uint16(v3)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 8))) = int64(1099511627776)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = v7 + int32(32)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 296, 4)))
	m.T0[v25].(func(*base.Module, int32, int32, int32))(m, l0, v7+int32(8), int32(512))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		v53 = int32(m.ExcTag)
		v54 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v7
		v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
		if v57 == int32(1) {
			v60 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v60)
			v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
			F_my_free(m, v62)
			mBase = m.M
			v64 = m.ExcPending
			if v64 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v70 = m.ExcPending
				if v70 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v53)
					m.ExcVals[0] = uint64(v54)
					m.ExcPending = 1
				}
				return
			}
		} else {
			{
				m.ExcTag = uint32(v53)
				m.ExcVals[0] = uint64(v54)
				m.ExcPending = 1
			}
			return
		}
	} else {
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
		if v29 != 0 {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4)))
			if base.Ui32(v28) < base.Ui32(v30) {
				v39 = v29
				v41 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+v39)), 0, 1))) = uint8(v41)
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v44
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = l1
				F_my_error(m, int32(1690), int32(0), v7)
				mBase = m.M
				v50 = m.ExcPending
				if v50 != 0 {
					v53 = int32(m.ExcTag)
					v54 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
					if v57 == int32(1) {
						v60 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v60)
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
						F_my_free(m, v62)
						mBase = m.M
						v64 = m.ExcPending
						if v64 != 0 {
							m.ExcPending = 0
							m.G0 = v7
							F__ZSt9terminatev(m)
							mBase = m.M
							v70 = m.ExcPending
							if v70 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v53)
								m.ExcVals[0] = uint64(v54)
								m.ExcPending = 1
							}
							return
						}
					} else {
						{
							m.ExcTag = uint32(v53)
							m.ExcVals[0] = uint64(v54)
							m.ExcPending = 1
						}
						return
					}
				} else {
					v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
					if v72 == int32(1) {
						v75 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v75)
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
						F_my_free(m, v77)
						mBase = m.M
						v79 = m.ExcPending
						if v79 != 0 {
							m.ExcPending = 0
							m.G0 = v7
							F__ZSt9terminatev(m)
							mBase = m.M
							v85 = m.ExcPending
							if v85 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v7 + int32(288)
							return
						}
					} else {
						m.G0 = v7 + int32(288)
						return
					}
				}
			} else {
				v36 = F__ZN13Binary_string11realloc_rawEm(m, v7+int32(12), v28+int32(1))
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					v53 = int32(m.ExcTag)
					v54 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
					if v57 == int32(1) {
						v60 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v60)
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
						F_my_free(m, v62)
						mBase = m.M
						v64 = m.ExcPending
						if v64 != 0 {
							m.ExcPending = 0
							m.G0 = v7
							F__ZSt9terminatev(m)
							mBase = m.M
							v70 = m.ExcPending
							if v70 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v53)
								m.ExcVals[0] = uint64(v54)
								m.ExcPending = 1
							}
							return
						}
					} else {
						{
							m.ExcTag = uint32(v53)
							m.ExcVals[0] = uint64(v54)
							m.ExcPending = 1
						}
						return
					}
				} else {
					if v36 != 0 {
					} else {
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
						v39 = v38
						v41 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+v39)), 0, 1))) = uint8(v41)
					}
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v44
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = l1
					F_my_error(m, int32(1690), int32(0), v7)
					mBase = m.M
					v50 = m.ExcPending
					if v50 != 0 {
						v53 = int32(m.ExcTag)
						v54 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v7
						v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
						if v57 == int32(1) {
							v60 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v60)
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
							F_my_free(m, v62)
							mBase = m.M
							v64 = m.ExcPending
							if v64 != 0 {
								m.ExcPending = 0
								m.G0 = v7
								F__ZSt9terminatev(m)
								mBase = m.M
								v70 = m.ExcPending
								if v70 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v53)
									m.ExcVals[0] = uint64(v54)
									m.ExcPending = 1
								}
								return
							}
						} else {
							{
								m.ExcTag = uint32(v53)
								m.ExcVals[0] = uint64(v54)
								m.ExcPending = 1
							}
							return
						}
					} else {
						v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
						if v72 == int32(1) {
							v75 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v75)
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
							F_my_free(m, v77)
							mBase = m.M
							v79 = m.ExcPending
							if v79 != 0 {
								m.ExcPending = 0
								m.G0 = v7
								F__ZSt9terminatev(m)
								mBase = m.M
								v85 = m.ExcPending
								if v85 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v7 + int32(288)
								return
							}
						} else {
							m.G0 = v7 + int32(288)
							return
						}
					}
				}
			}
		} else {
			v36 = F__ZN13Binary_string11realloc_rawEm(m, v7+int32(12), v28+int32(1))
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				v53 = int32(m.ExcTag)
				v54 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v7
				v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
				if v57 == int32(1) {
					v60 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v60)
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
					F_my_free(m, v62)
					mBase = m.M
					v64 = m.ExcPending
					if v64 != 0 {
						m.ExcPending = 0
						m.G0 = v7
						F__ZSt9terminatev(m)
						mBase = m.M
						v70 = m.ExcPending
						if v70 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v53)
							m.ExcVals[0] = uint64(v54)
							m.ExcPending = 1
						}
						return
					}
				} else {
					{
						m.ExcTag = uint32(v53)
						m.ExcVals[0] = uint64(v54)
						m.ExcPending = 1
					}
					return
				}
			} else {
				if v36 != 0 {
				} else {
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
					v39 = v38
					v41 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+v39)), 0, 1))) = uint8(v41)
				}
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v44
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = l1
				F_my_error(m, int32(1690), int32(0), v7)
				mBase = m.M
				v50 = m.ExcPending
				if v50 != 0 {
					v53 = int32(m.ExcTag)
					v54 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
					if v57 == int32(1) {
						v60 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v60)
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
						F_my_free(m, v62)
						mBase = m.M
						v64 = m.ExcPending
						if v64 != 0 {
							m.ExcPending = 0
							m.G0 = v7
							F__ZSt9terminatev(m)
							mBase = m.M
							v70 = m.ExcPending
							if v70 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v53)
								m.ExcVals[0] = uint64(v54)
								m.ExcPending = 1
							}
							return
						}
					} else {
						{
							m.ExcTag = uint32(v53)
							m.ExcVals[0] = uint64(v54)
							m.ExcPending = 1
						}
						return
					}
				} else {
					v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
					if v72 == int32(1) {
						v75 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v75)
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
						F_my_free(m, v77)
						mBase = m.M
						v79 = m.ExcPending
						if v79 != 0 {
							m.ExcPending = 0
							m.G0 = v7
							F__ZSt9terminatev(m)
							mBase = m.M
							v85 = m.ExcPending
							if v85 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v7 + int32(288)
							return
						}
					} else {
						m.G0 = v7 + int32(288)
						return
					}
				}
			}
		}
	}
}
func F__ZN9Item_func33sync_with_sum_func_and_with_fieldER4ListI4ItemE(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
	if v6 != 0 {
		v7 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 70, 2))))
		v9 = v5
		v10 = v6
		v11 = v7
		for {
			v12 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 70, 2))))
			v13 = v11 | v12
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 70, 2))) = uint16(v13)
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
			if v16 != 0 {
				v9 = v15
				v10 = v16
				v11 = v13
				continue
			} else {
				break
			}
			break
		}
	} else {
	}
	return
}
func F__ZN9Item_func35restore_to_before_no_rows_in_resultEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	v2 = int32(0)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v5 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v7 = v2
	v8 = v2
	goto L4
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+v7)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 384, 4)))
	m.T0[v14].(func(*base.Module, int32))(m, v12)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	return
L7:
	;
	v20 = v8 + int32(1)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v20) < base.Ui32(v21) {
		v7 = v7 + int32(4)
		v8 = v20
		goto L4
	} else {
		goto L8
	}
L8:
	;
	goto L5
}
func F__ZN9Item_uintC2EP3THDPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	v5 = F__ZN8Item_intC2EP3THDPKcm(m, l0, l1, l2, l3)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 80, 4))) = int32(16268648)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = int32(16267772)
		v13 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 10, 1))) = uint8(v13)
		return v5
	}
}
