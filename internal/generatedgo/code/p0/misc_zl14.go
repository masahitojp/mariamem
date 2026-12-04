package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL14flst_zero_bothRK11buf_block_tPhP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v19 int64
	_ = v19
	var v22 int64
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v61 int32
	_ = v61
	var v65 int64
	_ = v65
	var v66 int32
	_ = v66
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v93 int32
	_ = v93
	var v96 int64
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v125 int64
	_ = v125
	var v128 int64
	_ = v128
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v167 int32
	_ = v167
	var v171 int64
	_ = v171
	var v172 int32
	_ = v172
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v199 int32
	_ = v199
	var v204 int64
	_ = v204
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v244 int32
	_ = v244
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v8 = l1 - v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v9 == int32(-1) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v115 = F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EmEEbRK11buf_block_tPvT1_(m, l2, l0, l1+int32(4), int32(0))
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L22
	} else {
		goto L24
	}
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+v7)), 0, 4))) = int32(-1)
	v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v19) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v93&int32(1) != 0 {
		goto L1
	} else {
		goto L21
	}
L4:
	;
	v22 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8))), uint64(v22))
	goto L3
L5:
	;
	goto L6
L6:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	v27 = v25 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v27)
	if v25&int32(3) == int32(1) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	goto L3
L8:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	if v33 == int32(0) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v41 = v38
	v42 = v33 << (uint(int32(3)) % 32)
	goto L10
L10:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	if v45 != l0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	goto L7
L12:
	;
	v77 = int32(8)
	v80 = v42 - v77
	if v80 != 0 {
		v41 = v41 + v77
		v42 = v80
		goto L10
	} else {
		goto L20
	}
L13:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(4))), 0, 4)))
	if v49&int32(6) == int32(0) {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	if v49&int32(16) != 0 {
		goto L7
	} else {
		goto L15
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(4))), 0, 4))) = v49 | int32(16)
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v61&int32(8) != 0 {
		goto L7
	} else {
		goto L16
	}
L16:
	;
	v65 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8)))))
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if base.Ui64(v65) < base.Ui64(int64(2)) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v73 = int32(8)
	goto L19
L18:
	;
	v73 = int32(0)
	goto L19
L19:
	;
	v74 = v66&int32(247) | v73
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v74)
	goto L3
L20:
	;
	goto L11
L21:
	;
	v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v98 = F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm(m, l2, v96, l0, int32(2), v8)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	return
L23:
	;
	v100 = int32(65284)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 2))) = uint16(v100)
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 516, 4))) = v98 - v102 - int32(6)
	v108 = v8 + int32(4)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))) = uint16(v108)
	goto L1
L24:
	;
	v117 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 2))) = uint16(v117)
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 4))) = v119
	v125 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v125) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v199&int32(1) == int32(0) {
		goto L43
	} else {
		goto L44
	}
L26:
	;
	v128 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8))), uint64(v128))
	goto L25
L27:
	;
	goto L28
L28:
	;
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	v133 = v131 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v133)
	if v131&int32(3) == int32(1) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	goto L25
L30:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	if v139 == int32(0) {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v147 = v144
	v148 = v139 << (uint(int32(3)) % 32)
	goto L32
L32:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
	if v151 != l0 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	goto L29
L34:
	;
	v183 = int32(8)
	v186 = v148 - v183
	if v186 != 0 {
		v147 = v147 + v183
		v148 = v186
		goto L32
	} else {
		goto L42
	}
L35:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147+int32(4))), 0, 4)))
	if v155&int32(6) == int32(0) {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	if v155&int32(16) != 0 {
		goto L29
	} else {
		goto L37
	}
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147+int32(4))), 0, 4))) = v155 | int32(16)
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v167&int32(8) != 0 {
		goto L29
	} else {
		goto L38
	}
L38:
	;
	v171 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8)))))
	v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if base.Ui64(v171) < base.Ui64(int64(2)) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v179 = int32(8)
	goto L41
L40:
	;
	v179 = int32(0)
	goto L41
L41:
	;
	v180 = v172&int32(247) | v179
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v180)
	goto L25
L42:
	;
	goto L33
L43:
	;
	v204 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui32(int32(-7)) < base.Ui32(v8) {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	goto L45
L45:
	;
	return
L46:
	;
	v212 = int32(-12)
	goto L48
L47:
	;
	v212 = int32(13)
	goto L48
L48:
	;
	v214 = v212 - int32(2)
	if base.Ui32(v214) < base.Ui32(int32(16512)) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v217 = int32(3)
	goto L51
L50:
	;
	v217 = int32(4)
	goto L51
L51:
	;
	v219 = base.B2i32(base.Ui32(v214) < base.Ui32(int32(128)))
	if base.Ui32(v214) < base.Ui32(int32(128)) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v220 = int32(2)
	goto L54
L53:
	;
	v220 = v217
	goto L54
L54:
	;
	v223 = F__ZN5mtr_t9log_writeILh80EEEPh9page_id_tPK10buf_page_tmbm(m, l2, v204, l0, v220, v8+int32(6))
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L22
	} else {
		goto L55
	}
