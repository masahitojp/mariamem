package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN5mtr_t21rollback_to_savepointEmm(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	if base.Ui32(l1) < base.Ui32(l2) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v15 = l2<<(uint(int32(3))%32) - int32(8)
	v16 = l2
	goto L4
L2:
	;
	goto L3
L3:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v34 = int32(3)
	v36 = v33 + l1<<(uint(v34)%32)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v39 = v37 << (uint(v34) % 32)
	v41 = l2 << (uint(v34) % 32)
	v42 = v39 - v41
	if v41 != v39 {
		goto L9
	} else {
		goto L10
	}
L4:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	F__ZNK15mtr_memo_slot_t7releaseEv(m, v18+v15)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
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
	v25 = v16 - int32(1)
	if base.Ui32(l1) < base.Ui32(v25) {
		v15 = v15 - int32(8)
		v16 = v25
		goto L4
	} else {
		goto L8
	}
L8:
	;
	goto L5
L9:
	;
	if v42 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	v48 = v33
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = (v36 + v42 - v48) >> (uint(int32(3)) % 32)
	return
L12:
	;
	base.MemoryCopy(m, v36, v41+v33, v42)
	goto L14
L13:
	;
	goto L14
L14:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v48 = v47
	goto L11
}
func F__ZN5mtr_t5writeILj8ELNS_10write_typeE0EhEEbRK11buf_block_tPvT1_(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v42 int64
	_ = v42
	var v45 int64
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v84 int32
	_ = v84
	var v88 int64
	_ = v88
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v127 int64
	_ = v127
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v140 int64
	_ = v140
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v7&int32(1) != 0 {
		v34 = l2
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return
L2:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(720575940379279360)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v42) {
		goto L13
	} else {
		goto L14
	}
L3:
	;
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v10 != 0 {
		v34 = l2
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	if v13 != 0 {
		v34 = l2 + int32(1)
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
	if v16 != 0 {
		v34 = l2 + int32(2)
		goto L2
	} else {
		goto L6
	}
L6:
	;
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))))
	if v19 != 0 {
		v34 = l2 + int32(3)
		goto L2
	} else {
		goto L7
	}
L7:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))))
	if v22 != 0 {
		v34 = l2 + int32(4)
		goto L2
	} else {
		goto L8
	}
L8:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 5, 1))))
	if v25 != 0 {
		v34 = l2 + int32(5)
		goto L2
	} else {
		goto L9
	}
L9:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v28 != 0 {
		v34 = l2 + int32(6)
		goto L2
	} else {
		goto L10
	}
L10:
	;
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 7, 1))))
	if v29 == int32(10) {
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v34 = l2 + int32(7)
	goto L2
L12:
	;
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v116&int32(1) == int32(0) {
		goto L30
	} else {
		goto L31
	}
L13:
	;
	v45 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(16), 8))), uint64(v45))
	goto L12
L14:
	;
	goto L15
L15:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	v50 = v48 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v50)
	if v48&int32(3) == int32(1) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	goto L12
L17:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v56 == int32(0) {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v64 = v61
	v65 = v56 << (uint(int32(3)) % 32)
	goto L19
L19:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	if v68 != l1 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	goto L16
L21:
	;
	v100 = int32(8)
	v103 = v65 - v100
	if v103 != 0 {
		v64 = v64 + v100
		v65 = v103
		goto L19
	} else {
		goto L29
	}
L22:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+int32(4))), 0, 4)))
	if v72&int32(6) == int32(0) {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	if v72&int32(16) != 0 {
		goto L16
	} else {
		goto L24
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+int32(4))), 0, 4))) = v72 | int32(16)
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v84&int32(8) != 0 {
		goto L16
	} else {
		goto L25
	}
L25:
	;
	v88 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(16), 8)))))
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if base.Ui64(v88) < base.Ui64(int64(2)) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v96 = int32(8)
	goto L28
L27:
	;
	v96 = int32(0)
	goto L28
L28:
	;
	v97 = v89&int32(247) | v96
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v97)
	goto L12
L29:
	;
	goto L20
L30:
	;
	v121 = v34 - v37
	v124 = l2 + int32(8) - v34
	if base.Ui32(v124) <= base.Ui32(int32(490)) {
		goto L34
	} else {
		goto L35
	}
L31:
	;
	goto L32
L32:
	;
	goto L1
L33:
	;
	v158 = v124 + v121
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))) = uint16(v158)
	goto L32
L34:
	;
	v127 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v131 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l0, v127, l1, v124, int32(1), v121&int32(65535))
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	goto L36
L36:
	;
	v140 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v144 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l0, v140, l1, v124, int32(0), v121&int32(65535))
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L37
	} else {
		goto L42
	}
L37:
	;
	return
L38:
	;
	if v124 != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	base.MemoryCopy(m, v131, v34, v124)
	goto L41
L40:
	;
	goto L41
L41:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 516, 4))) = v131 + v124 - v134 - int32(8)
	goto L33
L42:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 516, 4))) = v144 - v146 - int32(8)
	F__ZN9mtr_buf_t4pushEPKhj(m, l0+int32(160), v34, v124)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L37
	} else {
		goto L43
	}
L43:
	;
	goto L33
}
