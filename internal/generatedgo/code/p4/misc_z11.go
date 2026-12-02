package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z11make_stringP3THDPKcS2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v6 = l3 - l2
	v7 = F_strmake_root(m, v5, l2, v6)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v6
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v7
		return
	}
}
func F__Z11mdl_releaseP3THDP10MDL_ticket(m *base.Module, l0 int32, l1 int32) {
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	v4 = m.G0
	if l0 == int32(0) {
		return
	} else {
		if l1 == int32(0) {
			return
		} else {
			F__ZN11MDL_context12release_lockEP10MDL_ticket(m, l0+int32(296), l1)
			v12 = m.ExcPending
			if v12 != 0 {
				m.ExcPending = 0
				m.G0 = v4
				F__ZSt9terminatev(m)
				v18 = m.ExcPending
				if v18 != 0 {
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
func F__Z11page_createP11buf_block_tP5mtr_tb(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int64
	_ = v11
	var v14 int64
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v53 int32
	_ = v53
	var v57 int64
	_ = v57
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v85 int32
	_ = v85
	var v90 int64
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v118, v118__h uint64
	_, _ = v118, v118__h
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v132 int64
	_ = v132
	var v136, v136__h uint64
	_, _ = v136, v136__h
	var v140 int32
	_ = v140
	var v147 int64
	_ = v147
	var v150 int64
	_ = v150
	var v154, v154__h uint64
	_, _ = v154, v154__h
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v179 int32
	_ = v179
	v3 = l2
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v11) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
	if v85&int32(1) == int32(0) {
		goto L19
	} else {
		goto L20
	}
L2:
	;
	v14 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8))), uint64(v14))
	goto L1
L3:
	;
	goto L4
L4:
	;
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
	v19 = v17 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))) = uint8(v19)
	if v17&int32(3) == int32(1) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	goto L1
L6:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v25 == int32(0) {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v33 = v30
	v34 = v25 << (uint(int32(3)) % 32)
	goto L8
L8:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	if v37 != l0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L5
L10:
	;
	v69 = int32(8)
	v72 = v34 - v69
	if v72 != 0 {
		v33 = v33 + v69
		v34 = v72
		goto L8
	} else {
		goto L18
	}
L11:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+int32(4))), 0, 4)))
	if v41&int32(6) == int32(0) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	if v41&int32(16) != 0 {
		goto L5
	} else {
		goto L13
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+int32(4))), 0, 4))) = v41 | int32(16)
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
	if v53&int32(8) != 0 {
		goto L5
	} else {
		goto L14
	}
L14:
	;
	v57 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8)))))
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
	if base.Ui64(v57) < base.Ui64(int64(2)) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v65 = int32(8)
	goto L17
L16:
	;
	v65 = int32(0)
	goto L17
L17:
	;
	v66 = v58&int32(247) | v65
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))) = uint8(v66)
	goto L1
L18:
	;
	goto L9
L19:
	;
	v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v91 = int32(1)
	v93 = F__ZN5mtr_t9log_writeILh32EEEPh9page_id_tPK10buf_page_tmbm(m, l1, v90, l0, v91, v91)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	goto L21
L21:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v107 = v105 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v107
	if v107 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	return
L23:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 1))) = uint8(v3)
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 516, 4))) = v93 - v96 - int32(7)
	v101 = int32(24)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))) = uint16(v101)
	goto L21
L24:
	;
	v111 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 2))))
	v113 = v111 + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 2))) = uint16(v113)
	goto L26
L25:
	;
	goto L26
L26:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 38, 8))) = int64(0)
	v118, v118__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v115, int32(46), v118, v118__h)
	v121 = int32(48965)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 24, 2))) = uint16(v121)
	v123 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 62, 2))) = uint16(v123)
	v125 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 39, 1))) = uint8(v125)
	v127 = int32(5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 51, 1))) = uint8(v127)
	if v3 != 0 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 41, 1))) = uint8(v164)
	v166 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 43, 1))) = uint8(v166)
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v170 = v169 + v162
	if v170 != 0 {
		goto L31
	} else {
		goto L32
	}
L28:
	;
	v129 = int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 42, 1))) = uint8(v129)
	v132 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16874336, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 94, 8))) = v132
	base.Simd_p_fx187(m, v115)
	v140 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 16874360, 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 118, 2))) = uint16(v140)
	v161 = int32(99)
	v162 = int32(-128)
	v163 = int32(112)
	v164 = int32(120)
	goto L27
L29:
	;
	goto L30
L30:
	;
	v147 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16874391, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 117, 8))) = v147
	v150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16874384, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 110, 8))) = v150
	base.Simd_p_fx680(m, v115)
	v161 = int32(101)
	v162 = int32(-133)
	v163 = int32(116)
	v164 = int32(125)
	goto L27
L31:
	;
	base.MemoryFill(m, v115+v164, int32(0), v170)
	goto L33
L32:
	;
	goto L33
L33:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115+v169-int32(11))), 0, 1))) = uint8(v163)
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115+v179-int32(9))), 0, 1))) = uint8(v161)
	return
}