L55:
	;
	v225 = int32(6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 1))) = uint8(v225)
	if base.Ui32(v214) < base.Ui32(int32(128)) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v235 = v214
	v236 = v223 + int32(1)
	goto L58
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 1, 4))) = int32(-1075843088)
	v235 = v212 - int32(270549122)
	v236 = v223 + int32(5)
	goto L58
L58:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 1))) = uint8(v235)
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 516, 4))) = v236 - v238 - int32(7)
	v244 = v8 + int32(12)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))) = uint16(v244)
	goto L45
}
func F__ZL14mem_heap_emptyP16mem_block_info_t(m *base.Module, l0 int32) {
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
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(40))), 0, 4)))
	v8 = l0 + v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v9 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if l0 == v35 {
		goto L13
	} else {
		goto L14
	}
L2:
	;
	v11 = v9
	goto L5
L3:
	;
	goto L4
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 36, 0, 4))) = v8
	v35 = int32(0)
	v36 = v8
	goto L1
L5:
	;
	if base.Ui32(v8) < base.Ui32(v11) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, l0, v11)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(36))), 0, 4)))
	if base.Ui32(v11+v17) < base.Ui32(v8) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v22 = v8 - v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(36))), 0, 4))) = v22
	v35 = v11
	v36 = v22
	goto L1
L10:
	;
	return
L11:
	;
	if v24 != 0 {
		v11 = v24
		goto L5
	} else {
		goto L12
	}
L12:
	;
	goto L6
L13:
	;
	return
L14:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(40))), 0, 4)))
	if v36 != v41 {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, l0, v35)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L10
	} else {
		goto L16
	}
L16:
	;
	goto L13
}
func F__ZL14merge_on_condsP3THDP10TABLE_LISTb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	v10 = m.G0
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	if v11 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 392, 4)))
	v14 = m.T0[v13].(func(*base.Module, int32, int32) int32)(m, v11, l0)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v19 = int32(0)
	goto L3
L3:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 244, 4)))
	if v20 == int32(0) {
		v80 = v19
		goto L6
	} else {
		goto L7
	}
L4:
	;
	return int32(0)
L5:
	;
	v19 = v14
	goto L3
L6:
	;
	return v80
L7:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 132, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 324, 4)))
	if v24 == int32(0) {
		v80 = v19
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v30 = v24
	v32 = v19
	goto L9
L9:
	;
	if l2 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	v80 = v73
	goto L6
L11:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	if v76 != 0 {
		v30 = v76
		v32 = v73
		goto L9
	} else {
		goto L30
	}
L12:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 244, 4)))
	if v40 != 0 {
		v73 = v32
		goto L11
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v41 = F__ZL14merge_on_condsP3THDP10TABLE_LISTb(m, l0, v30, l2)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L4
	} else {
		goto L16
	}
L15:
	;
	goto L14
L16:
	;
	if v41 == int32(0) {
		v73 = v32
		goto L11
	} else {
		goto L17
	}
L17:
	;
	if v32 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v73 = v41
	goto L11
L19:
	;
	goto L20
L20:
	;
	goto L21
L21:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v49 = F_alloc_root(m, v47, int32(176))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	if v49 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L23:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L4
	} else {
		goto L25
	}
L24:
	;
	goto L22
L25:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L26:
	;
	v73 = int32(0)
	goto L11
L27:
	;
	goto L28
L28:
	;
	v60 = F__ZN9Item_condC2EP3THDP4ItemS3_(m, v49, l0, v32, v41)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L4
	} else {
		goto L29
	}
L29:
	;
	v62 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 168, 4))) = v62
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 128, 4))) = int32(16252508)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = int32(16251608)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 160, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 156, 4))) = v62
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 164, 4))) = v60 + int32(160)
	v73 = v60
	goto L11
L30:
	;
	goto L10
}
func F__ZL14read_insert_idP3THD(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int64
	_ = v7
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10036, 4)))
	if v2 == int32(0) {
		return int64(0)
	} else {
		v7 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 8)))
		return v7
	}
}
func F__ZL14rr_index_firstP11READ_RECORD(m *base.Module, l0 int32) int32 {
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
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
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
	var v22 int32
	_ = v22
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 24, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) int32)(m, v4)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		if v7 != 0 {
			v20 = v7
			v21 = F__ZL15rr_handle_errorP11READ_RECORDi(m, l0, v20)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return int32(0)
			} else {
				return v21
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(9892)
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4)))
			v16 = F__ZN7handler14ha_index_firstEPh(m, v14, v15)
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return int32(0)
			} else {
				if v16 != 0 {
					v20 = v16
					v21 = F__ZL15rr_handle_errorP11READ_RECORDi(m, l0, v20)
					mBase = m.M
					v22 = m.ExcPending
					if v22 != 0 {
						return int32(0)
					} else {
						return v21
					}
				} else {
					return int32(0)
				}
			}
		}
	}
}
func F__ZL14yy_fatal_errorPKcPv_2(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	v3 = m.G0
	v5 = v3 - int32(16)
	m.G0 = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = l0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8954320, 0, 4)))
	v11 = F_fprintf(m, v9, int32(8936394), v5)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return
	} else {
		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8701552), int32(1807))
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
