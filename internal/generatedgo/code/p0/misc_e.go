package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_EncodeSigAlgAndGetHashType(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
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
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v68 int32
	_ = v68
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	if v9 != int32(3) {
		v51 = int32(4)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v51
		v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 822, 1))))
		if v55 == int32(1) {
			v58 = int32(9)
		} else {
			v58 = v51
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v58
		v68 = int32(0)
	} else {
		v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
		if base.Ui32(v12) < base.Ui32(int32(3)) {
			v51 = int32(4)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v51
			v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 822, 1))))
			if v55 == int32(1) {
				v58 = int32(9)
			} else {
				v58 = v51
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v58
			v68 = int32(0)
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 821, 1))))
			v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 822, 1))))
			switch v18 - int32(1) {
			case 0, 2:
				v24 = v17
				v25 = v18
				v26 = v15 + v16
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1, 1))) = uint8(v25)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))) = uint8(v24)
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				v30 = v29
			default:
				v30 = v15
			case 7:
				v24 = int32(8)
				v25 = v17
				v26 = v15 + v16
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1, 1))) = uint8(v25)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))) = uint8(v24)
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				v30 = v29
			case 8:
				v24 = int32(8)
				v25 = int32(7)
				v26 = v15 + v16
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1, 1))) = uint8(v25)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))) = uint8(v24)
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				v30 = v29
			}
			v33 = int32(2)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v30 + v33
			v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 821, 1))))
			v45 = base.B2i32(base.Ui32((v37-int32(7))&int32(255)) < base.Ui32(int32(251)))
			if base.Ui32((v37-int32(7))&int32(255)) < base.Ui32(int32(251)) {
				v46 = int32(0)
			} else {
				v46 = v37 + v33
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v46
			if v45 == int32(0) {
				v68 = int32(0)
			} else {
				v68 = int32(-133)
			}
		}
	}
	return v68
}
func F___extenddftf2(m *base.Module, l0 int32, l1 float64) {
	mBase := m.M
	_ = mBase
	var v3 int64
	_ = v3
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int64
	_ = v13
	var v15 int64
	_ = v15
	var v19 int64
	_ = v19
	var v37 int64
	_ = v37
	var v39 int64
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v54 int64
	_ = v54
	var v62 int64
	_ = v62
	var v63 int64
	_ = v63
	var v67 int64
	_ = v67
	var v73 int64
	_ = v73
	var v74 int64
	_ = v74
	var v75 int64
	_ = v75
	var v77 int64
	_ = v77
	v3 = int64(0)
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = base.I64_reinterpret_f64(l1)
	v15 = v13 & int64(4503599627370495)
	v19 = int64(base.Ui64(v13)>>(uint(int64(52))%64)) & int64(2047)
	if v19 != v3 {
		if v19 != int64(2047) {
			v74 = v19 + int64(15360)
			v75 = int64(base.Ui64(v15) >> (uint(int64(4)) % 64))
			v77 = v15 << (uint(int64(60)) % 64)
		} else {
			v74 = int64(32767)
			v75 = int64(base.Ui64(v15) >> (uint(int64(4)) % 64))
			v77 = v15 << (uint(int64(60)) % 64)
		}
	} else {
		if v15 == int64(0) {
			v37 = int64(0)
			v74 = v37
			v75 = v3
			v77 = v37
		} else {
			v39 = int64(0)
			v41 = base.I32_wrap_i64(base.I64_clz(v15))
			v43 = v41 + int32(49)
			if v43&int32(64) != 0 {
				v62 = int64(0)
				v63 = v15 << (uint(base.I64_extend_i32_u(v41+int32(-15))) % 64)
			} else {
				if v43 == int32(0) {
					v62 = v15
					v63 = v39
				} else {
					v54 = base.I64_extend_i32_u(v43)
					v62 = v15 << (uint(v54) % 64)
					v63 = v39<<(uint(v54)%64) | int64(base.Ui64(v15)>>(uint(base.I64_extend_i32_u(int32(64)-v43))%64))
				}
			}
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8))) = v62
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8))) = v63
			v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8)))
			v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8)))
			v74 = base.I64_extend_i32_u(int32(15372) - v41)
			v75 = v67 ^ int64(281474976710656)
			v77 = v73
		}
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v77
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v13&int64(-9223372036854775807-1) | v74<<(uint(int64(48))%64) | v75
	m.G0 = v11 + int32(16)
	return
}
func F_enough_free_entries_on_page(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v59 int32
	_ = v59
	v6 = int32(1)
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7, 1))))
	if v7&int32(127) == v6 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v59
L2:
	;
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))))
	if v12 != int32(255) {
		v59 = v6
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 900, 4)))
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))))
	v23 = v19 + v20 + int32(1)
	if base.Ui32(v23) < base.Ui32(int32(256)) {
		v59 = v6
		goto L1
	} else {
		goto L6
	}
L5:
	;
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9, 1))))
	return base.B2i32(v15 != int32(255))
L6:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9, 1))))
	if v26 == int32(255) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v59 = int32(0)
	goto L1
L8:
	;
	v30 = v23 - int32(256)
	if v30 == int32(0) {
		v59 = v6
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1464, 4)))
	v37 = v30
	v39 = v26
	goto L10
L10:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v33-v39<<(uint(int32(2))%32)-int32(5))), 0, 1))))
	if v45 == int32(255) {
		goto L7
	} else {
		goto L12
	}
L11:
	;
	v59 = v6
	goto L1
L12:
	;
	v49 = v37 - int32(1)
	if v49 != 0 {
		v37 = v49
		v39 = v45
		goto L10
	} else {
		goto L13
	}
L13:
	;
	goto L11
}
