package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z17add_value_to_listP3THDP4Item(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	v5 = m.G0
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v9 = F_alloc_root(m, v7, int32(8))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		m.ExcPending = 0
		m.G0 = v5
		F__ZSt9terminatev(m)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v9 == int32(0) {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 2672, 4)))
			v22 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v22
			return base.B2i32(v9 == v22)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = l1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(18586424)
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 2672, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = v9
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 2672, 4)))
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 2672, 4))) = v33
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 2676, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 2676, 4))) = v35 + int32(1)
			return base.B2i32(v9 == int32(0))
		}
	}
}
func F__Z17btr_write_autoincP5trx_tP12dict_index_tyb(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int64
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int64
	_ = v66
	var v71 int32
	_ = v71
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int64
	_ = v136
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	v10 = m.G0
	v12 = v10 - int32(720)
	m.G0 = v12
	v14 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 688, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 160, 4))) = v14
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = l0
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v12 + int32(32)
	v28 = v12 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 176, 4))) = v28
	v31 = v12 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 168, 4))) = v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 164, 4))) = v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 172, 4))) = v28
	v35 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 688, 4))) = v35
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 160, 4))) = v35
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 2))) = uint16(v35)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v35
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v35
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 712, 4))) = v35
	v52 = v12 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 176, 4))) = v52
	v55 = v12 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 168, 4))) = v55
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 164, 4))) = v55
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 172, 4))) = v52
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 6, 1))))
	v61 = v59 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 6, 1))) = uint8(v61)
	v63 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 28, 4)))
	v66 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 32, 4))))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 192, 4)))
	if v71&int32(16) != 0 {
	} else {
	}
	v85 = int32(0)
	v88 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, v63|v66<<(uint(int64(32))%64), int32(4), v85, int32(10), v12, v85)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		v135 = int32(m.ExcTag)
		v136 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v12
		F__ZN5mtr_tD2Ev(m, v12)
		mBase = m.M
		v140 = m.ExcPending
		if v140 != 0 {
		} else {
			{
				m.ExcTag = uint32(v135)
				m.ExcVals[0] = uint64(v136)
				m.ExcPending = 1
			}
		}
		return
	} else {
		if v88 != 0 {
			v94 = base.AtomicLoad32_16u(m, v88, int32(30))
			if v94 == int32(0) {
				v99 = base.AtomicLoad32_16u(m, int32(18742208), int32(0))
				base.AtomicStore32_16(m, v88, int32(30), v99)
			} else {
			}
			v103 = base.AtomicLoad32_16u(m, v88, int32(178))
			if v103&int32(16) != 0 {
			} else {
				v108 = base.AtomicLoad32_16u(m, int32(18742210), int32(0))
				if v108 != 0 {
					v110 = base.AtomicLoad32_16u(m, v88, int32(30))
					if v110 == int32(0) {
					} else {
						v115 = base.AtomicLoad32_16u(m, int32(18742208), int32(0))
						if base.Ui32((v115-v110)&int32(65535)) <= base.Ui32(v108) {
						} else {
							v123 = base.AtomicRmwOr32_16u(m, v88, int32(178), int32(16))
						}
					}
				} else {
					v123 = base.AtomicRmwOr32_16u(m, v88, int32(178), int32(16))
				}
			}
			v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 32, 4)))
			if v128 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v65
			} else {
			}
			F__Z16page_set_autoincP11buf_block_tyP5mtr_tb(m, v88, l2, v12, l3)
			mBase = m.M
			v131 = m.ExcPending
			if v131 != 0 {
				v135 = int32(m.ExcTag)
				v136 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v12
				F__ZN5mtr_tD2Ev(m, v12)
				mBase = m.M
				v140 = m.ExcPending
				if v140 != 0 {
				} else {
					{
						m.ExcTag = uint32(v135)
						m.ExcVals[0] = uint64(v136)
						m.ExcPending = 1
					}
				}
				return
			} else {
				F__ZN5mtr_t6commitEv(m, v12)
				mBase = m.M
				v133 = m.ExcPending
				if v133 != 0 {
					v135 = int32(m.ExcTag)
					v136 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v12
					F__ZN5mtr_tD2Ev(m, v12)
					mBase = m.M
					v140 = m.ExcPending
					if v140 != 0 {
					} else {
						{
							m.ExcTag = uint32(v135)
							m.ExcVals[0] = uint64(v136)
							m.ExcPending = 1
						}
					}
					return
				} else {
					F__ZN5mtr_tD2Ev(m, v12)
					mBase = m.M
					v143 = m.ExcPending
					if v143 != 0 {
						return
					} else {
						m.G0 = v12 + int32(720)
						return
					}
				}
			}
		} else {
			F__ZN5mtr_t6commitEv(m, v12)
			mBase = m.M
			v133 = m.ExcPending
			if v133 != 0 {
				v135 = int32(m.ExcTag)
				v136 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v12
				F__ZN5mtr_tD2Ev(m, v12)
				mBase = m.M
				v140 = m.ExcPending
				if v140 != 0 {
				} else {
					{
						m.ExcTag = uint32(v135)
						m.ExcVals[0] = uint64(v136)
						m.ExcPending = 1
					}
				}
				return
			} else {
				F__ZN5mtr_tD2Ev(m, v12)
				mBase = m.M
				v143 = m.ExcPending
				if v143 != 0 {
					return
				} else {
					m.G0 = v12 + int32(720)
					return
				}
			}
		}
	}
}
func F__Z17buf_LRU_add_blockP10buf_page_tb(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v192 int32
	_ = v192
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v224 int32
	_ = v224
	if l1 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v75 = base.AtomicLoad32_16u(m, l0, int32(178))
	v77 = v75 & int32(7)
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v77 != 0 {
		goto L19
	} else {
		goto L20
	}
L2:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742864, 0, 4)))
	v39 = l0 + v38
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742868, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4))) = v41
	v43 = v41 + v38
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4))) = v44
	if v44 != 0 {
		goto L13
	} else {
		goto L14
	}
L3:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742852, 0, 4)))
	if base.Ui32(int32(511)) < base.Ui32(v8) {
		goto L2
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742864, 0, 4)))
	v13 = l0 + v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(0)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742856, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v17
	if v17 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L5
L7:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742864, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v20)), 0, 4))) = l0
	goto L9
L8:
	;
	goto L9
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742856, 0, 4))) = l0
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742860, 0, 4)))
	if v26 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742860, 0, 4))) = l0
	goto L12
L11:
	;
	goto L12
L12:
	;
	v31 = int32(18742852)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742852, 0, 4)))
	v35 = v33 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742852, 0, 4))) = v35
	v68 = v35
	goto L1
L13:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742864, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+v47)), 0, 4))) = l0
	goto L15
L14:
	;
	goto L15
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4))) = l0
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742860, 0, 4)))
	if v41 == v52 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742860, 0, 4))) = l0
	goto L18
L17:
	;
	goto L18
L18:
	;
	v56 = int32(18742852)
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742852, 0, 4)))
	v59 = int32(1)
	v60 = v58 + v59
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742852, 0, 4))) = v60
	v62 = int32(18742872)
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742872, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742872, 0, 4))) = v64 + v59
	v68 = v60
	goto L1
L19:
	;
	v81 = int32(512) << (uint(v77) % 32)
	goto L21
L20:
	;
	v81 = v80
	goto L21
L21:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742092, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742092, 0, 4))) = v81 + v83
	if base.Ui32(int32(513)) <= base.Ui32(v68) {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8664686), int32(8701809), int32(451))
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L44
	} else {
		goto L63
	}
L23:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	if v173 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L24:
	;
	v89 = base.AtomicLoad32_16u(m, l0, int32(178))
	if l1 == int32(base.Ui32(v89&int32(32))>>(uint(int32(5))%32)) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	goto L26
L26:
	;
	if v68 != int32(512) {
		goto L23
	} else {
		goto L46
	}
L27:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742868, 0, 4)))
	if v102 == int32(0) {
		goto L22
	} else {
		goto L32
	}
L28:
	;
	if l1 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v97 = base.AtomicRmwOr32_16u(m, l0, int32(178), int32(32))
	goto L27
L30:
	;
	goto L31
L31:
	;
	v100 = base.AtomicRmwAnd32_16u(m, l0, int32(178), int32(-33))
	goto L27
L32:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742852, 0, 4)))
	v108 = v106 - int32(25)
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742140, 0, 4)))
	v113 = int32(base.Ui32(v110*v106) >> (uint(int32(10)) % 32))
	if base.Ui32(v108) < base.Ui32(v113) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v115 = v108
	goto L35
L34:
	;
	v115 = v113
	goto L35
L35:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742872, 0, 4)))
	v122 = v119
	v123 = v102
	goto L36
L36:
	;
	if base.Ui32(v122+int32(20)) < base.Ui32(v115) {
		goto L39
	} else {
		goto L40
	}
L37:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8664695), int32(8701809), int32(480))
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L44
	} else {
		goto L45
	}
L38:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742868, 0, 4)))
	if v157 != 0 {
		v122 = v154
		v123 = v157
		goto L36
	} else {
		goto L43
	}
L39:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 192, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742868, 0, 4))) = v130
	v132 = int32(18742872)
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742872, 0, 4)))
	v136 = v134 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742872, 0, 4))) = v136
	v140 = base.AtomicRmwOr32_16u(m, v130, int32(178), int32(32))
	v154 = v136
	goto L38
L40:
	;
	goto L41
L41:
	;
	if base.Ui32(v122) <= base.Ui32(v115+int32(20)) {
		goto L23
	} else {
		goto L42
	}
L42:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 196, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742868, 0, 4))) = v143
	v145 = int32(18742872)
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742872, 0, 4)))
	v149 = v147 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742872, 0, 4))) = v149
	v153 = base.AtomicRmwAnd32_16u(m, v123, int32(178), int32(-33))
	v154 = v149
	goto L38
L43:
	;
	goto L37
L44:
	;
	return
L45:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L46:
	;
	F__ZL16buf_LRU_old_initv(m)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L44
	} else {
		goto L47
	}
L47:
	;
	goto L23
L48:
	;
	return
L49:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	if v176 == int32(0) {
		goto L48
	} else {
		goto L50
	}
L50:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742888, 0, 4)))
	v181 = l0 + v180
	if l1 != 0 {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	v211 = int32(18742876)
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742876, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742876, 0, 4))) = v213 + int32(1)
	goto L48
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 4, 4))) = int32(0)
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742884, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 4))) = v185
	if v185 != 0 {
		goto L55
	} else {
		goto L56
	}
L53:
	;
	goto L54
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 4))) = int32(0)
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742880, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 4, 4))) = v198
	if v198 != 0 {
		goto L59
	} else {
		goto L60
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185+v180)), 4, 4))) = l0
	goto L57
L56:
	;
	goto L57
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742884, 0, 4))) = l0
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742880, 0, 4)))
	if v192 != 0 {
		goto L51
	} else {
		goto L58
	}
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742880, 0, 4))) = l0
	goto L51
L59:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742888, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198+v201)), 0, 4))) = l0
	goto L61
L60:
	;
	goto L61
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742880, 0, 4))) = l0
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742884, 0, 4)))
	if v207 != 0 {
		goto L51
	} else {
		goto L62
	}
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742884, 0, 4))) = l0
	goto L51
L63:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z17count_field_typesP13st_select_lexP15TMP_TABLE_PARAMR4ListI4ItemEb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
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
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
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
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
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
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	v5 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4))) = int32(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 8))) = int64(0)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	if v18 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v21 = v18
	v25 = v17
	goto L4
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 396, 4)))
	v29 = m.T0[v28].(func(*base.Module, int32) int32)(m, v21)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L10
	} else {
		goto L11
	}
L5:
	;
	goto L3
L6:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 4, 4)))
	if v136 != 0 {
		v21 = v136
		v25 = v135
		goto L4
	} else {
		goto L38
	}
L7:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4))) = v117 + int32(1)
	if l3 == int32(0) {
		goto L6
	} else {
		goto L37
	}
L8:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 284, 4)))
	v41 = m.T0[v40].(func(*base.Module, int32) int32)(m, v21)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L10
	} else {
		goto L13
	}
L9:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4))) = v35 + int32(1)
	goto L6
L10:
	;
	return
L11:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 112, 4)))
	v33 = m.T0[v32].(func(*base.Module, int32) int32)(m, v29)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	switch v33 {
	case 0:
		goto L9
	default:
		goto L7
	case 2:
		goto L8
	}
L13:
	;
	if v41 != 0 {
		goto L6
	} else {
		goto L14
	}
L14:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 396, 4)))
	v45 = m.T0[v44].(func(*base.Module, int32) int32)(m, v21)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L10
	} else {
		goto L16
	}
L15:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4))) = v113 + int32(1)
	goto L6
L16:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 136, 4)))
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 140, 1))))
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 141, 1))))
	if v49 != v50 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v52 = v47
	goto L19
L18:
	;
	v52 = int32(0)
	goto L19
L19:
	;
	if l0 != v52 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v55 = v52
	goto L22
L21:
	;
	v55 = int32(0)
	goto L22
L22:
	;
	if v55 != 0 {
		goto L15
	} else {
		goto L23
	}
L23:
	;
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 144, 1))))
	if v56 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4))) = int32(0)
	goto L26
L25:
	;
	goto L26
L26:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4))) = v61 + int32(1)
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 96, 4)))
	if v65 == int32(0) {
		goto L15
	} else {
		goto L27
	}
L27:
	;
	v68 = int32(0)
	v72 = v68
	v77 = v68
	goto L28
L28:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 84, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78+v72)), 0, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 396, 4)))
	v83 = m.T0[v82].(func(*base.Module, int32) int32)(m, v80)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L10
	} else {
		goto L31
	}
L29:
	;
	goto L15
L30:
	;
	v102 = v77 + int32(1)
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 96, 4)))
	if base.Ui32(v102) < base.Ui32(v103) {
		v72 = v72 + int32(4)
		v77 = v102
		goto L28
	} else {
		goto L36
	}
L31:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 112, 4)))
	v87 = m.T0[v86].(func(*base.Module, int32) int32)(m, v83)
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L10
	} else {
		goto L32
	}
L32:
	;
	if v87 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4))) = v91 + int32(1)
	goto L30
L34:
	;
	goto L35
L35:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4))) = v95 + int32(1)
	goto L30
L36:
	;
	goto L29
L37:
	;
	v123 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 70, 2))))
	v125 = v123 & int32(65527)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 70, 2))) = uint16(v125)
	goto L6
L38:
	;
	goto L5
}
func F__Z17dict_load_indexesP5mtr_tP12dict_table_tbP16mem_block_info_t17dict_err_ignore_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int64
	_ = v10
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v35, v35__h uint64
	_, _ = v35, v35__h
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v96 int64
	_ = v96
	var v97 int64
	_ = v97
	var v99 int64
	_ = v99
	var v101 int64
	_ = v101
	var v104 int64
	_ = v104
	var v106 int64
	_ = v106
	var v108 int64
	_ = v108
	var v110 int64
	_ = v110
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v198 int32
	_ = v198
	var v213 int32
	_ = v213
	var v225 int32
	_ = v225
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v314 int32
	_ = v314
	var v321 int32
	_ = v321
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v331 int32
	_ = v331
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v369 int32
	_ = v369
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v396 int32
	_ = v396
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v426 int64
	_ = v426
	var v430 int32
	_ = v430
	var v432 int32
	_ = v432
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v451 int32
	_ = v451
	var v463 int64
	_ = v463
	var v464 int32
	_ = v464
	var v469 int32
	_ = v469
	var v471 int64
	_ = v471
	var v474 int32
	_ = v474
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v484 int32
	_ = v484
	var v487 int32
	_ = v487
	var v500 int32
	_ = v500
	var v503 int32
	_ = v503
	var v505 int32
	_ = v505
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v522 int64
	_ = v522
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v528 int32
	_ = v528
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v535 int32
	_ = v535
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v546 int32
	_ = v546
	var v549 int32
	_ = v549
	var v556 int32
	_ = v556
	var v559 int32
	_ = v559
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v567 int32
	_ = v567
	var v572 int32
	_ = v572
	var v573 int32
	_ = v573
	var v574 int32
	_ = v574
	var v576 int32
	_ = v576
	var v582 int32
	_ = v582
	var v585 int32
	_ = v585
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v597 int32
	_ = v597
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v620 int32
	_ = v620
	var v621 int32
	_ = v621
	var v626 int32
	_ = v626
	var v627 int32
	_ = v627
	var v628 int32
	_ = v628
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v637 int32
	_ = v637
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v642 int32
	_ = v642
	var v643 int64
	_ = v643
	var v647 int32
	_ = v647
	var v649 int32
	_ = v649
	var v652 int32
	_ = v652
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v667 int32
	_ = v667
	var v668 int32
	_ = v668
	var v669 int32
	_ = v669
	var v672 int32
	_ = v672
	var v673 int32
	_ = v673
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
	var v687 int32
	_ = v687
	var v689 int32
	_ = v689
	var v690 int64
	_ = v690
	var v694 int32
	_ = v694
	var v700 int32
	_ = v700
	var v705 int32
	_ = v705
	var v709 int32
	_ = v709
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v721 int32
	_ = v721
	var v722 int32
	_ = v722
	var v723 int32
	_ = v723
	var v726 int32
	_ = v726
	var v727 int32
	_ = v727
	var v732 int32
	_ = v732
	var v733 int32
	_ = v733
	var v734 int32
	_ = v734
	var v735 int32
	_ = v735
	var v740 int32
	_ = v740
	var v741 int32
	_ = v741
	var v743 int32
	_ = v743
	var v744 int64
	_ = v744
	var v748 int32
	_ = v748
	var v750 int64
	_ = v750
	var v754 int32
	_ = v754
	var v757 int32
	_ = v757
	var v760 int32
	_ = v760
	var v761 int32
	_ = v761
	var v769 int32
	_ = v769
	var v770 int32
	_ = v770
	var v773 int32
	_ = v773
	var v774 int32
	_ = v774
	var v777 int32
	_ = v777
	var v784 int32
	_ = v784
	var v785 int32
	_ = v785
	var v787 int64
	_ = v787
	var v790, v790__h uint64
	_, _ = v790, v790__h
	var v793 int32
	_ = v793
	var v795 int64
	_ = v795
	var v812 int32
	_ = v812
	var v814 int32
	_ = v814
	var v815 int32
	_ = v815
	var v827 int64
	_ = v827
	var v832 int64
	_ = v832
	var v834 int64
	_ = v834
	var v836 int64
	_ = v836
	var v839 int64
	_ = v839
	var v841 int64
	_ = v841
	var v843 int64
	_ = v843
	var v845 int64
	_ = v845
	var v885 int32
	_ = v885
	var v889 int32
	_ = v889
	var v890 int32
	_ = v890
	var v894 int32
	_ = v894
	var v895 int32
	_ = v895
	var v896 int32
	_ = v896
	var v898 int32
	_ = v898
	var v899 int32
	_ = v899
	var v900 int32
	_ = v900
	var v903 int32
	_ = v903
	var v906 int32
	_ = v906
	var v907 int32
	_ = v907
	var v911 int32
	_ = v911
	var v914 int32
	_ = v914
	var v918 int32
	_ = v918
	var v921 int32
	_ = v921
	var v925 int32
	_ = v925
	var v930 int32
	_ = v930
	var v945 int32
	_ = v945
	var v957 int32
	_ = v957
	var v970 int32
	_ = v970
	var v971 int32
	_ = v971
	var v972 int32
	_ = v972
	var v974 int32
	_ = v974
	var v982 int32
	_ = v982
	var v983 int32
	_ = v983
	var v984 int32
	_ = v984
	var v990 int32
	_ = v990
	var v991 int32
	_ = v991
	var v992 int32
	_ = v992
	var v993 int32
	_ = v993
	var v997 int32
	_ = v997
	var v998 int32
	_ = v998
	var v1004 int32
	_ = v1004
	var v1008 int32
	_ = v1008
	var v1010 int32
	_ = v1010
	var v1011 int32
	_ = v1011
	var v1021 int32
	_ = v1021
	var v1022 int32
	_ = v1022
	var v1026 int32
	_ = v1026
	var v1027 int32
	_ = v1027
	var v1043 int32
	_ = v1043
	var v1068 int32
	_ = v1068
	var v1073 int32
	_ = v1073
	var v1074 int32
	_ = v1074
	var v1076 int32
	_ = v1076
	var v1077 int32
	_ = v1077
	var v1079 int32
	_ = v1079
	var v1090 int32
	_ = v1090
	var v1093 int32
	_ = v1093
	var v1094 int32
	_ = v1094
	var v1095 int32
	_ = v1095
	var v1103 int32
	_ = v1103
	var v1104 int32
	_ = v1104
	var v1106 int32
	_ = v1106
	var v1116 int32
	_ = v1116
	var v1117 int32
	_ = v1117
	var v1120 int32
	_ = v1120
	var v1121 int32
	_ = v1121
	var v1126 int32
	_ = v1126
	var v1127 int32
	_ = v1127
	var v1130 int32
	_ = v1130
	var v1131 int32
	_ = v1131
	var v1136 int32
	_ = v1136
	var v1137 int32
	_ = v1137
	var v1138 int32
	_ = v1138
	var v1141 int32
	_ = v1141
	var v1142 int32
	_ = v1142
	var v1143 int32
	_ = v1143
	var v1145 int32
	_ = v1145
	var v1146 int64
	_ = v1146
	var v1150 int32
	_ = v1150
	var v1155 int32
	_ = v1155
	var v1156 int32
	_ = v1156
	var v1163 int32
	_ = v1163
	var v1167 int32
	_ = v1167
	var v1184 int32
	_ = v1184
	var v1190 int32
	_ = v1190
	var v1191 int32
	_ = v1191
	var v1192 int32
	_ = v1192
	var v1198 int32
	_ = v1198
	var v1199 int32
	_ = v1199
	var v1201 int32
	_ = v1201
	var v1204 int32
	_ = v1204
	var v1205 int32
	_ = v1205
	var v1209 int32
	_ = v1209
	var v1210 int32
	_ = v1210
	var v1216 int32
	_ = v1216
	var v1220 int32
	_ = v1220
	var v1221 int32
	_ = v1221
	var v1231 int32
	_ = v1231
	var v1232 int32
	_ = v1232
	var v1236 int32
	_ = v1236
	var v1237 int32
	_ = v1237
	var v1250 int32
	_ = v1250
	var v1252 int32
	_ = v1252
	var v1253 int32
	_ = v1253
	var v1255 int32
	_ = v1255
	var v1259 int32
	_ = v1259
	var v1276 int32
	_ = v1276
	var v1277 int32
	_ = v1277
	var v1307 int32
	_ = v1307
	var v1309 int32
	_ = v1309
	var v1312 int32
	_ = v1312
	var v1313 int32
	_ = v1313
	var v1315 int32
	_ = v1315
	var v1316 int32
	_ = v1316
	var v1323 int32
	_ = v1323
	var v1357 int32
	_ = v1357
	var v1377 int32
	_ = v1377
	var v1379 int32
	_ = v1379
	var v1381 int32
	_ = v1381
	var v1383 int32
	_ = v1383
	var v1385 int32
	_ = v1385
	var v1390 int32
	_ = v1390
	var v1392 int32
	_ = v1392
	var v1394 int32
	_ = v1394
	var v1395 int32
	_ = v1395
	var v1398 int32
	_ = v1398
	var v1399 int32
	_ = v1399
	var v1401 int32
	_ = v1401
	var v1403 int32
	_ = v1403
	var v1404 int32
	_ = v1404
	var v1408 int32
	_ = v1408
	var v1409 int32
	_ = v1409
	var v1414 int32
	_ = v1414
	var v1415 int32
	_ = v1415
	var v1417 int32
	_ = v1417
	var v1420 int32
	_ = v1420
	var v1451 int32
	_ = v1451
	var v1452 int32
	_ = v1452
	var v1459 int32
	_ = v1459
	var v1460 int32
	_ = v1460
	var v1480 int32
	_ = v1480
	var v1486 int32
	_ = v1486
	var v1487 int32
	_ = v1487
	var v1488 int32
	_ = v1488
	var v1494 int32
	_ = v1494
	var v1495 int32
	_ = v1495
	var v1497 int32
	_ = v1497
	var v1498 int32
	_ = v1498
	var v1501 int32
	_ = v1501
	var v1505 int32
	_ = v1505
	var v1506 int32
	_ = v1506
	var v1512 int32
	_ = v1512
	var v1516 int32
	_ = v1516
	var v1517 int32
	_ = v1517
	var v1527 int32
	_ = v1527
	var v1528 int32
	_ = v1528
	var v1532 int32
	_ = v1532
	var v1533 int32
	_ = v1533
	var v1544 int32
	_ = v1544
	var v1547 int32
	_ = v1547
	var v1549 int32
	_ = v1549
	var v1550 int32
	_ = v1550
	var v1551 int32
	_ = v1551
	var v1556 int32
	_ = v1556
	var v1577 int32
	_ = v1577
	var v1598 int32
	_ = v1598
	v6 = int32(0)
	v10 = int64(0)
	v27 = m.G0
	v29 = v27 - int32(480)
	m.G0 = v29
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 248, 4))) = v6
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 240, 8))) = v10
	v35, v35__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v29, int32(224), v35, v35__h)
	base.Simd_p_v128_store(m, v29, int32(208), v35, v35__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 256, 8))) = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 264, 4))) = v6
	base.Simd_p_v128_store(m, v29, int32(272), v35, v35__h)
	base.Simd_p_v128_store(m, v29, int32(288), v35, v35__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 304, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 688, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v6
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))) = uint16(v6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v6
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 8))) = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 712, 4))) = v6
	v70 = l0 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v70
	v73 = l0 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v73
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v73
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v70
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	v79 = v77 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v79)
	goto L1
L1:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741880, 0, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 92, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 188, 4))) = int32(8)
	v86 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 184, 1))) = uint8(v86)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 176, 4))) = v86
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 170, 2))) = uint16(v86)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 166, 4))) = int32(65537)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 164, 1))) = uint8(v86)
	v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v97 = int64(56)
	v99 = int64(65280)
	v101 = int64(40)
	v104 = int64(16711680)
	v106 = int64(24)
	v108 = int64(4278190080)
	v110 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 200, 8))) = v96<<(uint(v97)%64) | v96&v99<<(uint(v101)%64) | (v96&v104<<(uint(v106)%64) | v96&v108<<(uint(v110)%64)) | (int64(base.Ui64(v96)>>(uint(v110)%64))&v108 | int64(base.Ui64(v96)>>(uint(v106)%64))&v104 | (int64(base.Ui64(v96)>>(uint(v101)%64))&v99 | int64(base.Ui64(v96)>>(uint(v97)%64))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 180, 4))) = v29 + int32(200)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 172, 4))) = v29 + int32(180)
	goto L3
L2:
	;
	v225 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 252, 4))) = v225
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 208, 4))) = v83
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 296, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 288, 8))) = int64(8589934595)
	v238 = F__ZN9btr_cur_t11search_leafEPK8dtuple_t15page_cur_mode_t14btr_latch_modeP5mtr_t(m, v29+int32(208), v29+int32(164), int32(2), v225, l0)
	mBase = m.M
	v241 = m.ExcPending
	if v241 != 0 {
		goto L13
	} else {
		goto L14
	}
L3:
	;
	v153 = int32(1)
	v157 = v86
	v158 = int32(16)
	goto L6
L5:
	;
	goto L2
L6:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(164))), 8, 4)))
	v163 = v162 + v158
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 40, 4)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164+v157)), 0, 4)))
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 4, 1))))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4)))
	v171 = v167 | v168&int32(-256)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4))) = v171
	v174 = v163 - int32(4)
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4))) = v175
	v179 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 5, 2))))
	v182 = v171&int32(-16776961) | v179<<(uint(int32(8))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4))) = v182
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 4, 4)))
	v189 = v182&int32(-117440513) | v186&int32(117440512)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4))) = v189
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4))) = v189&int32(-939524097) | v193&int32(939524096)
	v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 25, 1))))
	if v198&int32(16) == int32(0) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	goto L5
L8:
	;
	v213 = v153 - int32(1)
	if v213 != 0 {
		v153 = v213
		v157 = v157 + int32(12)
		v158 = v158 + int32(20)
		goto L6
	} else {
		goto L11
	}
L9:
	;
	if v167 != int32(14) {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4))) = v175 | int32(2048)
	goto L8
L11:
	;
	goto L7
L12:
	;
	F__ZN5mtr_t6commitEv(m, l0)
	mBase = m.M
	v1598 = m.ExcPending
	if v1598 != 0 {
		goto L13
	} else {
		goto L294
	}
L13:
	;
	return int32(0)
L14:
	;
	if v238 != 0 {
		v1577 = v238
		goto L12
	} else {
		goto L15
	}
L15:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 212, 4)))
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v242&(v244-int32(1))&int32(65531) != int32(112) {
		v307 = v242
		v308 = v244
		goto L17
	} else {
		goto L18
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 212, 4))) = int32(0)
	v1577 = int32(37)
	goto L12
L17:
	;
	v314 = l1 + int32(12)
	v321 = l4 & int32(2)
	v325 = v29 + int32(432)
	v327 = v29 + int32(416)
	v331 = l1 + int32(36)
	v338 = v307
	v339 = v308
	goto L28
L18:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 220, 4)))
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 168, 4)))
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 12, 4)))
	if v254 == int32(-1) {
		v307 = v242
		v308 = v244
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v260 = F__Z26btr_pcur_move_to_next_pageP10btr_pcur_tP5mtr_tb(m, v29+int32(208), l0, int32(0))
	mBase = m.M
	v261 = m.ExcPending
	if v261 != 0 {
		goto L13
	} else {
		goto L20
	}
L20:
	;
	if v260 != 0 {
		v1577 = v260
		goto L12
	} else {
		goto L21
	}
L21:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 212, 4)))
	v263 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 256, 4))) = v263
	v267 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262-int32(2))), 0, 2))))
	v268 = int32(8)
	v274 = (v267<<(uint(v268)%32) | int32(base.Ui32(v267)>>(uint(v268)%32))) & int32(65535)
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v280 = v262 & (v263 - v278)
	v281 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 42, 1))))
	if v281 < v263 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	if v267 == int32(0) {
		goto L16
	} else {
		goto L25
	}
L23:
	;
	v291 = v274
	v292 = int32(116)
	goto L24
L24:
	;
	if base.Ui32(v291) < base.Ui32(v292) {
		goto L16
	} else {
		goto L26
	}
L25:
	;
	v291 = (v278 - int32(1)) & (v274 + v262)
	v292 = int32(112)
	goto L24
L26:
	;
	v296 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280+int32(40))), 0, 2))))
	v297 = int32(8)
	if base.Ui32((v296<<(uint(v297)%32)|int32(base.Ui32(v296)>>(uint(v297)%32)))&int32(65535)) < base.Ui32(v291) {
		goto L16
	} else {
		goto L27
	}
L27:
	;
	v305 = v291 + v280
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 212, 4))) = v305
	v307 = v305
	v308 = v278
	goto L17
L28:
	;
	v358 = int32(65535)
	v360 = (v339 + v358) & v338
	switch v360&v358 - int32(99) {
	case 0, 2:
		goto L33
	default:
		goto L34
	}
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 256, 4))) = int32(0)
	v1451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v1452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 212, 4)))
	v1459 = v1452
	v1460 = v1451
	goto L275
L31:
	;
	F__ZN2ib5errorD2Ev(m, v418)
	mBase = m.M
	v1420 = m.ExcPending
	if v1420 != 0 {
		goto L13
	} else {
		goto L273
	}
L32:
	;
	if v576&int32(2048) == int32(0) {
		v592 = v576
		goto L118
	} else {
		goto L119
	}
L33:
	;
	if v321 != 0 {
		goto L80
	} else {
		goto L81
	}
L34:
	;
	if v360&int32(65531) == int32(112) {
		goto L33
	} else {
		goto L35
	}
L35:
	;
	v369 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 160, 4))) = v369
	if l4&int32(5) == v369 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v404 = F__ZL19dict_load_index_lowPhbP16mem_block_info_tPKhP5mtr_tP12dict_table_tPP12dict_index_t(m, v29+int32(200), l2, l3, v338, l0, l1, v29+int32(160))
	mBase = m.M
	v405 = m.ExcPending
	if v405 != 0 {
		goto L13
	} else {
		goto L42
	}
L37:
	;
	v375 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338-int32(4))), 0, 2))))
	v376 = int32(9)
	if base.Ui32(int32(1)) < base.Ui32((int32(base.Ui32(v375)>>(uint(v376)%32))|v375<<(uint(int32(7))%32))&int32(1023)-v376) {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	v390 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, v338, int32(4), v29+int32(12))
	mBase = m.M
	v391 = m.ExcPending
	if v391 != 0 {
		goto L13
	} else {
		goto L39
	}
L39:
	;
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 12, 4)))
	if v392 == int32(-1) {
		goto L36
	} else {
		goto L40
	}
L40:
	;
	v396 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338+v390)), 0, 1))))
	if v396 == int32(255) {
		goto L30
	} else {
		goto L41
	}
L41:
	;
	goto L36
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 156, 4))) = v404
	if v404 == int32(8662691) {
		goto L33
	} else {
		goto L43
	}
L43:
	;
	if v404 == int32(8736586) {
		goto L30
	} else {
		goto L44
	}
L44:
	;
	if v404 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	base.MemoryFill(m, v29+int32(12), int32(0), int32(140))
	goto L48
L46:
	;
	goto L47
L47:
	;
	v432 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 29, 1))))
	if v432 == int32(255) {
		goto L57
	} else {
		goto L58
	}
L48:
	;
	goto L51
L50:
	;
	v425 = int32(m.ExcTag)
	v426 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v29
	F__ZN2ib5errorD2Ev(m, v424)
	mBase = m.M
	v430 = m.ExcPending
	if v430 != 0 {
		goto L13
	} else {
		goto L56
	}
L51:
	;
	v418 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v29+int32(12))
	mBase = m.M
	v419 = m.ExcPending
	if v419 != 0 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	v422 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v418, v29+int32(156))
	mBase = m.M
	v423 = m.ExcPending
	if v423 != 0 {
		v424 = v418
		goto L50
	} else {
		goto L55
	}
L53:
	;
	v424 = v338
	goto L50
L54:
	;
	goto L52
L55:
	;
	goto L31
L56:
	;
	{
		m.ExcTag = uint32(v425)
		m.ExcVals[0] = uint64(v426)
		m.ExcPending = 1
	}
	goto L13
L57:
	;
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 160, 4)))
	F__Z19dict_mem_index_freeP12dict_index_t(m, v435)
	mBase = m.M
	v437 = m.ExcPending
	if v437 != 0 {
		goto L13
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v438 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 16, 2))))
	v439 = int32(8)
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338+int32(18))), 0, 4)))
	v463 = base.I64_extend_i32_u(v438<<(uint(v439)%32)|int32(base.Ui32(v438)>>(uint(v439)%32)))&int64(65535)<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v451^base.I32_rotr(v451, int32(16)))&int32(-16711936))>>(uint(v439)%32))^base.I32_rotr(v451, v439))
	v464 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(38))), 0, 1))))
	if v464&v439 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	goto L30
L61:
	;
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 160, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 112, 8))) = v463
	goto L63
L62:
	;
	goto L63
L63:
	;
	v471 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 8)))
	if base.Ui64(v471) < base.Ui64(v463) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 8))) = v463
	goto L66
L65:
	;
	goto L66
L66:
	;
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 160, 4)))
	if l4 == int32(31) {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 24, 4)))
	v576 = v477
	goto L32
L68:
	;
	goto L69
L69:
	;
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 24, 4)))
	v479 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 37, 1))))
	if v479&int32(8) != 0 {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	F__Z19dict_mem_index_freeP12dict_index_t(m, v474)
	mBase = m.M
	v500 = m.ExcPending
	if v500 != 0 {
		goto L13
	} else {
		goto L78
	}
L71:
	;
	if v478&int32(64) == int32(0) {
		v576 = v478
		goto L32
	} else {
		goto L77
	}
L72:
	;
	if v478&int32(1024) != 0 {
		goto L71
	} else {
		goto L73
	}
L73:
	;
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 16, 4)))
	if v484 == int32(0) {
		v576 = v478
		goto L32
	} else {
		goto L74
	}
L74:
	;
	v487 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 49, 1))))
	if v487&int32(8) == int32(0) {
		v576 = v478
		goto L32
	} else {
		goto L75
	}
L75:
	;
	if v478&int32(64) != 0 {
		goto L70
	} else {
		goto L76
	}
L76:
	;
	v576 = v478
	goto L32
L77:
	;
	goto L70
L78:
	;
	v1577 = int32(102)
	goto L12
L79:
	;
	v573 = F__ZN2ib4warnD2Ev(m, v511)
	mBase = m.M
	v574 = m.ExcPending
	if v574 != 0 {
		goto L13
	} else {
		goto L110
	}
L80:
	;
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 340, 4)))
	if v528 == int32(0) {
		goto L90
	} else {
		goto L91
	}
L81:
	;
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 92, 4)))
	if v503 != 0 {
		goto L80
	} else {
		goto L82
	}
L82:
	;
	v505 = v29 + int32(12)
	base.MemoryFill(m, v505, int32(0), int32(140))
	v511 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v505)
	mBase = m.M
	v512 = m.ExcPending
	if v512 != 0 {
		goto L13
	} else {
		goto L83
	}
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 368, 4))) = int32(8924135)
	goto L84
L84:
	;
	v517 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v511, v29+int32(368))
	mBase = m.M
	v518 = m.ExcPending
	if v518 != 0 {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v521 = int32(m.ExcTag)
	v522 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v29
	v525 = F__ZN2ib4warnD2Ev(m, v511)
	mBase = m.M
	v526 = m.ExcPending
	if v526 != 0 {
		goto L13
	} else {
		goto L89
	}
L87:
	;
	v519 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v517, v314)
	mBase = m.M
	v520 = m.ExcPending
	if v520 != 0 {
		goto L86
	} else {
		goto L88
	}
L88:
	;
	goto L79
L89:
	;
	{
		m.ExcTag = uint32(v521)
		m.ExcVals[0] = uint64(v522)
		m.ExcPending = 1
	}
	goto L13
L90:
	;
	v556 = int32(0)
	v559 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(38))), 0, 1))))
	if v559&int32(1) == v556 {
		v1577 = v556
		goto L12
	} else {
		goto L104
	}
L91:
	;
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 92, 4)))
	if v532 != 0 {
		goto L93
	} else {
		goto L94
	}
L92:
	;
	if v546 == int32(0) {
		goto L90
	} else {
		goto L102
	}
L93:
	;
	v533 = v532
	goto L96
L94:
	;
	goto L95
L95:
	;
	v546 = int32(0)
	goto L92
L96:
	;
	v535 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 37, 1))))
	if v535&int32(16) != 0 {
		goto L98
	} else {
		goto L99
	}
L97:
	;
	goto L95
L98:
	;
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 60, 4)))
	if v540 != 0 {
		v533 = v540
		goto L96
	} else {
		goto L101
	}
L99:
	;
	v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 12, 4)))
	v539 = F_strcmp(m, v538, int32(8721105))
	mBase = m.M
	if v539 != 0 {
		goto L98
	} else {
		goto L100
	}
L100:
	;
	v546 = v533
	goto L92
L101:
	;
	goto L97
L102:
	;
	v549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 24, 1))))
	if v549&int32(128) == int32(0) {
		goto L90
	} else {
		goto L103
	}
L103:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4))) = v546
	goto L90
L104:
	;
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 340, 4)))
	v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 16, 4)))
	if v565 != 0 {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	F__Z30dict_table_get_all_fts_indexesPK12dict_table_tP11ib_vector_t(m, l1, v565)
	mBase = m.M
	v567 = m.ExcPending
	if v567 != 0 {
		goto L13
	} else {
		goto L108
	}
L106:
	;
	goto L107
L107:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760601), int32(8705806), int32(2177))
	mBase = m.M
	v572 = m.ExcPending
	if v572 != 0 {
		goto L13
	} else {
		goto L109
	}
L108:
	;
	v1577 = v556
	goto L12
L109:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L110:
	;
	v1577 = int32(37)
	goto L12
L111:
	;
	F__ZN2ib5errorD2Ev(m, v603)
	mBase = m.M
	v1414 = m.ExcPending
	if v1414 != 0 {
		goto L13
	} else {
		goto L271
	}
L112:
	;
	v1394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 160, 4)))
	v1395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1394)), 24, 4)))
	if v1395&int32(64) != 0 {
		goto L268
	} else {
		goto L269
	}
L113:
	;
	v1390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 160, 4)))
	F__Z19dict_mem_index_freeP12dict_index_t(m, v1390)
	mBase = m.M
	v1392 = m.ExcPending
	if v1392 != 0 {
		goto L13
	} else {
		goto L267
	}
L114:
	;
	if v321 != 0 {
		goto L112
	} else {
		goto L266
	}
L115:
	;
	F__ZN2ib13error_or_warnD2Ev(m, v660)
	mBase = m.M
	v1385 = m.ExcPending
	if v1385 != 0 {
		goto L13
	} else {
		goto L265
	}
L116:
	;
	if v592&int32(64) == int32(0) {
		goto L153
	} else {
		goto L154
	}
L117:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760582), int32(8705806), int32(2057))
	mBase = m.M
	v700 = m.ExcPending
	if v700 != 0 {
		goto L13
	} else {
		goto L149
	}
L118:
	;
	if v592&int32(768) != 0 {
		goto L122
	} else {
		goto L123
	}
L119:
	;
	v582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4)))
	if v582&int32(65536) != 0 {
		v592 = v576
		goto L118
	} else {
		goto L120
	}
L120:
	;
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 340, 4)))
	if v585 == int32(0) {
		goto L117
	} else {
		goto L121
	}
L121:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4))) = v582 | int32(65536)
	v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 24, 4)))
	v592 = v591
	goto L118
L122:
	;
	v597 = v29 + int32(12)
	base.MemoryFill(m, v597, int32(0), int32(140))
	v603 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v597)
	mBase = m.M
	v604 = m.ExcPending
	if v604 != 0 {
		goto L13
	} else {
		goto L125
	}
L123:
	;
	goto L124
L124:
	;
	v649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 20, 4)))
	if v649 != int32(-1) {
		goto L116
	} else {
		goto L136
	}
L125:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 368, 4))) = int32(8923265)
	goto L126
L126:
	;
	v609 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v603, v29+int32(368))
	mBase = m.M
	v610 = m.ExcPending
	if v610 != 0 {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	v642 = int32(m.ExcTag)
	v643 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v29
	F__ZN2ib5errorD2Ev(m, v603)
	mBase = m.M
	v647 = m.ExcPending
	if v647 != 0 {
		goto L13
	} else {
		goto L135
	}
L129:
	;
	v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 160, 4)))
	v612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v611)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 348, 4))) = int32(base.Ui32(v612)>>(uint(int32(6))%32)) & int32(255)
	v620 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v609, v29+int32(348))
	mBase = m.M
	v621 = m.ExcPending
	if v621 != 0 {
		goto L128
	} else {
		goto L130
	}
L130:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 368, 4))) = int32(8917587)
	v626 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v620, v29+int32(368))
	mBase = m.M
	v627 = m.ExcPending
	if v627 != 0 {
		goto L128
	} else {
		goto L131
	}
L131:
	;
	v628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 160, 4)))
	v631 = F__ZN2ib6loggerlsI9id_name_tEERS0_RKT_(m, v626, v628+int32(12))
	mBase = m.M
	v632 = m.ExcPending
	if v632 != 0 {
		goto L128
	} else {
		goto L132
	}
L132:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 368, 4))) = int32(8924826)
	v637 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v631, v29+int32(368))
	mBase = m.M
	v638 = m.ExcPending
	if v638 != 0 {
		goto L128
	} else {
		goto L133
	}
L133:
	;
	v639 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v637, v314)
	mBase = m.M
	v640 = m.ExcPending
	if v640 != 0 {
		goto L128
	} else {
		goto L134
	}
L134:
	;
	goto L111
L135:
	;
	{
		m.ExcTag = uint32(v642)
		m.ExcVals[0] = uint64(v643)
		m.ExcPending = 1
	}
	goto L13
L136:
	;
	v652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4)))
	if v652&int32(8388608)|v592&int32(2048) != 0 {
		goto L116
	} else {
		goto L137
	}
L137:
	;
	if l2|base.B2i32(l4 == int32(31)) != 0 {
		goto L114
	} else {
		goto L138
	}
L138:
	;
	v660 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v29+int32(12))
	mBase = m.M
	v661 = m.ExcPending
	if v661 != 0 {
		goto L13
	} else {
		goto L139
	}
L139:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 152, 1))) = uint8(base.B2i32(v321 == int32(0)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 368, 4))) = int32(8917717)
	goto L140
L140:
	;
	v667 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v660, v29+int32(368))
	mBase = m.M
	v668 = m.ExcPending
	if v668 != 0 {
		goto L142
	} else {
		goto L143
	}
L142:
	;
	v689 = int32(m.ExcTag)
	v690 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v29
	F__ZN2ib13error_or_warnD2Ev(m, v660)
	mBase = m.M
	v694 = m.ExcPending
	if v694 != 0 {
		goto L13
	} else {
		goto L148
	}
L143:
	;
	v669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 160, 4)))
	v672 = F__ZN2ib6loggerlsI9id_name_tEERS0_RKT_(m, v667, v669+int32(12))
	mBase = m.M
	v673 = m.ExcPending
	if v673 != 0 {
		goto L142
	} else {
		goto L144
	}
L144:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 368, 4))) = int32(8924234)
	v678 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v672, v29+int32(368))
	mBase = m.M
	v679 = m.ExcPending
	if v679 != 0 {
		goto L142
	} else {
		goto L145
	}
L145:
	;
	v680 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v678, v314)
	mBase = m.M
	v681 = m.ExcPending
	if v681 != 0 {
		goto L142
	} else {
		goto L146
	}
L146:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 368, 4))) = int32(8916254)
	v686 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v680, v29+int32(368))
	mBase = m.M
	v687 = m.ExcPending
	if v687 != 0 {
		goto L142
	} else {
		goto L147
	}
L147:
	;
	goto L115
L148:
	;
	{
		m.ExcTag = uint32(v689)
		m.ExcVals[0] = uint64(v690)
		m.ExcPending = 1
	}
	goto L13
L149:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L150:
	;
	F__ZN2ib5errorD2Ev(m, v715)
	mBase = m.M
	v1383 = m.ExcPending
	if v1383 != 0 {
		goto L13
	} else {
		goto L264
	}
L151:
	;
	F__Z19dict_mem_index_freeP12dict_index_t(m, v474)
	mBase = m.M
	v1381 = m.ExcPending
	if v1381 != 0 {
		goto L13
	} else {
		goto L263
	}
L152:
	;
	v790, v790__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v325, int32(16), v790, v790__h)
	v793 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 32, 4))) = v793
	v795 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 0, 8))) = v795
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 8, 4))) = v793
	base.Simd_p_v128_store(m, v325, v793, v790, v790__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 408, 4))) = v793
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 400, 8))) = v795
	base.Simd_p_v128_store(m, v29, int32(384), v790, v790__h)
	base.Simd_p_v128_store(m, v29, int32(368), v790, v790__h)
	v812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v814 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741884, 0, 4)))
	v815 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v814)), 92, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 344, 4))) = v793
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 338, 2))) = uint16(v793)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 334, 4))) = int32(65537)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 332, 1))) = uint8(v793)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 340, 4))) = v29 + int32(348)
	v827 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 356, 4))) = int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 352, 1))) = uint8(v793)
	v832 = int64(56)
	v834 = int64(65280)
	v836 = int64(40)
	v839 = int64(16711680)
	v841 = int64(24)
	v843 = int64(4278190080)
	v845 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 320, 8))) = v827<<(uint(v832)%64) | v827&v834<<(uint(v836)%64) | (v827&v839<<(uint(v841)%64) | v827&v843<<(uint(v845)%64)) | (int64(base.Ui64(v827)>>(uint(v845)%64))&v843 | int64(base.Ui64(v827)>>(uint(v841)%64))&v839 | (int64(base.Ui64(v827)>>(uint(v836)%64))&v834 | int64(base.Ui64(v827)>>(uint(v832)%64))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 348, 4))) = v29 + int32(320)
	goto L182
L153:
	;
	v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 92, 4)))
	if v705 == int32(0) {
		goto L156
	} else {
		goto L157
	}
L154:
	;
	goto L155
L155:
	;
	v787 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	if base.Ui64(v787) < base.Ui64(int64(10)) {
		goto L151
	} else {
		goto L180
	}
L156:
	;
	v709 = v29 + int32(12)
	base.MemoryFill(m, v709, int32(0), int32(140))
	v715 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v709)
	mBase = m.M
	v716 = m.ExcPending
	if v716 != 0 {
		goto L13
	} else {
		goto L159
	}
L157:
	;
	goto L158
L158:
	;
	v750 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	if base.Ui64(int64(9)) < base.Ui64(v750) {
		goto L152
	} else {
		goto L169
	}
L159:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 368, 4))) = int32(8917644)
	goto L160
L160:
	;
	v721 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v715, v29+int32(368))
	mBase = m.M
	v722 = m.ExcPending
	if v722 != 0 {
		goto L162
	} else {
		goto L163
	}
L162:
	;
	v743 = int32(m.ExcTag)
	v744 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v29
	F__ZN2ib5errorD2Ev(m, v715)
	mBase = m.M
	v748 = m.ExcPending
	if v748 != 0 {
		goto L13
	} else {
		goto L168
	}
L163:
	;
	v723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 160, 4)))
	v726 = F__ZN2ib6loggerlsI9id_name_tEERS0_RKT_(m, v721, v723+int32(12))
	mBase = m.M
	v727 = m.ExcPending
	if v727 != 0 {
		goto L162
	} else {
		goto L164
	}
L164:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 368, 4))) = int32(8924234)
	v732 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v726, v29+int32(368))
	mBase = m.M
	v733 = m.ExcPending
	if v733 != 0 {
		goto L162
	} else {
		goto L165
	}
L165:
	;
	v734 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v732, v314)
	mBase = m.M
	v735 = m.ExcPending
	if v735 != 0 {
		goto L162
	} else {
		goto L166
	}
L166:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 368, 4))) = int32(8916099)
	v740 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v734, v29+int32(368))
	mBase = m.M
	v741 = m.ExcPending
	if v741 != 0 {
		goto L162
	} else {
		goto L167
	}
L167:
	;
	goto L150
L168:
	;
	{
		m.ExcTag = uint32(v743)
		m.ExcVals[0] = uint64(v744)
		m.ExcPending = 1
	}
	goto L13
L169:
	;
	v754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741872, 0, 4)))
	if l1 != v754 {
		goto L152
	} else {
		goto L170
	}
L170:
	;
	v757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 12, 4)))
	v760 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v757)), 0, 1))))
	v761 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8786295, 0, 1))))
	if v761 == int32(0) {
		v784 = v760
		v785 = v761
		goto L172
	} else {
		goto L173
	}
L171:
	;
	if v785-v784 != 0 {
		goto L152
	} else {
		goto L179
	}
L172:
	;
	goto L171
L173:
	;
	if v760 != v761 {
		v784 = v760
		v785 = v761
		goto L172
	} else {
		goto L174
	}
L174:
	;
	v769 = int32(8786296)
	v770 = v757 + int32(1)
	goto L175
L175:
	;
	v773 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v770)), 0, 1))))
	v774 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v769)), 0, 1))))
	if v774 == int32(0) {
		v784 = v773
		v785 = v774
		goto L172
	} else {
		goto L177
	}
L176:
	;
	v784 = v773
	v785 = v774
	goto L172
L177:
	;
	v777 = int32(1)
	if v773 == v774 {
		v769 = v769 + v777
		v770 = v770 + v777
		goto L175
	} else {
		goto L178
	}
L178:
	;
	goto L176
L179:
	;
	goto L151
L180:
	;
	goto L152
L181:
	;
	v957 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 412, 4))) = v957
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 368, 4))) = v815
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 456, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 448, 8))) = int64(8589934595)
	v970 = F__ZN9btr_cur_t11search_leafEPK8dtuple_t15page_cur_mode_t14btr_latch_modeP5mtr_t(m, v29+int32(368), v29+int32(332), int32(2), v957, l0)
	mBase = m.M
	v971 = m.ExcPending
	if v971 != 0 {
		goto L13
	} else {
		goto L192
	}
L182:
	;
	v885 = int32(1)
	v889 = v793
	v890 = int32(16)
	goto L185
L184:
	;
	goto L181
L185:
	;
	v894 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(332))), 8, 4)))
	v895 = v894 + v890
	v896 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815)), 40, 4)))
	v898 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v896+v889)), 0, 4)))
	v899 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v898)), 4, 1))))
	v900 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v895)), 0, 4)))
	v903 = v899 | v900&int32(-256)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v895)), 0, 4))) = v903
	v906 = v895 - int32(4)
	v907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v898)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906)), 0, 4))) = v907
	v911 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v898)), 5, 2))))
	v914 = v903&int32(-16776961) | v911<<(uint(int32(8))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v895)), 0, 4))) = v914
	v918 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v898)), 4, 4)))
	v921 = v914&int32(-117440513) | v918&int32(117440512)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v895)), 0, 4))) = v921
	v925 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v898)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v895)), 0, 4))) = v921&int32(-939524097) | v925&int32(939524096)
	v930 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815)), 25, 1))))
	if v930&int32(16) == int32(0) {
		goto L187
	} else {
		goto L188
	}
L186:
	;
	goto L184
L187:
	;
	v945 = v885 - int32(1)
	if v945 != 0 {
		v885 = v945
		v889 = v889 + int32(12)
		v890 = v890 + int32(20)
		goto L185
	} else {
		goto L190
	}
L188:
	;
	if v899 != int32(14) {
		goto L187
	} else {
		goto L189
	}
L189:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906)), 0, 4))) = v907 | int32(2048)
	goto L187
L190:
	;
	goto L186
L191:
	;
	v1377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	F__ZN5mtr_t21rollback_to_savepointEmm(m, l0, v812, v1377)
	mBase = m.M
	v1379 = m.ExcPending
	if v1379 != 0 {
		goto L13
	} else {
		goto L262
	}
L192:
	;
	if v970 != 0 {
		v1357 = v970
		goto L191
	} else {
		goto L193
	}
L193:
	;
	v972 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 372, 4)))
	v974 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v972&(v974-int32(1))&int32(65531) != int32(112) {
		goto L197
	} else {
		goto L198
	}
L194:
	;
	v1357 = int32(37)
	goto L191
L195:
	;
	F__ZN2ib5errorD2Ev(m, v1116)
	mBase = m.M
	v1323 = m.ExcPending
	if v1323 != 0 {
		goto L13
	} else {
		goto L261
	}
L196:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 372, 4))) = int32(0)
	goto L194
L197:
	;
	v1043 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 32, 2))))
	if v1043&int32(1023) != 0 {
		goto L208
	} else {
		goto L209
	}
L198:
	;
	v982 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 380, 4)))
	v983 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v982)), 168, 4)))
	v984 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v983)), 12, 4)))
	if v984 == int32(-1) {
		goto L197
	} else {
		goto L199
	}
L199:
	;
	v990 = F__Z26btr_pcur_move_to_next_pageP10btr_pcur_tP5mtr_tb(m, v29+int32(368), l0, int32(0))
	mBase = m.M
	v991 = m.ExcPending
	if v991 != 0 {
		goto L13
	} else {
		goto L200
	}
L200:
	;
	if v990 != 0 {
		v1357 = v990
		goto L191
	} else {
		goto L201
	}
L201:
	;
	v992 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 372, 4)))
	v993 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 416, 4))) = v993
	v997 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v992-int32(2))), 0, 2))))
	v998 = int32(8)
	v1004 = (v997<<(uint(v998)%32) | int32(base.Ui32(v997)>>(uint(v998)%32))) & int32(65535)
	v1008 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v1010 = v992 & (v993 - v1008)
	v1011 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1010)), 42, 1))))
	if v1011 < v993 {
		goto L202
	} else {
		goto L203
	}
L202:
	;
	if v997 == int32(0) {
		goto L196
	} else {
		goto L205
	}
L203:
	;
	v1021 = v1004
	v1022 = int32(116)
	goto L204
L204:
	;
	if base.Ui32(v1021) < base.Ui32(v1022) {
		goto L196
	} else {
		goto L206
	}
L205:
	;
	v1021 = (v1008 - int32(1)) & (v1004 + v992)
	v1022 = int32(112)
	goto L204
L206:
	;
	v1026 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1010+int32(40))), 0, 2))))
	v1027 = int32(8)
	if base.Ui32((v1026<<(uint(v1027)%32)|int32(base.Ui32(v1026)>>(uint(v1027)%32)))&int32(65535)) < base.Ui32(v1021) {
		goto L196
	} else {
		goto L207
	}
L207:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 372, 4))) = v1021 + v1010
	goto L197
L208:
	;
	v1068 = int32(0)
	goto L211
L209:
	;
	goto L210
L210:
	;
	v1307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	F__ZN5mtr_t21rollback_to_savepointEmm(m, l0, v812, v1307)
	mBase = m.M
	v1309 = m.ExcPending
	if v1309 != 0 {
		goto L13
	} else {
		goto L258
	}
L211:
	;
	v1073 = int32(8662720)
	v1074 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 372, 4)))
	v1076 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v1077 = int32(65535)
	v1079 = v1074 & (v1076 + v1077)
	switch v1079&v1077 - int32(99) {
	case 0, 2:
		v1095 = v1073
		goto L213
	default:
		goto L214
	}
L212:
	;
	goto L210
L213:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 316, 4))) = v1095
	if v1095 == int32(0) {
		goto L217
	} else {
		goto L218
	}
L214:
	;
	if v1079&int32(65531) == int32(112) {
		v1095 = v1073
		goto L213
	} else {
		goto L215
	}
L215:
	;
	v1090 = int32(0)
	v1093 = F__ZL19dict_load_field_lowPhbP12dict_index_tP12dict_field_tPmS_P16mem_block_info_tP5mtr_tPKh(m, v29+int32(320), l2, v474, v1090, v1090, v1090, l3, l0, v1074)
	mBase = m.M
	v1094 = m.ExcPending
	if v1094 != 0 {
		goto L13
	} else {
		goto L216
	}
L216:
	;
	v1095 = v1093
	goto L213
L217:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 416, 4))) = int32(0)
	v1155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v1156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 372, 4)))
	v1163 = v1156
	v1167 = v1155
	goto L237
L218:
	;
	if v1095 == int32(8738534) {
		goto L217
	} else {
		goto L219
	}
L219:
	;
	if v1095 == int32(8662720) {
		goto L220
	} else {
		goto L221
	}
L220:
	;
	v1103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 16, 4)))
	v1104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1103)), 12, 4)))
	v1106 = F_strstr(m, v1104, int32(8707852))
	mBase = m.M
	if v1106 == int32(0) {
		goto L194
	} else {
		goto L223
	}
L221:
	;
	goto L222
L222:
	;
	base.MemoryFill(m, v29+int32(12), int32(0), int32(140))
	goto L224
L223:
	;
	goto L222
L224:
	;
	goto L227
L226:
	;
	v1145 = int32(m.ExcTag)
	v1146 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v29
	F__ZN2ib5errorD2Ev(m, v1143)
	mBase = m.M
	v1150 = m.ExcPending
	if v1150 != 0 {
		goto L13
	} else {
		goto L236
	}
L227:
	;
	v1116 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v29+int32(12))
	mBase = m.M
	v1117 = m.ExcPending
	if v1117 != 0 {
		goto L229
	} else {
		goto L230
	}
L228:
	;
	v1120 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v1116, v29+int32(316))
	mBase = m.M
	v1121 = m.ExcPending
	if v1121 != 0 {
		v1143 = v1116
		goto L226
	} else {
		goto L231
	}
L229:
	;
	v1143 = v1095
	goto L226
L230:
	;
	goto L228
L231:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 476, 4))) = int32(8917410)
	v1126 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v1120, v29+int32(476))
	mBase = m.M
	v1127 = m.ExcPending
	if v1127 != 0 {
		v1143 = v1116
		goto L226
	} else {
		goto L232
	}
L232:
	;
	v1130 = F__ZN2ib6loggerlsI9id_name_tEERS0_RKT_(m, v1126, v474+int32(12))
	mBase = m.M
	v1131 = m.ExcPending
	if v1131 != 0 {
		v1143 = v1116
		goto L226
	} else {
		goto L233
	}
L233:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 476, 4))) = int32(8924826)
	v1136 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v1130, v29+int32(476))
	mBase = m.M
	v1137 = m.ExcPending
	if v1137 != 0 {
		v1143 = v1116
		goto L226
	} else {
		goto L234
	}
L234:
	;
	v1138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 16, 4)))
	v1141 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v1136, v1138+int32(12))
	mBase = m.M
	v1142 = m.ExcPending
	if v1142 != 0 {
		v1143 = v1116
		goto L226
	} else {
		goto L235
	}
L235:
	;
	goto L195
L236:
	;
	{
		m.ExcTag = uint32(v1145)
		m.ExcVals[0] = uint64(v1146)
		m.ExcPending = 1
	}
	goto L13
L237:
	;
	v1184 = v1167 + int32(65535)
	if v1184&v1163&int32(65531) == int32(112) {
		goto L241
	} else {
		goto L242
	}
L238:
	;
	v1276 = v1068 + int32(1)
	v1277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 32, 4)))
	if base.Ui32(v1276) < base.Ui32(v1277&int32(1023)) {
		v1068 = v1276
		goto L211
	} else {
		goto L257
	}
L239:
	;
	goto L238
L240:
	;
	v1259 = v1252 & v1253
	switch v1259&int32(65535) - int32(99) {
	case 0, 2:
		v1163 = v1252
		v1167 = v1255
		goto L237
	default:
		goto L255
	}
L241:
	;
	v1190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 380, 4)))
	v1191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1190)), 168, 4)))
	v1192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1191)), 12, 4)))
	if v1192 == int32(-1) {
		goto L239
	} else {
		goto L244
	}
L242:
	;
	goto L243
L243:
	;
	v1205 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 416, 4))) = v1205
	v1209 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1163-int32(2))), 0, 2))))
	v1210 = int32(8)
	v1216 = (v1209<<(uint(v1210)%32) | int32(base.Ui32(v1209)>>(uint(v1210)%32))) & int32(65535)
	v1220 = v1163 & (v1205 - v1167)
	v1221 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1220)), 42, 1))))
	if v1221 < v1205 {
		goto L249
	} else {
		goto L250
	}
L244:
	;
	v1198 = F__Z26btr_pcur_move_to_next_pageP10btr_pcur_tP5mtr_tb(m, v29+int32(368), l0, int32(0))
	mBase = m.M
	v1199 = m.ExcPending
	if v1199 != 0 {
		goto L13
	} else {
		goto L245
	}
L245:
	;
	if v1198 != 0 {
		goto L239
	} else {
		goto L246
	}
L246:
	;
	v1201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v1204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 372, 4)))
	v1252 = v1204
	v1253 = v1201 + int32(65535)
	v1255 = v1201
	goto L240
L247:
	;
	v1250 = v1231 + v1220
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 372, 4))) = v1250
	v1252 = v1250
	v1253 = v1184
	v1255 = v1167
	goto L240
L248:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 372, 4))) = int32(0)
	goto L239
L249:
	;
	if v1209 == int32(0) {
		goto L248
	} else {
		goto L252
	}
L250:
	;
	v1231 = v1216
	v1232 = int32(116)
	goto L251
L251:
	;
	if base.Ui32(v1231) < base.Ui32(v1232) {
		goto L248
	} else {
		goto L253
	}
L252:
	;
	v1231 = (v1167 - int32(1)) & (v1163 + v1216)
	v1232 = int32(112)
	goto L251
L253:
	;
	v1236 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1220+int32(40))), 0, 2))))
	v1237 = int32(8)
	if base.Ui32(v1231) <= base.Ui32((v1236<<(uint(v1237)%32)|int32(base.Ui32(v1236)>>(uint(v1237)%32)))&int32(65535)) {
		goto L247
	} else {
		goto L254
	}
L254:
	;
	goto L248
L255:
	;
	if v1259&int32(65531) == int32(112) {
		v1163 = v1252
		v1167 = v1255
		goto L237
	} else {
		goto L256
	}
L256:
	;
	goto L239
L257:
	;
	goto L212
L258:
	;
	v1312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 160, 4)))
	v1313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1312)), 20, 4)))
	v1315 = F__Z23dict_index_add_to_cacheRP12dict_index_tmPK16dict_add_v_col_t(m, v29+int32(160), v1313, int32(0))
	mBase = m.M
	v1316 = m.ExcPending
	if v1316 != 0 {
		goto L13
	} else {
		goto L259
	}
L259:
	;
	if v1315 != 0 {
		v1577 = v1315
		goto L12
	} else {
		goto L260
	}
L260:
	;
	goto L30
L261:
	;
	goto L194
L262:
	;
	v1577 = v1357
	goto L12
L263:
	;
	goto L30
L264:
	;
	goto L113
L265:
	;
	goto L114
L266:
	;
	goto L113
L267:
	;
	v1577 = int32(37)
	goto L12
L268:
	;
	v1398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1394)), 16, 4)))
	v1399 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1398)), 48, 2))))
	v1401 = v1399 | int32(2048)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1398)), 48, 2))) = uint16(v1401)
	v1403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1394)), 16, 4)))
	v1404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1403)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1403)), 36, 4))) = v1404 | int32(8388608)
	v1408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1394)), 24, 4)))
	v1409 = v1408
	goto L270
L269:
	;
	v1409 = v1395
	goto L270
L270:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1394)), 24, 4))) = v1409 | int32(1024)
	goto L30
L271:
	;
	v1415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 160, 4)))
	F__Z19dict_mem_index_freeP12dict_index_t(m, v1415)
	mBase = m.M
	v1417 = m.ExcPending
	if v1417 != 0 {
		goto L13
	} else {
		goto L272
	}
L272:
	;
	v1577 = int32(45)
	goto L12
L273:
	;
	if v321 != 0 {
		goto L30
	} else {
		goto L274
	}
L274:
	;
	v1577 = int32(37)
	goto L12
L275:
	;
	v1480 = v1460 + int32(65535)
	if v1480&v1459&int32(65531) == int32(112) {
		goto L278
	} else {
		goto L279
	}
L276:
	;
	v338 = v1549
	v339 = v1550
	goto L28
L277:
	;
	v1556 = v1549 & v1551
	switch v1556&int32(65535) - int32(99) {
	case 0, 2:
		v1459 = v1549
		v1460 = v1550
		goto L275
	default:
		goto L292
	}
L278:
	;
	v1486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 220, 4)))
	v1487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1486)), 168, 4)))
	v1488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1487)), 12, 4)))
	if v1488 == int32(-1) {
		v338 = v1459
		v339 = v1460
		goto L28
	} else {
		goto L281
	}
L279:
	;
	goto L280
L280:
	;
	v1501 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 256, 4))) = v1501
	v1505 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1459-int32(2))), 0, 2))))
	v1506 = int32(8)
	v1512 = (v1505<<(uint(v1506)%32) | int32(base.Ui32(v1505)>>(uint(v1506)%32))) & int32(65535)
	v1516 = v1459 & (v1501 - v1460)
	v1517 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1516)), 42, 1))))
	if v1517 < v1501 {
		goto L286
	} else {
		goto L287
	}
L281:
	;
	v1494 = F__Z26btr_pcur_move_to_next_pageP10btr_pcur_tP5mtr_tb(m, v29+int32(208), l0, int32(0))
	mBase = m.M
	v1495 = m.ExcPending
	if v1495 != 0 {
		goto L13
	} else {
		goto L282
	}
L282:
	;
	v1497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v1498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 212, 4)))
	if v1494 != 0 {
		v338 = v1498
		v339 = v1497
		goto L28
	} else {
		goto L283
	}
L283:
	;
	v1549 = v1498
	v1550 = v1497
	v1551 = v1497 + int32(65535)
	goto L277
L284:
	;
	v1547 = v1527 + v1516
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 212, 4))) = v1547
	v1549 = v1547
	v1550 = v1460
	v1551 = v1480
	goto L277
L285:
	;
	v1544 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 212, 4))) = v1544
	v338 = v1544
	v339 = v1460
	goto L28
L286:
	;
	if v1505 == int32(0) {
		goto L285
	} else {
		goto L289
	}
L287:
	;
	v1527 = v1512
	v1528 = int32(116)
	goto L288
L288:
	;
	if base.Ui32(v1527) < base.Ui32(v1528) {
		goto L285
	} else {
		goto L290
	}
L289:
	;
	v1527 = (v1460 - int32(1)) & (v1459 + v1512)
	v1528 = int32(112)
	goto L288
L290:
	;
	v1532 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1516+int32(40))), 0, 2))))
	v1533 = int32(8)
	if base.Ui32(v1527) <= base.Ui32((v1532<<(uint(v1533)%32)|int32(base.Ui32(v1532)>>(uint(v1533)%32)))&int32(65535)) {
		goto L284
	} else {
		goto L291
	}
L291:
	;
	goto L285
L292:
	;
	if v1556&int32(65531) == int32(112) {
		v1459 = v1549
		v1460 = v1550
		goto L275
	} else {
		goto L293
	}
L293:
	;
	goto L276
L294:
	;
	m.G0 = v29 + int32(480)
	return v1577
}
func F__Z17general_log_writeP3THD19enum_server_commandPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27397812, 0, 1))))
	if v6 == int32(0) {
		return
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27466660, 0, 4)))
		if v10 == int32(0) {
			return
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398012, 0, 4)))
			if int32(base.Ui32(v14)>>(uint(l1)%32))&int32(1) == int32(0) {
				return
			} else {
				v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1905, 1))))
				if v20&int32(4) != 0 {
					return
				} else {
					F__ZN6LOGGER17general_log_writeEP3THD19enum_server_commandPKcm(m, l0, l1, l2, l3)
					mBase = m.M
					v24 = m.ExcPending
					if v24 != 0 {
						return
					} else {
						return
					}
				}
			}
		}
	}
}
func F__Z17get_binlog_headerPKcPhRyRb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v58 int64
	_ = v58
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v75 int64
	_ = v75
	var v76 int32
	_ = v76
	var v78 int64
	_ = v78
	var v85 int64
	_ = v85
	var v88 int64
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int64
	_ = v96
	var v102 int32
	_ = v102
	var v105 int64
	_ = v105
	var v108 int64
	_ = v108
	var v109 int64
	_ = v109
	var v113 int32
	_ = v113
	var v115 int64
	_ = v115
	var v116 int64
	_ = v116
	var v118 int64
	_ = v118
	var v123 int64
	_ = v123
	var v130 int64
	_ = v130
	var v131 int64
	_ = v131
	var v136 int64
	_ = v136
	var v143 int64
	_ = v143
	var v144 int64
	_ = v144
	var v149 int64
	_ = v149
	var v156 int64
	_ = v156
	var v157 int64
	_ = v157
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v164 int64
	_ = v164
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	var v222 int32
	_ = v222
	var v228 int32
	_ = v228
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v241 int32
	_ = v241
	var v246 int32
	_ = v246
	var v252 int32
	_ = v252
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v276 int32
	_ = v276
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v293 int32
	_ = v293
	var v294 int64
	_ = v294
	var v295 int32
	_ = v295
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v340 int32
	_ = v340
	var v345 int32
	_ = v345
	var v351 int32
	_ = v351
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v368 int32
	_ = v368
	var v369 int64
	_ = v369
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v381 int64
	_ = v381
	var v382 int32
	_ = v382
	var v384 int64
	_ = v384
	var v391 int64
	_ = v391
	var v394 int64
	_ = v394
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v402 int64
	_ = v402
	var v408 int32
	_ = v408
	var v411 int64
	_ = v411
	var v414 int64
	_ = v414
	var v415 int64
	_ = v415
	var v419 int32
	_ = v419
	var v421 int64
	_ = v421
	var v422 int64
	_ = v422
	var v424 int64
	_ = v424
	var v429 int64
	_ = v429
	var v436 int64
	_ = v436
	var v437 int64
	_ = v437
	var v442 int64
	_ = v442
	var v449 int64
	_ = v449
	var v450 int64
	_ = v450
	var v455 int64
	_ = v455
	var v462 int64
	_ = v462
	var v463 int64
	_ = v463
	var v465 int32
	_ = v465
	var v470 int64
	_ = v470
	var v485 int32
	_ = v485
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v494 int64
	_ = v494
	var v497 int32
	_ = v497
	v8 = m.G0
	v10 = v8 + int32(-64)
	m.G0 = v10
	v12 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v12)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(0)
	v18 = F_my_open(m, l0, int32(67108864), int32(0))
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		m.ExcPending = 0
		m.G0 = v10
		F__ZSt9terminatev(m)
		mBase = m.M
		v485 = m.ExcPending
		if v485 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v18 < int32(0) {
			v24 = m.G1
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(368))), 0, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
			if v28 != int32(44) {
				v31 = int32(-1)
			} else {
				v31 = int32(0)
			}
			v497 = v31
			m.G0 = v10 - int32(-64)
			return v497
		} else {
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739268, 0, 4)))
			v36 = F_my_pread(m, v18, l1, v33, int64(0), int32(0))
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				m.ExcPending = 0
				m.G0 = v10
				F__ZSt9terminatev(m)
				mBase = m.M
				v485 = m.ExcPending
				if v485 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v39 = F_my_close(m, v18, int32(0))
				mBase = m.M
				v40 = m.ExcPending
				if v40 != 0 {
					m.ExcPending = 0
					m.G0 = v10
					F__ZSt9terminatev(m)
					mBase = m.M
					v485 = m.ExcPending
					if v485 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if base.Ui32(int32(-3)) < base.Ui32(v36-int32(1)) {
						v497 = v36
						m.G0 = v10 - int32(-64)
						return v497
					} else {
						v45 = int32(0)
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739268, 0, 4)))
						v50 = l1 + (v47 - int32(4))
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
						v58 = base.I64_extend_i32_u(int32(-1))
						v63 = (l1 + int32(15)) & int32(-16)
						if base.Ui32(v50) < base.Ui32(v63) {
							v163 = l1
							v164 = v58
						} else {
							if l1 == v63 {
								v163 = l1
								v164 = v58
							} else {
								v66 = int32(0)
								v69 = (v66 - l1) & int32(3)
								if v69 == v66 {
									v93 = l1
									v96 = v58
								} else {
									v72 = l1
									v75 = v58
									v76 = v69
									for {
										v78 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))))
										v85 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v78^v75&int64(255))<<(uint(int32(2))%32))), 16323072, 4))))
										v88 = v85 ^ int64(base.Ui64(v75)>>(uint(int64(8))%64))
										v89 = int32(1)
										v90 = v72 + v89
										v92 = v76 - v89
										if v92 != 0 {
											v72 = v90
											v75 = v88
											v76 = v92
											continue
										} else {
											break
										}
										break
									}
									v93 = v90
									v96 = v88
								}
								if base.Ui32(int32(-4)) < base.Ui32(l1-v63) {
									v163 = v63
									v164 = v96
								} else {
									v102 = v93
									v105 = v96
									for {
										v108 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))))
										v109 = int64(255)
										v113 = int32(2)
										v115 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v108^v105&v109)<<(uint(v113)%32))), 16323072, 4))))
										v116 = int64(8)
										v118 = v115 ^ int64(base.Ui64(v105)>>(uint(v116)%64))
										v123 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+int32(1))), 0, 1))))
										v130 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v123^v118&v109)<<(uint(v113)%32))), 16323072, 4))))
										v131 = int64(base.Ui64(v118)>>(uint(v116)%64)) ^ v130
										v136 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v113)), 0, 1))))
										v143 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v136^v131&v109)<<(uint(v113)%32))), 16323072, 4))))
										v144 = int64(base.Ui64(v131)>>(uint(v116)%64)) ^ v143
										v149 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+int32(3))), 0, 1))))
										v156 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v149^v144&v109)<<(uint(v113)%32))), 16323072, 4))))
										v157 = int64(base.Ui64(v144)>>(uint(v116)%64)) ^ v156
										v159 = v102 + int32(4)
										if v159 != v63 {
											v102 = v159
											v105 = v157
											continue
										} else {
											break
										}
										break
									}
									v163 = v63
									v164 = v157
								}
							}
						}
						v167 = v50 - v163
						if int32(16) <= v167 {
							v172 = base.I32_wrap_i64(v164)
							v174 = v163
							v176 = v50 - v163
							for {
								v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174+int32(12))), 0, 4)))
								v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174+int32(8))), 0, 4)))
								v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174+int32(4))), 0, 4)))
								v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
								v188 = v187 ^ v172
								v189 = int32(6)
								v191 = int32(1020)
								v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v188)>>(uint(v189)%32))&v191)), 16325120, 4)))
								v194 = int32(255)
								v196 = int32(2)
								v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188&v194<<(uint(v196)%32))), 16324096, 4)))
								v200 = int32(14)
								v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v188)>>(uint(v200)%32))&v191)), 16326144, 4)))
								v206 = int32(22)
								v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v188)>>(uint(v206)%32))&v191)), 16323072, 4)))
								v212 = v186 ^ (v193 ^ v198 ^ v204 ^ v210)
								v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v212)>>(uint(v189)%32))&v191)), 16325120, 4)))
								v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212&v194<<(uint(v196)%32))), 16324096, 4)))
								v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v212)>>(uint(v200)%32))&v191)), 16326144, 4)))
								v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v212)>>(uint(v206)%32))&v191)), 16323072, 4)))
								v236 = v183 ^ (v217 ^ v222 ^ v228 ^ v234)
								v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v236)>>(uint(v189)%32))&v191)), 16325120, 4)))
								v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236&v194<<(uint(v196)%32))), 16324096, 4)))
								v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v236)>>(uint(v200)%32))&v191)), 16326144, 4)))
								v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v236)>>(uint(v206)%32))&v191)), 16323072, 4)))
								v260 = v180 ^ (v241 ^ v246 ^ v252 ^ v258)
								v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v260)>>(uint(v189)%32))&v191)), 16325120, 4)))
								v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260&v194<<(uint(v196)%32))), 16324096, 4)))
								v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v260)>>(uint(v200)%32))&v191)), 16326144, 4)))
								v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v260)>>(uint(v206)%32))&v191)), 16323072, 4)))
								v283 = v265 ^ v270 ^ v276 ^ v282
								v284 = int32(16)
								v285 = v174 + v284
								v287 = v176 - v284
								if int32(15) < v287 {
									v172 = v283
									v174 = v285
									v176 = v287
									continue
								} else {
									break
								}
								break
							}
							v293 = v285
							v294 = base.I64_extend_i32_u(v283)
							v295 = v287
						} else {
							v293 = v163
							v294 = v164
							v295 = v167
						}
						if int32(8) <= v295 {
							v301 = base.I32_wrap_i64(v294)
							v303 = v293
							v305 = v50 - v293
							for {
								v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303+int32(4))), 0, 4)))
								v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 4)))
								v311 = v310 ^ v301
								v312 = int32(6)
								v314 = int32(1020)
								v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v311)>>(uint(v312)%32))&v314)), 16325120, 4)))
								v317 = int32(255)
								v319 = int32(2)
								v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311&v317<<(uint(v319)%32))), 16324096, 4)))
								v323 = int32(14)
								v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v311)>>(uint(v323)%32))&v314)), 16326144, 4)))
								v329 = int32(22)
								v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v311)>>(uint(v329)%32))&v314)), 16323072, 4)))
								v335 = v309 ^ (v316 ^ v321 ^ v327 ^ v333)
								v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v335)>>(uint(v312)%32))&v314)), 16325120, 4)))
								v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335&v317<<(uint(v319)%32))), 16324096, 4)))
								v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v335)>>(uint(v323)%32))&v314)), 16326144, 4)))
								v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v335)>>(uint(v329)%32))&v314)), 16323072, 4)))
								v358 = v340 ^ v345 ^ v351 ^ v357
								v359 = int32(8)
								v360 = v303 + v359
								v362 = v305 - v359
								if int32(7) < v362 {
									v301 = v358
									v303 = v360
									v305 = v362
									continue
								} else {
									break
								}
								break
							}
							v368 = v360
							v369 = base.I64_extend_i32_u(v358)
						} else {
							v368 = v293
							v369 = v294
						}
						if v368 == v50 {
							v470 = v369
						} else {
							v375 = (v50 - v368) & int32(3)
							if v375 == int32(0) {
								v399 = v368
								v402 = v369
							} else {
								v378 = v368
								v381 = v369
								v382 = v375
								for {
									v384 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 1))))
									v391 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v384^v381&int64(255))<<(uint(int32(2))%32))), 16323072, 4))))
									v394 = v391 ^ int64(base.Ui64(v381)>>(uint(int64(8))%64))
									v395 = int32(1)
									v396 = v378 + v395
									v398 = v382 - v395
									if v398 != 0 {
										v378 = v396
										v381 = v394
										v382 = v398
										continue
									} else {
										break
									}
									break
								}
								v399 = v396
								v402 = v394
							}
							if base.Ui32(int32(-4)) < base.Ui32(v368-v50) {
								v470 = v402
							} else {
								v408 = v399
								v411 = v402
								for {
									v414 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 0, 1))))
									v415 = int64(255)
									v419 = int32(2)
									v421 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v414^v411&v415)<<(uint(v419)%32))), 16323072, 4))))
									v422 = int64(8)
									v424 = v421 ^ int64(base.Ui64(v411)>>(uint(v422)%64))
									v429 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408+int32(1))), 0, 1))))
									v436 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v429^v424&v415)<<(uint(v419)%32))), 16323072, 4))))
									v437 = int64(base.Ui64(v424)>>(uint(v422)%64)) ^ v436
									v442 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408+v419)), 0, 1))))
									v449 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v442^v437&v415)<<(uint(v419)%32))), 16323072, 4))))
									v450 = int64(base.Ui64(v437)>>(uint(v422)%64)) ^ v449
									v455 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408+int32(3))), 0, 1))))
									v462 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v455^v450&v415)<<(uint(v419)%32))), 16323072, 4))))
									v463 = int64(base.Ui64(v450)>>(uint(v422)%64)) ^ v462
									v465 = v408 + int32(4)
									if v465 != v50 {
										v408 = v465
										v411 = v463
										continue
									} else {
										break
									}
									break
								}
								v470 = v463
							}
						}
						if base.I32_wrap_i64(v470)^int32(-1) != v51 {
							v497 = v45
							m.G0 = v10 - int32(-64)
							return v497
						} else {
							F__Z30fsp_binlog_extract_header_pagePKhP18binlog_header_data(m, l1, v10)
							mBase = m.M
							v488 = m.ExcPending
							if v488 != 0 {
								return int32(0)
							} else {
								v489 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 61, 1))))
								if v489 != 0 {
									v497 = v45
								} else {
									v490 = int32(1)
									v491 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 1))))
									if v491 != 0 {
										v497 = v490
									} else {
										v492 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v492)
										v494 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v494
										v497 = v490
									}
								}
								m.G0 = v10 - int32(-64)
								return v497
							}
						}
					}
				}
			}
		}
	}
}
func F__Z17get_log_file_pathPKc(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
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
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int64
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v63 int64
	_ = v63
	v6 = m.G0
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621256, 0, 4)))
	v9 = F_strlen(m, v8)
	mBase = m.M
	v10 = F_strlen(m, l1)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
	F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE7reserveEm(m, l0, v9+v10+int32(4))
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		v44 = int32(m.ExcTag)
		v45 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v6
		v48 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
		if v48 < int32(0) {
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			if v52 == int32(0) {
			} else {
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
				if v56 == int32(0) {
				} else {
					v60 = F_malloc_usable_size(m, v52)
					mBase = m.M
					v63 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v60))
				}
			}
			F_dlfree(m, v52)
			mBase = m.M
		} else {
		}
		{
			m.ExcTag = uint32(v44)
			m.ExcVals[0] = uint64(v45)
			m.ExcPending = 1
		}
		return
	} else {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621256, 0, 4)))
		v22 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_externalEPKc(m, l0, v21)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			v44 = int32(m.ExcTag)
			v45 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v6
			v48 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
			if v48 < int32(0) {
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				if v52 == int32(0) {
				} else {
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
					if v56 == int32(0) {
					} else {
						v60 = F_malloc_usable_size(m, v52)
						mBase = m.M
						v63 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v60))
					}
				}
				F_dlfree(m, v52)
				mBase = m.M
			} else {
			}
			{
				m.ExcTag = uint32(v44)
				m.ExcVals[0] = uint64(v45)
				m.ExcPending = 1
			}
			return
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v25 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
			v27 = base.B2i32(v25 < int32(0))
			if v25 < int32(0) {
				v28 = v24
			} else {
				v28 = l0
			}
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v25 < int32(0) {
				v30 = v29
			} else {
				v30 = v25
			}
			v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+v30-int32(1))), 0, 1))))
			if v34 != int32(47) {
				F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE9push_backEc(m, l0, int32(47))
				mBase = m.M
				v39 = m.ExcPending
				if v39 != 0 {
					v44 = int32(m.ExcTag)
					v45 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v6
					v48 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
					if v48 < int32(0) {
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						if v52 == int32(0) {
						} else {
							v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
							if v56 == int32(0) {
							} else {
								v60 = F_malloc_usable_size(m, v52)
								mBase = m.M
								v63 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v60))
							}
						}
						F_dlfree(m, v52)
						mBase = m.M
					} else {
					}
					{
						m.ExcTag = uint32(v44)
						m.ExcVals[0] = uint64(v45)
						m.ExcPending = 1
					}
					return
				} else {
					v40 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEPKc(m, l0, l1)
					mBase = m.M
					v41 = m.ExcPending
					if v41 != 0 {
						v44 = int32(m.ExcTag)
						v45 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v6
						v48 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
						if v48 < int32(0) {
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							if v52 == int32(0) {
							} else {
								v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
								if v56 == int32(0) {
								} else {
									v60 = F_malloc_usable_size(m, v52)
									mBase = m.M
									v63 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v60))
								}
							}
							F_dlfree(m, v52)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v44)
							m.ExcVals[0] = uint64(v45)
							m.ExcPending = 1
						}
						return
					} else {
						return
					}
				}
			} else {
				v40 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEPKc(m, l0, l1)
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
					v44 = int32(m.ExcTag)
					v45 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v6
					v48 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
					if v48 < int32(0) {
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						if v52 == int32(0) {
						} else {
							v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
							if v56 == int32(0) {
							} else {
								v60 = F_malloc_usable_size(m, v52)
								mBase = m.M
								v63 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v60))
							}
						}
						F_dlfree(m, v52)
						mBase = m.M
					} else {
					}
					{
						m.ExcTag = uint32(v44)
						m.ExcVals[0] = uint64(v45)
						m.ExcPending = 1
					}
					return
				} else {
					return
				}
			}
		}
	}
}
func F__Z17innobase_strnxfrmPK15charset_info_stPKhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	v4 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	if l1 == v4 {
		v39 = v4
		m.G0 = v8 + int32(16)
		return v39
	} else {
		if l2 == int32(0) {
			v39 = v4
			m.G0 = v8 + int32(16)
			return v39
		} else {
			v16 = int32(2)
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4)))
			m.T0[v20].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, v8, l0, v8+int32(14), v16, v16, l1, l2, int32(64))
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return int32(0)
			} else {
				v25 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 14, 2))))
				v26 = int32(8)
				v32 = (v25<<(uint(v26)%32) | int32(base.Ui32(v25)>>(uint(v26)%32))) & int32(65535)
				if base.Ui32(int32(255)) < base.Ui32(v32) {
					v37 = int32(base.Ui32(v32) >> (uint(v26) % 32))
				} else {
					v37 = v32
				}
				v39 = v37
				m.G0 = v8 + int32(16)
				return v39
			}
		}
	}
}
func F__Z17os_file_read_funcRK9IORequestiPvymPm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int64
	_ = v28
	var v30 int64
	_ = v30
	var v32 int64
	_ = v32
	var v34 int64
	_ = v34
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int64
	_ = v45
	var v47 int64
	_ = v47
	var v49 int64
	_ = v49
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
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v86 int32
	_ = v86
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	v13 = int32(27618880)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618880, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618880, 0, 4))) = v15 + l4
	v21 = base.AtomicRmwAdd32(m, int32(0), int32(27618864), int32(1))
	v24 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569468), int32(0), 4)))))
	if v24&int32(8192) != 0 {
		v28 = int64(1)
		v30 = base.AtomicRmwAdd64(m, int32(10488), int32(27550640), v28)
		v32 = v30 + v28
		v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27561136, 0, 8)))
		if base.Ui64(v34) < base.Ui64(v32) {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27561136, 0, 8))) = v32
		} else {
		}
		v40 = F__ZL10os_file_ioRK9IORequestiPvmyP7dberr_t(m, l0, l1, l2, l4, l3, v11+int32(28))
		mBase = m.M
		v41 = m.ExcPending
		if v41 != 0 {
			m.ExcPending = 0
			m.G0 = v11
			F__ZSt9terminatev(m)
			mBase = m.M
			v99 = m.ExcPending
			if v99 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v45 = base.AtomicRmwAdd64(m, int32(10488), int32(27550640), int64(-1))
			v47 = v45 - int64(1)
			v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27561144, 0, 8)))
			if base.Ui64(v49) <= base.Ui64(v47) {
				v57 = v40
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27561144, 0, 8))) = v47
				v57 = v40
			}
			if l5 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v57
			} else {
			}
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
			if v57 == l4 {
				v102 = v60
				m.G0 = v11 + int32(32)
				return v102
			} else {
				if v60 != 0 {
					v102 = v60
					m.G0 = v11 + int32(32)
					return v102
				} else {
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					if v63 != 0 {
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
						v65 = v64
					} else {
						v65 = int32(0)
					}
					v67 = int32(0)
					v69 = F__ZL30os_file_handle_error_cond_exitPKcS0_bb(m, v65, int32(8695448), v67, v67)
					mBase = m.M
					v70 = m.ExcPending
					if v70 != 0 {
						m.ExcPending = 0
						m.G0 = v11
						F__ZSt9terminatev(m)
						mBase = m.M
						v99 = m.ExcPending
						if v99 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						if v71 != 0 {
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4)))
							v74 = v72
						} else {
							v74 = int32(8875811)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(20))), 0, 4))) = v57
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(16))), 0, 4))) = v74
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8))) = l3
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = l4
						F__Z15sql_print_errorPKcz(m, int32(8660086), v11)
						mBase = m.M
						v86 = m.ExcPending
						if v86 != 0 {
							m.ExcPending = 0
							m.G0 = v11
							F__ZSt9terminatev(m)
							mBase = m.M
							v99 = m.ExcPending
							if v99 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v102 = int32(100)
							m.G0 = v11 + int32(32)
							return v102
						}
					}
				}
			}
		}
	} else {
		v55 = F__ZL10os_file_ioRK9IORequestiPvmyP7dberr_t(m, l0, l1, l2, l4, l3, v11+int32(28))
		mBase = m.M
		v56 = m.ExcPending
		if v56 != 0 {
			m.ExcPending = 0
			m.G0 = v11
			F__ZSt9terminatev(m)
			mBase = m.M
			v99 = m.ExcPending
			if v99 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v57 = v55
			if l5 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v57
			} else {
			}
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
			if v57 == l4 {
				v102 = v60
				m.G0 = v11 + int32(32)
				return v102
			} else {
				if v60 != 0 {
					v102 = v60
					m.G0 = v11 + int32(32)
					return v102
				} else {
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					if v63 != 0 {
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
						v65 = v64
					} else {
						v65 = int32(0)
					}
					v67 = int32(0)
					v69 = F__ZL30os_file_handle_error_cond_exitPKcS0_bb(m, v65, int32(8695448), v67, v67)
					mBase = m.M
					v70 = m.ExcPending
					if v70 != 0 {
						m.ExcPending = 0
						m.G0 = v11
						F__ZSt9terminatev(m)
						mBase = m.M
						v99 = m.ExcPending
						if v99 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						if v71 != 0 {
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4)))
							v74 = v72
						} else {
							v74 = int32(8875811)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(20))), 0, 4))) = v57
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(16))), 0, 4))) = v74
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8))) = l3
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = l4
						F__Z15sql_print_errorPKcz(m, int32(8660086), v11)
						mBase = m.M
						v86 = m.ExcPending
						if v86 != 0 {
							m.ExcPending = 0
							m.G0 = v11
							F__ZSt9terminatev(m)
							mBase = m.M
							v99 = m.ExcPending
							if v99 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v102 = int32(100)
							m.G0 = v11 + int32(32)
							return v102
						}
					}
				}
			}
		}
	}
}
func F__Z17row_mysql_pad_colmPhm(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v51, v51__h uint64
	_, _ = v51, v51__h
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v110, v110__h uint64
	_, _ = v110, v110__h
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v129 int32
	_ = v129
	var v137 int32
	_ = v137
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	if l0 != int32(1) {
		switch l0 - int32(2) {
		case 0:
			if l2&int32(1) != 0 {
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8891285), int32(8704083), int32(308))
				mBase = m.M
				v150 = m.ExcPending
				if v150 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if l2 == int32(0) {
				} else {
					v27 = l1 + l2
					v29 = l1 + int32(2)
					if base.Ui32(v29) < base.Ui32(v27) {
						v31 = v27
					} else {
						v31 = v29
					}
					v32 = l1 ^ int32(-1) + v31
					if base.Ui32(v32) < base.Ui32(int32(30)) {
						v63 = l1
						v70 = v63
						for {
							v75 = int32(8192)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 2))) = uint16(v75)
							v78 = v70 + int32(2)
							if base.Ui32(v78) < base.Ui32(v27) {
								v70 = v78
								continue
							} else {
								break
							}
							break
						}
					} else {
						v35 = int32(1)
						v38 = int32(base.Ui32(v32)>>(uint(v35)%32)) + v35
						v40 = v38 & int32(-16)
						v44 = v40
						v45 = l1
						for {
							v51, v51__h = 0x2000200020002000, 0x2000200020002000
							v52 = int32(16)
							base.Simd_p_v128_store(m, v45, v52, v51, v51__h)
							base.Simd_p_v128_store(m, v45, int32(0), v51, v51__h)
							v59 = v44 - v52
							if v59 != 0 {
								v44 = v59
								v45 = v45 + int32(32)
								continue
							} else {
								break
							}
							break
						}
						if v40 == v38 {
						} else {
							v63 = l1 + v40<<(uint(v35)%32)
							v70 = v63
							for {
								v75 = int32(8192)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 2))) = uint16(v75)
								v78 = v70 + int32(2)
								if base.Ui32(v78) < base.Ui32(v27) {
									v70 = v78
									continue
								} else {
									break
								}
								break
							}
						}
					}
				}
				return
			}
		default:
			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8704083), int32(300))
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		case 2:
			if l2&int32(3) != 0 {
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8891105), int32(8704083), int32(317))
				mBase = m.M
				v155 = m.ExcPending
				if v155 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if l2 == int32(0) {
				} else {
					v86 = l1 + l2
					v88 = l1 + int32(4)
					if base.Ui32(v88) < base.Ui32(v86) {
						v90 = v86
					} else {
						v90 = v88
					}
					v91 = l1 ^ int32(-1) + v90
					if base.Ui32(v91) < base.Ui32(int32(28)) {
						v122 = l1
						v129 = v122
						for {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = int32(536870912)
							v137 = v129 + int32(4)
							if base.Ui32(v137) < base.Ui32(v86) {
								v129 = v137
								continue
							} else {
								break
							}
							break
						}
					} else {
						v94 = int32(2)
						v97 = int32(base.Ui32(v91)>>(uint(v94)%32)) + int32(1)
						v99 = v97 & int32(2147483640)
						v103 = v99
						v104 = l1
						for {
							v110, v110__h = 0x2000000020000000, 0x2000000020000000
							base.Simd_p_v128_store(m, v104, int32(16), v110, v110__h)
							base.Simd_p_v128_store(m, v104, int32(0), v110, v110__h)
							v118 = v103 - int32(8)
							if v118 != 0 {
								v103 = v118
								v104 = v104 + int32(32)
								continue
							} else {
								break
							}
							break
						}
						if v99 == v97 {
						} else {
							v122 = l1 + v99<<(uint(v94)%32)
							v129 = v122
							for {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = int32(536870912)
								v137 = v129 + int32(4)
								if base.Ui32(v137) < base.Ui32(v86) {
									v129 = v137
									continue
								} else {
									break
								}
								break
							}
						}
					}
				}
				return
			}
		}
	} else {
		if l2 == int32(0) {
			return
		} else {
			base.MemoryFill(m, l1, int32(32), l2)
			return
		}
	}
}
func F__Z17search_categoriesP3THDP5TABLEP13st_find_fieldP10SQL_SELECTP4ListI6StringEPs(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v40 int32
	_ = v40
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v78, v78__h uint64
	_, _ = v78, v78__h
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int64
	_ = v91
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v121 int64
	_ = v121
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int64
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v182 int32
	_ = v182
	var v183 int64
	_ = v183
	var v189 int32
	_ = v189
	var v197 int32
	_ = v197
	var v206 int32
	_ = v206
	var v216 int32
	_ = v216
	var v222 int32
	_ = v222
	v7 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(112)
	m.G0 = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 92, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 64, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = v7
	goto L2
L1:
	;
	goto L63
L2:
	;
	v27 = int32(0)
	v31 = F__Z16init_read_recordP11READ_RECORDP3THDP5TABLEP10SQL_SELECTP9SORT_INFOibb(m, v17+int32(8), l0, l1, l3, v27, int32(1), v27, v27)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v182 = int32(m.ExcTag)
	v183 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v17
	goto L57
L5:
	;
	if v31 != 0 {
		v206 = v7
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v40 = v7
	goto L7
L7:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
	v50 = m.T0[v49].(func(*base.Module, int32) int32)(m, v17+int32(8))
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L4
	} else {
		goto L10
	}
L9:
	;
	if v64 != 0 {
		goto L25
	} else {
		goto L26
	}
L10:
	;
	if v50 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	if l3 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	F__Z15end_read_recordP11READ_RECORD(m, v17+int32(8))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L4
	} else {
		goto L24
	}
L14:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 172, 4)))
	v57 = m.T0[v56].(func(*base.Module, int32) int32)(m, v54)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L4
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	goto L19
L17:
	;
	if v57 == int32(0) {
		goto L7
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v64 = F_alloc_root(m, v62, int32(24))
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L4
	} else {
		goto L23
	}
L22:
	;
	goto L9
L23:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L24:
	;
	v206 = v40
	goto L1
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4))) = int32(18521900)
	v78, v78__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v64, int32(4), v78, v78__h)
	v81 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 20, 2))) = uint16(v81)
	goto L27
L26:
	;
	goto L27
L27:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	if v84 != 0 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 1880, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 1880, 8))) = v91 & int64(-2147483649)
	goto L35
L29:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 32, 4)))
	v90 = v85
	goto L28
L30:
	;
	goto L31
L31:
	;
	v86 = m.G1
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(372))), 0, 4)))
	goto L32
L32:
	;
	v90 = v89
	goto L28
L33:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 1880, 8))) = v91
	if l5 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 12, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4))) = v104
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4))) = v99
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4))) = v107
	goto L33
L35:
	;
	F__ZN5Field22val_lex_string_strmakeEP11st_mem_root(m, v17+int32(104), v20, v83)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	goto L34
L37:
	;
	v120 = int32(m.ExcTag)
	v121 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v17
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 1880, 8))) = v91
	{
		m.ExcTag = uint32(v120)
		m.ExcVals[0] = uint64(v121)
		m.ExcPending = 1
	}
	goto L4
L38:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 104, 4)))
	if v99 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4))) = int32(0)
	goto L33
L40:
	;
	goto L41
L41:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 108, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 444, 4)))
	v107 = m.T0[v106].(func(*base.Module, int32) int32)(m, v20)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L37
	} else {
		goto L42
	}
L42:
	;
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 20, 1))))
	if v109 != int32(1) {
		goto L34
	} else {
		goto L43
	}
L43:
	;
	v112 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 20, 1))) = uint8(v112)
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4)))
	F_my_free(m, v114)
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L37
	} else {
		goto L44
	}
L44:
	;
	goto L36
L45:
	;
	goto L49
L46:
	;
	if v40 != 0 {
		goto L45
	} else {
		goto L47
	}
L47:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 116, 4)))
	v138 = m.T0[v137].(func(*base.Module, int32) int64)(m, v19)
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L4
	} else {
		goto L48
	}
L48:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))) = uint16(v138)
	goto L45
L49:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v143 = F_alloc_root(m, v141, int32(8))
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	v152 = v40 + int32(1)
	if v143 != 0 {
		goto L54
	} else {
		goto L55
	}
L51:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L4
	} else {
		goto L53
	}
L52:
	;
	goto L50
L53:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 4, 4))) = v64
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = int32(18586424)
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4))) = v143
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v159
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v161 + int32(1)
	v40 = v152
	goto L7
L55:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 4))) = int32(0)
	v40 = v152
	goto L7
L57:
	;
	F__Z15end_read_recordP11READ_RECORD(m, v17+int32(8))
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	{
		m.ExcTag = uint32(v182)
		m.ExcVals[0] = uint64(v183)
		m.ExcPending = 1
	}
	goto L61
L59:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	goto L58
L61:
	;
	return int32(0)
L62:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L63:
	;
	F__Z15end_read_recordP11READ_RECORD(m, v17+int32(8))
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	m.G0 = v17 + int32(112)
	return v206
L65:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v222 = m.ExcPending
	if v222 != 0 {
		goto L61
	} else {
		goto L67
	}
L66:
	;
	goto L64
L67:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z17setup_oracle_joinP3THDPP4ItemP10TABLE_LISTR10SQL_I_ListIS4_EP4ListIS4_EPS9_IS1_E(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v42 int64
	_ = v42
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v98 int32
	_ = v98
	var v108 int32
	_ = v108
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v148 int32
	_ = v148
	var v159 int32
	_ = v159
	var v170 int32
	_ = v170
	var v181 int32
	_ = v181
	var v188 int32
	_ = v188
	var v193 int32
	_ = v193
	var v213 int32
	_ = v213
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v253 int32
	_ = v253
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v273 int32
	_ = v273
	var v286 int32
	_ = v286
	var v299 int32
	_ = v299
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v368 int32
	_ = v368
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v376 int64
	_ = v376
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v384 int32
	_ = v384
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
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v417 int64
	_ = v417
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v485 int32
	_ = v485
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v516 int32
	_ = v516
	var v519 int32
	_ = v519
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v539 int32
	_ = v539
	var v541 int32
	_ = v541
	var v543 int32
	_ = v543
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v568 int32
	_ = v568
	var v571 int32
	_ = v571
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v580 int32
	_ = v580
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v591 int32
	_ = v591
	var v594 int32
	_ = v594
	var v595 int32
	_ = v595
	var v596 int64
	_ = v596
	var v600 int32
	_ = v600
	var v602 int32
	_ = v602
	var v603 int32
	_ = v603
	var v607 int32
	_ = v607
	var v608 int64
	_ = v608
	var v611 int32
	_ = v611
	var v614 int32
	_ = v614
	var v616 int32
	_ = v616
	var v618 int32
	_ = v618
	var v624 int32
	_ = v624
	var v626 int32
	_ = v626
	var v627 int32
	_ = v627
	var v628 int32
	_ = v628
	var v638 int32
	_ = v638
	var v655 int32
	_ = v655
	var v658 int32
	_ = v658
	var v660 int32
	_ = v660
	var v662 int32
	_ = v662
	var v665 int32
	_ = v665
	var v667 int32
	_ = v667
	var v669 int32
	_ = v669
	var v671 int32
	_ = v671
	var v672 int32
	_ = v672
	var v681 int32
	_ = v681
	var v684 int32
	_ = v684
	var v686 int32
	_ = v686
	var v688 int32
	_ = v688
	var v694 int32
	_ = v694
	var v719 int32
	_ = v719
	var v739 int32
	_ = v739
	var v747 int32
	_ = v747
	var v748 int32
	_ = v748
	var v749 int32
	_ = v749
	var v753 int32
	_ = v753
	var v757 int32
	_ = v757
	var v765 int32
	_ = v765
	var __phi765 int32
	_ = __phi765
	var v767 int32
	_ = v767
	var __phi767 int32
	_ = __phi767
	var v768 int32
	_ = v768
	var __phi768 int32
	_ = __phi768
	var v770 int32
	_ = v770
	var __phi770 int32
	_ = __phi770
	var v772 int32
	_ = v772
	var __phi772 int32
	_ = __phi772
	var v774 int32
	_ = v774
	var __phi774 int32
	_ = __phi774
	var v791 int32
	_ = v791
	var v809 int32
	_ = v809
	var v810 int32
	_ = v810
	var v820 int32
	_ = v820
	var v838 int32
	_ = v838
	var v839 int32
	_ = v839
	var v841 int32
	_ = v841
	var v842 int32
	_ = v842
	var v856 int32
	_ = v856
	var v860 int32
	_ = v860
	var v871 int32
	_ = v871
	var v872 int32
	_ = v872
	var v874 int32
	_ = v874
	var v905 int32
	_ = v905
	var v907 int32
	_ = v907
	var v914 int32
	_ = v914
	var v920 int32
	_ = v920
	var v922 int32
	_ = v922
	var v941 int32
	_ = v941
	var v945 int32
	_ = v945
	var v964 int32
	_ = v964
	var v965 int32
	_ = v965
	var v970 int32
	_ = v970
	var v976 int32
	_ = v976
	var v978 int32
	_ = v978
	var v990 int32
	_ = v990
	var v1003 int32
	_ = v1003
	var v1009 int32
	_ = v1009
	var v1020 int32
	_ = v1020
	var v1022 int32
	_ = v1022
	var v1048 int32
	_ = v1048
	var v1050 int32
	_ = v1050
	var v1064 int32
	_ = v1064
	var v1066 int32
	_ = v1066
	var v1072 int32
	_ = v1072
	var v1073 int32
	_ = v1073
	var v1083 int32
	_ = v1083
	var v1099 int32
	_ = v1099
	var v1102 int32
	_ = v1102
	var v1105 int32
	_ = v1105
	var v1108 int32
	_ = v1108
	var v1110 int32
	_ = v1110
	var v1111 int32
	_ = v1111
	var v1117 int32
	_ = v1117
	var v1120 int32
	_ = v1120
	var v1121 int32
	_ = v1121
	var v1124 int32
	_ = v1124
	var v1125 int32
	_ = v1125
	var v1128 int32
	_ = v1128
	var v1130 int32
	_ = v1130
	var v1132 int32
	_ = v1132
	var v1134 int32
	_ = v1134
	var v1136 int32
	_ = v1136
	var v1138 int32
	_ = v1138
	var v1140 int32
	_ = v1140
	var v1143 int32
	_ = v1143
	var v1144 int32
	_ = v1144
	var v1146 int32
	_ = v1146
	var v1148 int32
	_ = v1148
	var v1149 int32
	_ = v1149
	var v1150 int32
	_ = v1150
	var v1155 int32
	_ = v1155
	var v1158 int32
	_ = v1158
	var v1159 int32
	_ = v1159
	var v1160 int32
	_ = v1160
	var v1180 int32
	_ = v1180
	var v1182 int32
	_ = v1182
	var v1186 int32
	_ = v1186
	var v1194 int32
	_ = v1194
	var v1197 int32
	_ = v1197
	var v1221 int32
	_ = v1221
	var v1237 int32
	_ = v1237
	var v1249 int32
	_ = v1249
	var v1264 int32
	_ = v1264
	var v1268 int32
	_ = v1268
	var v1271 int32
	_ = v1271
	var v1292 int32
	_ = v1292
	var v1322 int32
	_ = v1322
	var v1323 int32
	_ = v1323
	var v1326 int32
	_ = v1326
	var v1328 int32
	_ = v1328
	var v1329 int32
	_ = v1329
	var v1335 int32
	_ = v1335
	var v1337 int32
	_ = v1337
	var v1340 int32
	_ = v1340
	var v1343 int32
	_ = v1343
	var v1344 int32
	_ = v1344
	var v1345 int32
	_ = v1345
	var v1347 int32
	_ = v1347
	var v1349 int32
	_ = v1349
	var v1351 int32
	_ = v1351
	var v1353 int32
	_ = v1353
	var v1355 int32
	_ = v1355
	var v1358 int32
	_ = v1358
	var v1361 int32
	_ = v1361
	var v1365 int32
	_ = v1365
	var v1370 int32
	_ = v1370
	var v1372 int32
	_ = v1372
	var v1375 int32
	_ = v1375
	var v1377 int32
	_ = v1377
	var v1388 int32
	_ = v1388
	var v1390 int32
	_ = v1390
	var v1395 int32
	_ = v1395
	var v1404 int32
	_ = v1404
	var v1405 int32
	_ = v1405
	var v1406 int32
	_ = v1406
	var v1407 int32
	_ = v1407
	var v1411 int32
	_ = v1411
	var v1412 int32
	_ = v1412
	var v1415 int32
	_ = v1415
	var v1418 int32
	_ = v1418
	var v1419 int32
	_ = v1419
	var v1420 int32
	_ = v1420
	var v1422 int32
	_ = v1422
	var v1423 int32
	_ = v1423
	var v1429 int32
	_ = v1429
	var v1432 int32
	_ = v1432
	var v1433 int64
	_ = v1433
	var v1435 int32
	_ = v1435
	var v1442 int32
	_ = v1442
	var v1444 int32
	_ = v1444
	var v1448 int32
	_ = v1448
	var v1457 int64
	_ = v1457
	var v1462 int64
	_ = v1462
	var v1467 int32
	_ = v1467
	var v1469 int32
	_ = v1469
	var v1471 int32
	_ = v1471
	var v1473 int32
	_ = v1473
	var v1474 int32
	_ = v1474
	var v1489 int32
	_ = v1489
	var v1492 int32
	_ = v1492
	var v1493 int32
	_ = v1493
	var v1497 int32
	_ = v1497
	var v1503 int32
	_ = v1503
	var v1505 int32
	_ = v1505
	var v1508 int32
	_ = v1508
	var v1510 int32
	_ = v1510
	var v1511 int32
	_ = v1511
	var v1517 int32
	_ = v1517
	var v1524 int32
	_ = v1524
	var v1525 int32
	_ = v1525
	var v1526 int32
	_ = v1526
	var v1528 int32
	_ = v1528
	var v1530 int32
	_ = v1530
	var v1532 int32
	_ = v1532
	var v1534 int32
	_ = v1534
	var v1536 int32
	_ = v1536
	var v1541 int32
	_ = v1541
	var v1542 int32
	_ = v1542
	var v1543 int32
	_ = v1543
	var v1545 int32
	_ = v1545
	var v1547 int32
	_ = v1547
	var v1549 int32
	_ = v1549
	var v1551 int32
	_ = v1551
	var v1553 int32
	_ = v1553
	var v1557 int32
	_ = v1557
	var v1563 int32
	_ = v1563
	var v1566 int32
	_ = v1566
	var v1567 int32
	_ = v1567
	var v1570 int32
	_ = v1570
	var v1574 int32
	_ = v1574
	var v1579 int32
	_ = v1579
	var v1582 int32
	_ = v1582
	var v1584 int32
	_ = v1584
	var v1594 int32
	_ = v1594
	var v1600 int32
	_ = v1600
	var v1603 int32
	_ = v1603
	var v1605 int32
	_ = v1605
	var v1606 int32
	_ = v1606
	var v1612 int32
	_ = v1612
	var v1618 int32
	_ = v1618
	var v1621 int32
	_ = v1621
	var v1623 int32
	_ = v1623
	var v1624 int32
	_ = v1624
	var v1630 int32
	_ = v1630
	var v1633 int32
	_ = v1633
	var v1636 int32
	_ = v1636
	var v1640 int32
	_ = v1640
	var v1646 int32
	_ = v1646
	var v1649 int32
	_ = v1649
	var v1653 int32
	_ = v1653
	var v1658 int32
	_ = v1658
	var v1661 int32
	_ = v1661
	var v1682 int32
	_ = v1682
	var v1686 int32
	_ = v1686
	var v1687 int64
	_ = v1687
	var v1692 int32
	_ = v1692
	var v1693 int32
	_ = v1693
	var v1694 int32
	_ = v1694
	var v1696 int32
	_ = v1696
	var v1698 int32
	_ = v1698
	var v1700 int32
	_ = v1700
	var v1702 int32
	_ = v1702
	var v1704 int32
	_ = v1704
	var v1733 int32
	_ = v1733
	var v1734 int32
	_ = v1734
	var v1740 int32
	_ = v1740
	var v1743 int32
	_ = v1743
	var v1744 int32
	_ = v1744
	var v1747 int32
	_ = v1747
	var v1748 int32
	_ = v1748
	var v1751 int32
	_ = v1751
	var v1753 int32
	_ = v1753
	var v1755 int32
	_ = v1755
	var v1757 int32
	_ = v1757
	var v1759 int32
	_ = v1759
	var v1761 int32
	_ = v1761
	var v1763 int32
	_ = v1763
	var v1766 int32
	_ = v1766
	var v1767 int32
	_ = v1767
	var v1770 int32
	_ = v1770
	var v1771 int32
	_ = v1771
	var v1772 int32
	_ = v1772
	var v1773 int32
	_ = v1773
	var v1776 int32
	_ = v1776
	var v1777 int32
	_ = v1777
	var v1778 int32
	_ = v1778
	var v1779 int32
	_ = v1779
	var v1782 int32
	_ = v1782
	var v1783 int32
	_ = v1783
	var v1786 int32
	_ = v1786
	var v1787 int32
	_ = v1787
	var v1795 int32
	_ = v1795
	var v1797 int32
	_ = v1797
	var v1798 int32
	_ = v1798
	var v1799 int32
	_ = v1799
	var v1801 int32
	_ = v1801
	var v1804 int32
	_ = v1804
	var v1805 int32
	_ = v1805
	var v1806 int32
	_ = v1806
	var v1807 int32
	_ = v1807
	var v1808 int32
	_ = v1808
	var v1809 int32
	_ = v1809
	var v1810 int32
	_ = v1810
	var v1811 int32
	_ = v1811
	var v1814 int32
	_ = v1814
	var v1817 int32
	_ = v1817
	var v1820 int32
	_ = v1820
	var v1822 int32
	_ = v1822
	var v1823 int32
	_ = v1823
	var v1829 int32
	_ = v1829
	var v1830 int32
	_ = v1830
	var v1831 int32
	_ = v1831
	var v1834 int32
	_ = v1834
	var v1838 int32
	_ = v1838
	var v1840 int32
	_ = v1840
	var v1843 int32
	_ = v1843
	var v1845 int32
	_ = v1845
	var v1847 int32
	_ = v1847
	var v1849 int32
	_ = v1849
	var v1850 int32
	_ = v1850
	var v1855 int32
	_ = v1855
	var v1861 int32
	_ = v1861
	var v1863 int32
	_ = v1863
	var v1864 int32
	_ = v1864
	var v1866 int32
	_ = v1866
	var v1872 int32
	_ = v1872
	var v1874 int32
	_ = v1874
	var v1875 int32
	_ = v1875
	var v1881 int32
	_ = v1881
	var v1888 int32
	_ = v1888
	var v1889 int32
	_ = v1889
	var v1890 int32
	_ = v1890
	var v1892 int32
	_ = v1892
	var v1894 int32
	_ = v1894
	var v1896 int32
	_ = v1896
	var v1898 int32
	_ = v1898
	var v1900 int32
	_ = v1900
	var v1903 int32
	_ = v1903
	var v1906 int32
	_ = v1906
	var v1914 int32
	_ = v1914
	var v1916 int32
	_ = v1916
	var v1919 int64
	_ = v1919
	var v1924 int64
	_ = v1924
	var v1929 int32
	_ = v1929
	var v1931 int64
	_ = v1931
	var v1933 int32
	_ = v1933
	var v1939 int32
	_ = v1939
	var v1941 int32
	_ = v1941
	var v1943 int32
	_ = v1943
	var v1946 int32
	_ = v1946
	var v1950 int32
	_ = v1950
	var v1962 int32
	_ = v1962
	var v1963 int32
	_ = v1963
	var v1965 int32
	_ = v1965
	var v1966 int32
	_ = v1966
	var v1967 int32
	_ = v1967
	var v1968 int32
	_ = v1968
	var v1969 int32
	_ = v1969
	var v1970 int32
	_ = v1970
	var v1975 int32
	_ = v1975
	var v1976 int64
	_ = v1976
	var v1981 int32
	_ = v1981
	var v1982 int32
	_ = v1982
	var v1983 int32
	_ = v1983
	var v1985 int32
	_ = v1985
	var v1987 int32
	_ = v1987
	var v1989 int32
	_ = v1989
	var v1991 int32
	_ = v1991
	var v1993 int32
	_ = v1993
	var v2001 int32
	_ = v2001
	var v2002 int32
	_ = v2002
	var v2003 int32
	_ = v2003
	var v2005 int32
	_ = v2005
	var v2007 int32
	_ = v2007
	var v2009 int32
	_ = v2009
	var v2011 int32
	_ = v2011
	var v2013 int32
	_ = v2013
	var v2046 int32
	_ = v2046
	var v2047 int32
	_ = v2047
	var v2048 int32
	_ = v2048
	var v2050 int32
	_ = v2050
	var v2052 int32
	_ = v2052
	var v2054 int32
	_ = v2054
	var v2056 int32
	_ = v2056
	var v2058 int32
	_ = v2058
	var v2061 int32
	_ = v2061
	var v2062 int32
	_ = v2062
	var v2063 int32
	_ = v2063
	var v2065 int32
	_ = v2065
	var v2066 int32
	_ = v2066
	var v2067 int64
	_ = v2067
	var v2069 int32
	_ = v2069
	var v2070 int32
	_ = v2070
	var v2075 int32
	_ = v2075
	var v2077 int32
	_ = v2077
	var v2078 int32
	_ = v2078
	var v2083 int32
	_ = v2083
	var v2084 int32
	_ = v2084
	var v2089 int32
	_ = v2089
	var v2093 int32
	_ = v2093
	var v2111 int32
	_ = v2111
	var v2112 int32
	_ = v2112
	var v2114 int32
	_ = v2114
	var v2115 int64
	_ = v2115
	var v2117 int32
	_ = v2117
	var v2118 int32
	_ = v2118
	var v2123 int32
	_ = v2123
	var v2125 int32
	_ = v2125
	var v2126 int32
	_ = v2126
	var v2127 int32
	_ = v2127
	var v2128 int32
	_ = v2128
	var v2164 int32
	_ = v2164
	var v2180 int32
	_ = v2180
	var v2181 int32
	_ = v2181
	var v2187 int32
	_ = v2187
	var v2193 int32
	_ = v2193
	var v2209 int32
	_ = v2209
	var v2210 int32
	_ = v2210
	var v2213 int32
	_ = v2213
	var v2214 int32
	_ = v2214
	var v2216 int32
	_ = v2216
	var v2217 int64
	_ = v2217
	var v2219 int32
	_ = v2219
	var v2220 int32
	_ = v2220
	var v2223 int32
	_ = v2223
	var v2225 int32
	_ = v2225
	var v2226 int32
	_ = v2226
	var v2228 int32
	_ = v2228
	var v2229 int32
	_ = v2229
	var v2256 int32
	_ = v2256
	var v2265 int32
	_ = v2265
	v7 = int32(0)
	v25 = m.G0
	v27 = v25 - int32(192)
	m.G0 = v27
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 71, 1))))
	if v30&int32(1) == v7 {
		v2265 = v7
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v27 + int32(192)
	return v2265
L2:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v35 == int32(0) {
		v2265 = v7
		goto L1
	} else {
		goto L3
	}
L3:
	;
	goto L4
L4:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v42 = base.I64_extend_i32_u(v35) * int64(56)
	if base.I32_wrap_i64(int64(base.Ui64(v42)>>(uint(int64(32))%64))) != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	if v50 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L6:
	;
	m.ExcPending = 0
	m.G0 = v27
	F__ZSt9terminatev(m)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L11
	} else {
		goto L12
	}
L7:
	;
	v49 = int32(-1)
	goto L9
L8:
	;
	v49 = base.I32_wrap_i64(v42) | int32(4)
	goto L9
L9:
	;
	v50 = F_alloc_root(m, v38, v49)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L6
	} else {
		goto L10
	}
L10:
	;
	goto L5
L11:
	;
	return int32(0)
L12:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L13:
	;
	goto L27
L14:
	;
	v213 = v7
	goto L13
L15:
	;
	goto L16
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4))) = v35
	v64 = v50 + int32(4)
	v65 = int32(56)
	v66 = v35 * v65
	v68 = v66 - v65
	v70 = base.I32_div_u_s(v68, v65)
	if v70&int32(1) == int32(0) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v75 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 32, 4))) = v75
	v77 = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 12, 4))) = v77
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 20, 4))) = v75
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 44, 4))) = v75
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 24, 4))) = v77
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 36, 4))) = v77
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 16, 4))) = v50 + int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 28, 4))) = v50 + int32(24)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 40, 4))) = v50 + int32(36)
	v98 = v50 + int32(60)
	goto L19
L18:
	;
	v98 = v64
	goto L19
L19:
	;
	if base.Ui32(v68) < base.Ui32(int32(56)) {
		v213 = v64
		goto L13
	} else {
		goto L20
	}
L20:
	;
	v108 = v98
	goto L21
L21:
	;
	v128 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+int32(28))), 0, 4))) = v128
	v133 = v108 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+int32(12))), 0, 4))) = v133
	v135 = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4))) = v135
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+int32(16))), 0, 4))) = v128
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+int32(40))), 0, 4))) = v128
	v148 = v108 + int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+int32(24))), 0, 4))) = v148
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4))) = v135
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+int32(72))), 0, 4))) = v128
	v159 = v108 + int32(32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+int32(36))), 0, 4))) = v159
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4))) = v135
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+int32(84))), 0, 4))) = v128
	v170 = v108 - int32(-64)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+int32(68))), 0, 4))) = v170
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 4))) = v135
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+int32(96))), 0, 4))) = v128
	v181 = v108 + int32(76)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+int32(80))), 0, 4))) = v181
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 4))) = v135
	v188 = v108 + int32(88)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+int32(92))), 0, 4))) = v188
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4))) = v135
	v193 = v108 + int32(112)
	if v193 != v66+v64 {
		v108 = v193
		goto L21
	} else {
		goto L23
	}
L22:
	;
	v213 = v64
	goto L13
L23:
	;
	goto L22
L24:
	;
	v2046 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1733)), 24, 4)))
	if v2046 != 0 {
		goto L426
	} else {
		goto L427
	}
L25:
	;
	v2265 = int32(1)
	goto L1
L26:
	;
	v1733 = v27 + int32(76)
	v1734 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1733)), 4, 4))) = int32(16782440)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1733)), 0, 4))) = l0
	v1740 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v1740 == int32(5) {
		v1763 = v1734
		goto L349
	} else {
		goto L350
	}
L27:
	;
	if l2 != 0 {
		goto L33
	} else {
		goto L34
	}
L29:
	;
	v1686 = int32(m.ExcTag)
	v1687 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v27
	v1692 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1682)), 24, 4)))
	if v1692 != 0 {
		goto L345
	} else {
		goto L346
	}
L30:
	;
	if v1328 != 0 {
		goto L260
	} else {
		goto L261
	}
L31:
	;
	v1343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1110)), 24, 4)))
	if v1343 != 0 {
		goto L257
	} else {
		goto L258
	}
L32:
	;
	goto L252
L33:
	;
	v222 = l2
	v226 = v213
	v228 = int32(0)
	goto L36
L34:
	;
	goto L35
L35:
	;
	goto L44
L36:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 568, 4)))
	if v244 != 0 {
		goto L32
	} else {
		goto L38
	}
L37:
	;
	goto L35
L38:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 600, 4)))
	if v245 != 0 {
		goto L32
	} else {
		goto L39
	}
L39:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 120, 4)))
	if v246 != 0 {
		goto L32
	} else {
		goto L40
	}
L40:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 604, 4)))
	if v247 != 0 {
		goto L32
	} else {
		goto L41
	}
L41:
	;
	v248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 577, 1))))
	if v248 != 0 {
		goto L32
	} else {
		goto L42
	}
L42:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 8))) = int64(0)
	v253 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226+int32(16))), 0, 4))) = v253
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226+int32(28))), 0, 4))) = v253
	v262 = v226 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226+int32(12))), 0, 4))) = v262
	v264 = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 4))) = v264
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226+int32(40))), 0, 4))) = v253
	v273 = v226 + int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226+int32(24))), 0, 4))) = v273
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 4))) = v264
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226+int32(48))), 0, 4))) = v228
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226+int32(44))), 0, 4))) = v222
	v286 = v226 + int32(32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226+int32(36))), 0, 4))) = v286
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 4))) = v264
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 104, 4))) = v228
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226+int32(52))), 0, 2))) = uint16(v253)
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4)))
	if v299 != 0 {
		v222 = v299
		v226 = v226 + int32(56)
		v228 = v228 + int32(1)
		goto L36
	} else {
		goto L43
	}
L43:
	;
	goto L37
L44:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 4)))
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 32, 4)))
	v327 = m.T0[v326].(func(*base.Module, int32) int32)(m, v324)
	mBase = m.M
	v328 = m.ExcPending
	if v328 != 0 {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	if v327 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L46:
	;
	v1682 = v7
	goto L29
L47:
	;
	goto L45
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 180, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 188, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 184, 4))) = v27 + int32(180)
	v485 = v7
	goto L88
L49:
	;
	v407 = int32(1)
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v409 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 71, 1))))
	if v409&v407 == int32(0) {
		goto L48
	} else {
		goto L78
	}
L50:
	;
	goto L51
L51:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 0, 4)))
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 872, 4)))
	v333 = m.T0[v332].(func(*base.Module, int32) int32)(m, v327)
	mBase = m.M
	v334 = m.ExcPending
	if v334 != 0 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	if v333 != int32(12) {
		goto L49
	} else {
		goto L55
	}
L53:
	;
	v1682 = v7
	goto L29
L54:
	;
	goto L52
L55:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 132, 4)))
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 4, 4)))
	if v339 == int32(0) {
		goto L48
	} else {
		goto L56
	}
L56:
	;
	v343 = v337 + int32(132)
	v346 = v343
	v350 = v339
	v352 = v338
	goto L57
L57:
	;
	v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 71, 1))))
	if v368&int32(1) == int32(0) {
		goto L60
	} else {
		goto L61
	}
L58:
	;
	goto L48
L59:
	;
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 4, 4)))
	if v405 != 0 {
		v346 = v401
		v350 = v405
		v352 = v402
		goto L57
	} else {
		goto L77
	}
L60:
	;
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 4)))
	v401 = v352
	v402 = v373
	goto L59
L61:
	;
	goto L62
L62:
	;
	goto L63
L63:
	;
	v374 = F__ZL27ora_join_process_expressionP3THDP4ItemP9table_posj(m, l0, v350, v213)
	mBase = m.M
	v375 = m.ExcPending
	if v375 != 0 {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	if v374 != 0 {
		goto L25
	} else {
		goto L67
	}
L65:
	;
	v1682 = v7
	goto L29
L66:
	;
	goto L64
L67:
	;
	v376 = int64(4294967864)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 76, 8))) = v376
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 0, 4)))
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 408, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 56, 8))) = v376
	goto L68
L68:
	;
	v384 = int32(0)
	v386 = m.T0[v379].(func(*base.Module, int32, int32, int32, int32) int32)(m, v350, v27+int32(56), v384, v384)
	mBase = m.M
	v387 = m.ExcPending
	if v387 != 0 {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4)))
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 4)))
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 140, 4)))
	v392 = v390 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 140, 4))) = v392
	if v392 != 0 {
		goto L73
	} else {
		goto L74
	}
L70:
	;
	v1682 = v7
	goto L29
L71:
	;
	goto L69
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = v389
	v401 = v346
	v402 = v389
	goto L59
L73:
	;
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 136, 4)))
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4)))
	if v394 != v395 {
		goto L72
	} else {
		goto L76
	}
L74:
	;
	v397 = v343
	goto L75
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 136, 4))) = v397
	goto L72
L76:
	;
	v397 = v346
	goto L75
L77:
	;
	goto L58
L78:
	;
	goto L79
L79:
	;
	v414 = F__ZL27ora_join_process_expressionP3THDP4ItemP9table_posj(m, l0, v408, v213)
	mBase = m.M
	v415 = m.ExcPending
	if v415 != 0 {
		goto L81
	} else {
		goto L82
	}
L80:
	;
	if v414 != 0 {
		v2265 = v407
		goto L1
	} else {
		goto L83
	}
L81:
	;
	v1682 = v7
	goto L29
L82:
	;
	goto L80
L83:
	;
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v417 = int64(4294967864)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 76, 8))) = v417
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 4)))
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 408, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 48, 8))) = v417
	goto L84
L84:
	;
	v425 = int32(0)
	v427 = m.T0[v420].(func(*base.Module, int32, int32, int32, int32) int32)(m, v416, v27+int32(48), v425, v425)
	mBase = m.M
	v428 = m.ExcPending
	if v428 != 0 {
		goto L86
	} else {
		goto L87
	}
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
	goto L48
L86:
	;
	v1682 = v7
	goto L29
L87:
	;
	goto L85
L88:
	;
	v492 = v213 + v485*int32(56)
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 40, 4)))
	if v493 == int32(0) {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	v907 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 68, 4))) = v907
	v914 = v907
	v920 = v907
	v922 = v907
	goto L181
L90:
	;
	v719 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 16, 4)))
	if base.Ui32(v719) < base.Ui32(int32(2)) {
		goto L148
	} else {
		goto L149
	}
L91:
	;
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 28, 4)))
	if v496 != 0 {
		goto L90
	} else {
		goto L92
	}
L92:
	;
	v497 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 92, 4))) = v497
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4))) = v27 + int32(98)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 76, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 96, 2))) = uint16(v497)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 84, 8))) = int64(343597383680)
	v507 = v492 + int32(32)
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 0, 4)))
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 4, 4)))
	if v509 != 0 {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v516 = v509
	v519 = v508
	goto L96
L94:
	;
	v638 = v508
	goto L95
L95:
	;
	if v638 == int32(18586424) {
		goto L134
	} else {
		goto L135
	}
L96:
	;
	v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	goto L98
L97:
	;
	v628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 0, 4)))
	v638 = v628
	goto L95
L98:
	;
	v536 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 96, 1))))
	if v536 == int32(1) {
		goto L101
	} else {
		goto L102
	}
L99:
	;
	v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 0, 4)))
	v627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v626)), 4, 4)))
	if v627 != 0 {
		v516 = v627
		v519 = v626
		goto L96
	} else {
		goto L133
	}
L100:
	;
	v607 = int32(m.ExcTag)
	v608 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v27
	v611 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 96, 1))))
	if v611 == int32(1) {
		goto L122
	} else {
		goto L123
	}
L101:
	;
	v539 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 96, 1))) = uint8(v539)
	v541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4)))
	F_my_free(m, v541)
	mBase = m.M
	v543 = m.ExcPending
	if v543 != 0 {
		goto L100
	} else {
		goto L104
	}
L102:
	;
	goto L103
L103:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 84, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4))) = int32(8953159)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 76, 4))) = v535
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 0, 4)))
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 296, 4)))
	m.T0[v553].(func(*base.Module, int32, int32, int32))(m, v516, v27+int32(76), int32(0))
	mBase = m.M
	v555 = m.ExcPending
	if v555 != 0 {
		goto L100
	} else {
		goto L105
	}
L104:
	;
	goto L103
L105:
	;
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 12, 4)))
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 948, 4)))
	v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4)))
	if v559 == int32(0) {
		goto L107
	} else {
		goto L108
	}
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 32, 4))) = v583
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(4237), v558, v27+int32(32))
	mBase = m.M
	v591 = m.ExcPending
	if v591 != 0 {
		goto L100
	} else {
		goto L120
	}
L107:
	;
	v583 = int32(8953159)
	goto L106
L108:
	;
	goto L109
L109:
	;
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 84, 4)))
	v564 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 96, 1))))
	if v564 == int32(0) {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v568 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559+v563)), 0, 1))))
	if v568 == int32(0) {
		v583 = v559
		goto L106
	} else {
		goto L113
	}
L111:
	;
	goto L112
L112:
	;
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 88, 4)))
	if base.Ui32(v571) <= base.Ui32(v563) {
		goto L115
	} else {
		goto L116
	}
L113:
	;
	goto L112
L114:
	;
	v582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4)))
	v583 = v582
	goto L106
L115:
	;
	v575 = F__ZN13Binary_string11realloc_rawEm(m, v27+int32(80), v563+int32(1))
	mBase = m.M
	v576 = m.ExcPending
	if v576 != 0 {
		goto L100
	} else {
		goto L118
	}
L116:
	;
	v578 = v559
	goto L117
L117:
	;
	v580 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578+v563)), 0, 1))) = uint8(v580)
	goto L114
L118:
	;
	if v575 != 0 {
		goto L114
	} else {
		goto L119
	}
L119:
	;
	v577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4)))
	v578 = v577
	goto L117
L120:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 68, 8))) = int64(4294967864)
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 0, 4)))
	v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 408, 4)))
	v596 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 68, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 8))) = v596
	v600 = int32(0)
	v602 = m.T0[v595].(func(*base.Module, int32, int32, int32, int32) int32)(m, v516, v27+int32(24), v600, v600)
	mBase = m.M
	v603 = m.ExcPending
	if v603 != 0 {
		goto L100
	} else {
		goto L121
	}
L121:
	;
	goto L99
L122:
	;
	v614 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 96, 1))) = uint8(v614)
	goto L125
L123:
	;
	goto L124
L124:
	;
	goto L130
L125:
	;
	v616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4)))
	F_my_free(m, v616)
	mBase = m.M
	v618 = m.ExcPending
	if v618 != 0 {
		goto L127
	} else {
		goto L128
	}
L126:
	;
	goto L124
L127:
	;
	m.ExcPending = 0
	m.G0 = v27
	F__ZSt9terminatev(m)
	mBase = m.M
	v624 = m.ExcPending
	if v624 != 0 {
		v1682 = v7
		goto L29
	} else {
		goto L129
	}
L128:
	;
	goto L126
L129:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L130:
	;
	{
		m.ExcTag = uint32(v607)
		m.ExcVals[0] = uint64(v608)
		m.ExcPending = 1
	}
	goto L132
L132:
	;
	v1682 = v7
	goto L29
L133:
	;
	goto L97
L134:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 36, 4))) = v507
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 32, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 40, 4))) = int32(0)
	v681 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 96, 1))))
	if v681 != int32(1) {
		goto L90
	} else {
		goto L142
	}
L135:
	;
	v655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 180, 4)))
	if v655 == int32(18586424) {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	v658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 188, 4))) = v658
	v660 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 180, 4))) = v660
	v662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 36, 4)))
	if v658 != 0 {
		goto L139
	} else {
		goto L140
	}
L137:
	;
	goto L138
L138:
	;
	v667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 184, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 0, 4))) = v638
	v669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 184, 4))) = v669
	v671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 188, 4)))
	v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 188, 4))) = v671 + v672
	goto L134
L139:
	;
	v665 = v662
	goto L141
L140:
	;
	v665 = v27 + int32(180)
	goto L141
L141:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 184, 4))) = v665
	goto L134
L142:
	;
	v684 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 96, 1))) = uint8(v684)
	goto L143
L143:
	;
	v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4)))
	F_my_free(m, v686)
	mBase = m.M
	v688 = m.ExcPending
	if v688 != 0 {
		goto L145
	} else {
		goto L146
	}
L144:
	;
	goto L90
L145:
	;
	m.ExcPending = 0
	m.G0 = v27
	F__ZSt9terminatev(m)
	mBase = m.M
	v694 = m.ExcPending
	if v694 != 0 {
		v1682 = v7
		goto L29
	} else {
		goto L147
	}
L146:
	;
	goto L144
L147:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L148:
	;
	v905 = v485 + int32(1)
	if v905 != v35 {
		v485 = v905
		goto L88
	} else {
		goto L180
	}
L149:
	;
	v739 = int32(0)
	goto L150
L150:
	;
	v747 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 8, 4)))
	v748 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v747)), 0, 4)))
	v749 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v748)), 4, 4)))
	if v749 == int32(0) {
		goto L148
	} else {
		goto L152
	}
L151:
	;
	goto L148
L152:
	;
	v753 = v748 + int32(4)
	if v753 == v739 {
		goto L148
	} else {
		goto L153
	}
L153:
	;
	v757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v747)), 4, 4)))
	__phi765 = v753
	__phi767 = v749
	__phi768 = v757
	__phi770 = v748
	__phi772 = int32(0)
	__phi774 = v747 + int32(4)
	v765 = __phi765
	v767 = __phi767
	v768 = __phi768
	v770 = __phi770
	v772 = __phi772
	v774 = __phi774
	goto L154
L154:
	;
	v791 = v768 + int32(20)
	goto L156
L155:
	;
	if v860&int32(1) != 0 {
		v739 = v765
		goto L150
	} else {
		goto L179
	}
L156:
	;
	v809 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v791)), 0, 4)))
	v810 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v809)), 4, 4)))
	if v767 != v810 {
		goto L158
	} else {
		goto L159
	}
L157:
	;
	if v810 != 0 {
		goto L163
	} else {
		goto L164
	}
L158:
	;
	if v810 != 0 {
		v791 = v809
		goto L156
	} else {
		goto L161
	}
L159:
	;
	goto L160
L160:
	;
	goto L157
L161:
	;
	goto L160
L162:
	;
	v871 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v770)), 0, 4)))
	v872 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 4, 4)))
	if v872 != 0 {
		goto L175
	} else {
		goto L176
	}
L163:
	;
	v856 = v767
	v860 = v772
	goto L162
L164:
	;
	goto L165
L165:
	;
	v820 = v767 + int32(20)
	goto L166
L166:
	;
	v838 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v820)), 0, 4)))
	v839 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v838)), 4, 4)))
	if v768 != v839 {
		goto L168
	} else {
		goto L169
	}
L167:
	;
	if v839 != 0 {
		goto L172
	} else {
		goto L173
	}
L168:
	;
	if v839 != 0 {
		v820 = v838
		goto L166
	} else {
		goto L171
	}
L169:
	;
	goto L170
L170:
	;
	goto L167
L171:
	;
	goto L170
L172:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v774)), 0, 4))) = v767
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v765)), 0, 4))) = v768
	v856 = v768
	v860 = int32(1)
	goto L162
L173:
	;
	v841 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 48, 4)))
	v842 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v768)), 48, 4)))
	if v842 < v841 {
		goto L172
	} else {
		goto L174
	}
L174:
	;
	v856 = v767
	v860 = v772
	goto L162
L175:
	;
	v874 = v871 + int32(4)
	if v874 != v739 {
		__phi765 = v874
		__phi767 = v872
		__phi768 = v856
		__phi770 = v871
		__phi772 = v860
		__phi774 = v765
		v765 = __phi765
		v767 = __phi767
		v768 = __phi768
		v770 = __phi770
		v772 = __phi772
		v774 = __phi774
		goto L154
	} else {
		goto L178
	}
L176:
	;
	goto L177
L177:
	;
	goto L155
L178:
	;
	goto L177
L179:
	;
	goto L151
L180:
	;
	goto L89
L181:
	;
	v941 = v914
	v945 = v213 + v914*int32(56)
	goto L184
L182:
	;
	v1099 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 68, 4)))
	if base.Ui32(v1099) < base.Ui32(v35) {
		goto L214
	} else {
		goto L215
	}
L183:
	;
	goto L182
L184:
	;
	v964 = v945 + int32(52)
	v965 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v964)), 0, 1))))
	if v965 == int32(0) {
		goto L187
	} else {
		goto L188
	}
L185:
	;
	if v920 != 0 {
		goto L194
	} else {
		goto L195
	}
L186:
	;
	goto L185
L187:
	;
	v970 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v945+int32(28))), 0, 4)))
	if v970 == int32(0) {
		goto L186
	} else {
		goto L190
	}
L188:
	;
	goto L189
L189:
	;
	v976 = v941 + int32(1)
	if base.Ui32(v976) < base.Ui32(v35) {
		v941 = v976
		v945 = v945 + int32(56)
		goto L184
	} else {
		goto L191
	}
L190:
	;
	goto L189
L191:
	;
	v1083 = v920
	goto L183
L192:
	;
	v1064 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v964)), 0, 1))) = uint8(v1064)
	v1066 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 68, 4))) = v1066 + v1064
	goto L209
L193:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1022)), 0, 4))) = v945
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v945+int32(4))), 0, 4))) = v1022
	v1048 = v1020
	v1050 = v1022
	goto L192
L194:
	;
	if v922 != 0 {
		goto L197
	} else {
		goto L198
	}
L195:
	;
	goto L196
L196:
	;
	if v922 == int32(0) {
		goto L203
	} else {
		goto L204
	}
L197:
	;
	v978 = v922
	goto L199
L198:
	;
	v978 = v920
	goto L199
L199:
	;
	v990 = v978
	goto L200
L200:
	;
	v1003 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v990)), 0, 4)))
	if v1003 != 0 {
		v990 = v1003
		goto L200
	} else {
		goto L202
	}
L201:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v945)), 0, 4))) = int32(0)
	v1020 = v920
	v1022 = v990
	goto L193
L202:
	;
	goto L201
L203:
	;
	v1048 = v945
	v1050 = int32(0)
	goto L192
L204:
	;
	goto L205
L205:
	;
	v1009 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v922)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v945)), 0, 4))) = v1009
	if v1009 != 0 {
		goto L206
	} else {
		goto L207
	}
L206:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1009)), 4, 4))) = v945
	goto L208
L207:
	;
	goto L208
L208:
	;
	v1020 = v945
	v1022 = v922
	goto L193
L209:
	;
	v1072 = F__ZL23process_inner_relationsP3THDP9table_posPjj(m, l0, v945, v27+int32(68), v35)
	mBase = m.M
	v1073 = m.ExcPending
	if v1073 != 0 {
		goto L211
	} else {
		goto L212
	}
L210:
	;
	if base.Ui32(v941) < base.Ui32(v35) {
		v914 = v941
		v920 = v1048
		v922 = v1050
		goto L181
	} else {
		goto L213
	}
L211:
	;
	v1682 = v7
	goto L29
L212:
	;
	goto L210
L213:
	;
	v1083 = v1048
	goto L183
L214:
	;
	goto L217
L215:
	;
	goto L216
L216:
	;
	if base.Ui32(v35) < base.Ui32(int32(2)) {
		goto L26
	} else {
		goto L221
	}
L217:
	;
	v1102 = int32(0)
	F_my_error(m, int32(4232), v1102, v1102)
	mBase = m.M
	v1105 = m.ExcPending
	if v1105 != 0 {
		goto L219
	} else {
		goto L220
	}
L218:
	;
	goto L25
L219:
	;
	v1682 = v7
	goto L29
L220:
	;
	goto L218
L221:
	;
	v1108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1083)), 44, 4)))
	goto L222
L222:
	;
	v1110 = v27 + int32(76)
	v1111 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1110)), 4, 4))) = int32(16782440)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1110)), 0, 4))) = l0
	v1117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v1117 == int32(5) {
		v1140 = v1111
		goto L226
	} else {
		goto L227
	}
L223:
	;
	v1143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1083)), 44, 4)))
	v1144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v1146 = v35 - int32(1)
	v1148 = v1146 * int32(1400)
	v1149 = F_alloc_root(m, v1144, v1148)
	mBase = m.M
	v1150 = m.ExcPending
	if v1150 != 0 {
		v1682 = v1110
		goto L29
	} else {
		goto L230
	}
L225:
	;
	goto L223
L226:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1110)), 24, 4))) = v1140
	goto L225
L227:
	;
	v1120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4)))
	v1121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1120)), 12, 4)))
	if v1121 == int32(3) {
		v1140 = v1111
		goto L226
	} else {
		goto L228
	}
L228:
	;
	v1124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v1125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1120)), 8, 4)))
	if v1124 == v1125 {
		v1140 = v1111
		goto L226
	} else {
		goto L229
	}
L229:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1110)), 12, 4))) = v1124
	v1128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1110)), 8, 4))) = v1128
	v1130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1110)), 16, 4))) = v1130
	v1132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1120)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v1132
	v1134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1120)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v1134
	v1136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1120)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v1136
	v1138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4)))
	v1140 = v1138
	goto L226
L230:
	;
	if v1149 == int32(0) {
		goto L31
	} else {
		goto L231
	}
L231:
	;
	v1155 = int32(0)
	if v1148 != 0 {
		goto L232
	} else {
		goto L233
	}
L232:
	;
	base.MemoryFill(m, v1149, int32(0), v1148)
	goto L234
L233:
	;
	goto L234
L234:
	;
	v1158 = int32(3)
	v1159 = v1146 & v1158
	v1160 = v1146*int32(1304) + v1149
	if base.Ui32(v1158) <= base.Ui32(v35-int32(2)) {
		goto L236
	} else {
		goto L237
	}
L235:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1160)), 0, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1160)), 8, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1160)), 4, 4))) = v1160
	v1322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1083)), 44, 4)))
	goto L246
L236:
	;
	v1180 = v35 * int32(1304)
	v1182 = v1155
	v1186 = int32(0)
	goto L239
L237:
	;
	v1237 = v1155
	goto L238
L238:
	;
	v1249 = int32(1304)
	v1264 = v1237*v1249 + v1149 + int32(600)
	v1268 = v35*v1249 + v1237*int32(96) + v1149 - v1249
	v1271 = v1159
	goto L243
L239:
	;
	v1194 = v1149 + v1186
	v1197 = v1180 + v1149
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1194+int32(4512))), 0, 4))) = v1197 - int32(1016)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1194+int32(3208))), 0, 4))) = v1197 - int32(1112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1194+int32(1904))), 0, 4))) = v1197 - int32(1208)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1194+int32(600))), 0, 4))) = v1197 - int32(1304)
	v1221 = v1182 + int32(4)
	if v1146&int32(-4) != v1221 {
		v1180 = v1180 + int32(384)
		v1182 = v1221
		v1186 = v1186 + int32(5216)
		goto L239
	} else {
		goto L241
	}
L240:
	;
	if v1159 == int32(0) {
		goto L235
	} else {
		goto L242
	}
L241:
	;
	goto L240
L242:
	;
	v1237 = v1221
	goto L238
L243:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1264)), 0, 4))) = v1268
	v1292 = v1271 - int32(1)
	if v1292 != 0 {
		v1264 = v1264 + int32(1304)
		v1268 = v1268 + int32(96)
		v1271 = v1292
		goto L243
	} else {
		goto L245
	}
L244:
	;
	goto L235
L245:
	;
	goto L244
L246:
	;
	v1323 = m.G1
	v1326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1323+int32(372))), 0, 4)))
	goto L249
L248:
	;
	m.ExcPending = 0
	m.G0 = v27
	F__ZSt9terminatev(m)
	mBase = m.M
	v1335 = m.ExcPending
	if v1335 != 0 {
		v1682 = v1110
		goto L29
	} else {
		goto L251
	}
L249:
	;
	v1328 = F_thd_alloc(m, v1326, int32(8))
	mBase = m.M
	v1329 = m.ExcPending
	if v1329 != 0 {
		goto L248
	} else {
		goto L250
	}
L250:
	;
	goto L30
L251:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L252:
	;
	v1337 = int32(0)
	F_my_error(m, int32(4236), v1337, v1337)
	mBase = m.M
	v1340 = m.ExcPending
	if v1340 != 0 {
		goto L254
	} else {
		goto L255
	}
L253:
	;
	goto L25
L254:
	;
	v1682 = v7
	goto L29
L255:
	;
	goto L253
L256:
	;
	goto L25
L257:
	;
	v1344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1110)), 0, 4)))
	v1345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1344)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1343)), 8, 4))) = v1345
	v1347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1344)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1343)), 4, 4))) = v1347
	v1349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1344)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1343)), 12, 4))) = v1349
	v1351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1110)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1344)), 20, 4))) = v1351
	v1353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1110)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1344)), 16, 4))) = v1353
	v1355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1110)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1344)), 24, 4))) = v1355
	goto L259
L258:
	;
	goto L259
L259:
	;
	goto L256
L260:
	;
	v1358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1160)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1328)), 4, 4))) = v1322
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1328)), 0, 4))) = v1358
	v1361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1160)), 4, 4)))
	if v1160 == v1361 {
		goto L263
	} else {
		goto L264
	}
L261:
	;
	goto L262
L262:
	;
	v1370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1083)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1370)), 604, 4))) = v1149
	v1372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1083)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1372)), 608, 4))) = v1160
	v1375 = v35 - int32(2)
	v1377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16251716, 0, 4)))
	v1388 = v1083
	v1390 = int32(0)
	v1395 = v1143
	goto L266
L263:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1160)), 4, 4))) = v1328
	goto L265
L264:
	;
	goto L265
L265:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1160)), 0, 4))) = v1328
	v1365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1160)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1160)), 8, 4))) = v1365 + int32(1)
	goto L262
L266:
	;
	v1404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1388)), 0, 4)))
	if v1404 != 0 {
		goto L270
	} else {
		goto L271
	}
L268:
	;
	v1557 = v1390 + int32(1)
	if base.Ui32(v1390) < base.Ui32(v1375) {
		goto L310
	} else {
		goto L311
	}
L269:
	;
	v1541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1110)), 24, 4)))
	if v1541 != 0 {
		goto L307
	} else {
		goto L308
	}
L270:
	;
	v1405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1404)), 28, 4)))
	if v1405 != 0 {
		goto L273
	} else {
		goto L274
	}
L271:
	;
	goto L272
L272:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1395)), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v1395
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = v1108
	v1524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1110)), 24, 4)))
	if v1524 != 0 {
		goto L303
	} else {
		goto L304
	}
L273:
	;
	v1406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1404)), 44, 4)))
	v1407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1406)), 568, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1406)), 568, 4))) = v1407 | int32(1)
	v1411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1404)), 44, 4)))
	v1412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1411)), 148, 4)))
	if v1412 != 0 {
		goto L276
	} else {
		goto L277
	}
L274:
	;
	goto L275
L275:
	;
	v1503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1404)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1395)), 0, 4))) = v1503
	goto L296
L276:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1412)), 484, 4))) = int32(1)
	goto L278
L277:
	;
	goto L278
L278:
	;
	v1415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1404)), 40, 4)))
	if v1415 == int32(1) {
		goto L280
	} else {
		goto L281
	}
L279:
	;
	v1497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1404)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1497)), 56, 4))) = v1493
	goto L275
L280:
	;
	v1418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1404)), 32, 4)))
	v1419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1418)), 4, 4)))
	v1493 = v1419
	goto L279
L281:
	;
	goto L282
L282:
	;
	goto L283
L283:
	;
	v1420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v1422 = F_alloc_root(m, v1420, int32(176))
	mBase = m.M
	v1423 = m.ExcPending
	if v1423 != 0 {
		goto L285
	} else {
		goto L286
	}
L284:
	;
	if v1422 == int32(0) {
		goto L269
	} else {
		goto L288
	}
L285:
	;
	m.ExcPending = 0
	m.G0 = v27
	F__ZSt9terminatev(m)
	mBase = m.M
	v1429 = m.ExcPending
	if v1429 != 0 {
		v1682 = v1110
		goto L29
	} else {
		goto L287
	}
L286:
	;
	goto L284
L287:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L288:
	;
	v1432 = F__ZN4ItemC2EP3THD(m, v1422, l0)
	mBase = m.M
	v1433 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1432)), 80, 8))) = v1433
	v1435 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1432)), 70, 2))) = uint16(v1435)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1432)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1432)), 12, 4))) = int32(18522012)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1432)), 0, 4))) = int32(16363304)
	v1442 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1432)), 68, 2))))
	v1444 = v1442 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1432)), 68, 2))) = uint16(v1444)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1432)), 120, 8))) = v1433
	v1448 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1432)), 112, 1))) = uint8(v1448)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1432)), 104, 8))) = v1433
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1432)), 96, 4))) = v1435
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1432)), 128, 4))) = int32(16217100)
	v1457 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1432)), 0, 4))) = int32(16216200)
	v1462 = v1457 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v1462)>>(uint(int64(32))%64))) != 0 {
		goto L289
	} else {
		goto L290
	}
L289:
	;
	v1467 = int32(-1)
	goto L291
L290:
	;
	v1467 = base.I32_wrap_i64(v1462)
	goto L291
L291:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1432)), 4, 4))) = v1467
	v1469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1404)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1432)), 140, 4))) = v1469
	v1471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1404)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1432)), 132, 4))) = v1471
	v1473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1404)), 36, 4)))
	v1474 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1432)), 168, 4))) = v1474
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1432)), 128, 4))) = int32(16252508)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1432)), 0, 4))) = int32(16251608)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1432)), 164, 4))) = v1432 + int32(160)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1432)), 160, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1432)), 156, 4))) = v1474
	if v1469 != 0 {
		goto L292
	} else {
		goto L293
	}
L292:
	;
	v1489 = v1473
	goto L294
L293:
	;
	v1489 = v1432 + int32(132)
	goto L294
L294:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1432)), 136, 4))) = v1489
	m.T0[v1377].(func(*base.Module, int32))(m, v1432)
	mBase = m.M
	v1492 = m.ExcPending
	if v1492 != 0 {
		v1682 = v1110
		goto L29
	} else {
		goto L295
	}
L295:
	;
	v1493 = v1432
	goto L279
L296:
	;
	v1505 = m.G1
	v1508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1505+int32(372))), 0, 4)))
	goto L299
L298:
	;
	m.ExcPending = 0
	m.G0 = v27
	F__ZSt9terminatev(m)
	mBase = m.M
	v1517 = m.ExcPending
	if v1517 != 0 {
		v1682 = v1110
		goto L29
	} else {
		goto L301
	}
L299:
	;
	v1510 = F_thd_alloc(m, v1508, int32(8))
	mBase = m.M
	v1511 = m.ExcPending
	if v1511 != 0 {
		goto L298
	} else {
		goto L300
	}
L300:
	;
	goto L268
L301:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L302:
	;
	goto L26
L303:
	;
	v1525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1110)), 0, 4)))
	v1526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1525)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1524)), 8, 4))) = v1526
	v1528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1525)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1524)), 4, 4))) = v1528
	v1530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1525)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1524)), 12, 4))) = v1530
	v1532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1110)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1525)), 20, 4))) = v1532
	v1534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1110)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1525)), 16, 4))) = v1534
	v1536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1110)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1525)), 24, 4))) = v1536
	goto L305
L304:
	;
	goto L305
L305:
	;
	goto L302
L306:
	;
	goto L25
L307:
	;
	v1542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1110)), 0, 4)))
	v1543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1542)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1541)), 8, 4))) = v1543
	v1545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1542)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1541)), 4, 4))) = v1545
	v1547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1542)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1541)), 12, 4))) = v1547
	v1549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1110)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1542)), 20, 4))) = v1549
	v1551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1110)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1542)), 16, 4))) = v1551
	v1553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1110)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1542)), 24, 4))) = v1553
	goto L309
L308:
	;
	goto L309
L309:
	;
	goto L306
L310:
	;
	v1563 = v1149 + v1557*int32(1304)
	goto L312
L311:
	;
	v1563 = int32(0)
	goto L312
L312:
	;
	v1566 = v1160 + v1390*int32(96)
	if v1510 != 0 {
		goto L313
	} else {
		goto L314
	}
L313:
	;
	v1567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1566)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1510)), 4, 4))) = v1503
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1510)), 0, 4))) = v1567
	v1570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1566)), 4, 4)))
	if v1566 == v1570 {
		goto L316
	} else {
		goto L317
	}
L314:
	;
	goto L315
L315:
	;
	v1579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1404)), 44, 4)))
	v1582 = v1149 + v1390*int32(1304)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1579)), 604, 4))) = v1582
	v1584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1404)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1584)), 608, 4))) = v1566
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1582)), 604, 4))) = v1563
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1582)), 48, 4))) = int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1582)), 44, 4))) = int32(8876627)
	if base.Ui32(v1390) < base.Ui32(v1375) {
		goto L321
	} else {
		goto L322
	}
L316:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1566)), 4, 4))) = v1510
	goto L318
L317:
	;
	goto L318
L318:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1566)), 0, 4))) = v1510
	v1574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1566)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1566)), 8, 4))) = v1574 + int32(1)
	goto L315
L319:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1582)), 608, 4))) = v1658
	v1661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1404)), 44, 4)))
	v1388 = v1404
	v1390 = v1557
	v1395 = v1661
	goto L266
L320:
	;
	if v1605 == int32(0) {
		v1658 = v1594
		goto L319
	} else {
		goto L340
	}
L321:
	;
	v1594 = v1160 + v1557*int32(96)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1594)), 0, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1594)), 8, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1594)), 4, 4))) = v1594
	goto L324
L322:
	;
	goto L323
L323:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = l4
	goto L330
L324:
	;
	v1600 = m.G1
	v1603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1600+int32(372))), 0, 4)))
	goto L327
L326:
	;
	m.ExcPending = 0
	m.G0 = v27
	F__ZSt9terminatev(m)
	mBase = m.M
	v1612 = m.ExcPending
	if v1612 != 0 {
		v1682 = v1110
		goto L29
	} else {
		goto L329
	}
L327:
	;
	v1605 = F_thd_alloc(m, v1603, int32(8))
	mBase = m.M
	v1606 = m.ExcPending
	if v1606 != 0 {
		goto L326
	} else {
		goto L328
	}
L328:
	;
	goto L320
L329:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L330:
	;
	v1618 = m.G1
	v1621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1618+int32(372))), 0, 4)))
	goto L333
L331:
	;
	if v1623 == int32(0) {
		v1658 = l4
		goto L319
	} else {
		goto L336
	}
L332:
	;
	m.ExcPending = 0
	m.G0 = v27
	F__ZSt9terminatev(m)
	mBase = m.M
	v1630 = m.ExcPending
	if v1630 != 0 {
		v1682 = v1110
		goto L29
	} else {
		goto L335
	}
L333:
	;
	v1623 = F_thd_alloc(m, v1621, int32(8))
	mBase = m.M
	v1624 = m.ExcPending
	if v1624 != 0 {
		goto L332
	} else {
		goto L334
	}
L334:
	;
	goto L331
L335:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L336:
	;
	v1633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1623)), 4, 4))) = v1582
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1623)), 0, 4))) = v1633
	v1636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	if l4 == v1636 {
		goto L337
	} else {
		goto L338
	}
L337:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v1623
	goto L339
L338:
	;
	goto L339
L339:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v1623
	v1640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v1640 + int32(1)
	v1658 = l4
	goto L319
L340:
	;
	v1646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1594)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1605)), 4, 4))) = v1582
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1605)), 0, 4))) = v1646
	v1649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1594)), 4, 4)))
	if v1594 == v1649 {
		goto L341
	} else {
		goto L342
	}
L341:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1594)), 4, 4))) = v1605
	goto L343
L342:
	;
	goto L343
L343:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1594)), 0, 4))) = v1605
	v1653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1594)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1594)), 8, 4))) = v1653 + int32(1)
	v1658 = v1594
	goto L319
L344:
	;
	{
		m.ExcTag = uint32(v1686)
		m.ExcVals[0] = uint64(v1687)
		m.ExcPending = 1
	}
	goto L11
L345:
	;
	v1693 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1682)), 0, 4)))
	v1694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1693)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1692)), 8, 4))) = v1694
	v1696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1693)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1692)), 4, 4))) = v1696
	v1698 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1693)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1692)), 12, 4))) = v1698
	v1700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1682)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1693)), 20, 4))) = v1700
	v1702 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1682)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1693)), 16, 4))) = v1702
	v1704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1682)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1693)), 24, 4))) = v1704
	goto L347
L346:
	;
	goto L347
L347:
	;
	goto L344
L348:
	;
	v1766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 188, 4)))
	goto L353
L349:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1733)), 24, 4))) = v1763
	goto L348
L350:
	;
	v1743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4)))
	v1744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1743)), 12, 4)))
	if v1744 == int32(3) {
		v1763 = v1734
		goto L349
	} else {
		goto L351
	}
L351:
	;
	v1747 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v1748 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1743)), 8, 4)))
	if v1747 == v1748 {
		v1763 = v1734
		goto L349
	} else {
		goto L352
	}
L352:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1733)), 12, 4))) = v1747
	v1751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1733)), 8, 4))) = v1751
	v1753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1733)), 16, 4))) = v1753
	v1755 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1743)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v1755
	v1757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1743)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v1757
	v1759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1743)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v1759
	v1761 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4)))
	v1763 = v1761
	goto L349
L353:
	;
	v1767 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v1767 == int32(0) {
		v1795 = v1766
		goto L356
	} else {
		goto L357
	}
L354:
	;
	if v1969 == int32(0) {
		goto L24
	} else {
		goto L420
	}
L355:
	;
	v1975 = int32(m.ExcTag)
	v1976 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v27
	v1981 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1733)), 24, 4)))
	if v1981 != 0 {
		goto L417
	} else {
		goto L418
	}
L356:
	;
	switch v1795 {
	case 0:
		goto L24
	case 1:
		goto L367
	default:
		goto L366
	}
L357:
	;
	v1770 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1767)), 0, 4)))
	v1771 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1770)), 32, 4)))
	v1772 = m.T0[v1771].(func(*base.Module, int32) int32)(m, v1767)
	mBase = m.M
	v1773 = m.ExcPending
	if v1773 != 0 {
		goto L355
	} else {
		goto L359
	}
L358:
	;
	v1795 = v1766 + int32(1)
	goto L356
L359:
	;
	if v1772 == int32(0) {
		goto L358
	} else {
		goto L360
	}
L360:
	;
	v1776 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1772)), 0, 4)))
	v1777 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1776)), 872, 4)))
	v1778 = m.T0[v1777].(func(*base.Module, int32) int32)(m, v1772)
	mBase = m.M
	v1779 = m.ExcPending
	if v1779 != 0 {
		goto L355
	} else {
		goto L361
	}
L361:
	;
	if v1778 != int32(12) {
		goto L358
	} else {
		goto L362
	}
L362:
	;
	v1782 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v1783 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1782)), 140, 4)))
	switch v1783 {
	case 0:
		goto L365
	case 1:
		goto L364
	default:
		goto L363
	}
L363:
	;
	v1795 = v1766 + v1783
	goto L356
L364:
	;
	v1786 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1782)), 132, 4)))
	v1787 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1786)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v1787
	v1795 = v1766 + int32(1)
	goto L356
L365:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
	v1795 = v1766
	goto L356
L366:
	;
	v1801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v1801 == int32(0) {
		goto L369
	} else {
		goto L370
	}
L367:
	;
	v1797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v1797 != 0 {
		goto L24
	} else {
		goto L368
	}
L368:
	;
	v1798 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 180, 4)))
	v1799 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1798)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v1799
	goto L24
L369:
	;
	goto L396
L370:
	;
	v1804 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1801)), 0, 4)))
	v1805 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1804)), 32, 4)))
	v1806 = m.T0[v1805].(func(*base.Module, int32) int32)(m, v1801)
	mBase = m.M
	v1807 = m.ExcPending
	if v1807 != 0 {
		goto L355
	} else {
		goto L373
	}
L371:
	;
	if v1822 == int32(0) {
		goto L393
	} else {
		goto L394
	}
L372:
	;
	v1830 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v1831 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1830)), 132, 4)))
	if v1831 == int32(18586424) {
		goto L369
	} else {
		goto L386
	}
L373:
	;
	if v1806 != 0 {
		goto L374
	} else {
		goto L375
	}
L374:
	;
	v1808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1806)), 0, 4)))
	v1809 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1808)), 872, 4)))
	v1810 = m.T0[v1809].(func(*base.Module, int32) int32)(m, v1806)
	mBase = m.M
	v1811 = m.ExcPending
	if v1811 != 0 {
		goto L355
	} else {
		goto L377
	}
L375:
	;
	goto L376
L376:
	;
	v1814 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v1814 == int32(0) {
		goto L369
	} else {
		goto L379
	}
L377:
	;
	if v1810 == int32(12) {
		goto L372
	} else {
		goto L378
	}
L378:
	;
	goto L376
L379:
	;
	goto L380
L380:
	;
	v1817 = m.G1
	v1820 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1817+int32(372))), 0, 4)))
	goto L383
L382:
	;
	m.ExcPending = 0
	m.G0 = v27
	F__ZSt9terminatev(m)
	mBase = m.M
	v1829 = m.ExcPending
	if v1829 != 0 {
		goto L355
	} else {
		goto L385
	}
L383:
	;
	v1822 = F_thd_alloc(m, v1820, int32(8))
	mBase = m.M
	v1823 = m.ExcPending
	if v1823 != 0 {
		goto L382
	} else {
		goto L384
	}
L384:
	;
	goto L371
L385:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L386:
	;
	v1834 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 180, 4)))
	if v1834 == int32(18586424) {
		goto L387
	} else {
		goto L388
	}
L387:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 180, 4))) = v1831
	v1838 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1830)), 140, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 188, 4))) = v1838
	v1840 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1830)), 136, 4)))
	if v1838 != 0 {
		goto L390
	} else {
		goto L391
	}
L388:
	;
	goto L389
L389:
	;
	v1845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 184, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1845)), 0, 4))) = v1831
	v1847 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1830)), 136, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 184, 4))) = v1847
	v1849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 188, 4)))
	v1850 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1830)), 140, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 188, 4))) = v1849 + v1850
	goto L369
L390:
	;
	v1843 = v1840
	goto L392
L391:
	;
	v1843 = v27 + int32(180)
	goto L392
L392:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 184, 4))) = v1843
	goto L369
L393:
	;
	v1855 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 184, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1855)), 0, 4))) = int32(0)
	goto L369
L394:
	;
	goto L395
L395:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1822)), 4, 4))) = v1814
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1822)), 0, 4))) = int32(18586424)
	v1861 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 184, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1861)), 0, 4))) = v1822
	v1863 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 184, 4)))
	v1864 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1863)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 184, 4))) = v1864
	v1866 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 188, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 188, 4))) = v1866 + int32(1)
	goto L369
L396:
	;
	v1872 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v1874 = F_alloc_root(m, v1872, int32(176))
	mBase = m.M
	v1875 = m.ExcPending
	if v1875 != 0 {
		goto L398
	} else {
		goto L399
	}
L397:
	;
	if v1874 == int32(0) {
		goto L401
	} else {
		goto L402
	}
L398:
	;
	m.ExcPending = 0
	m.G0 = v27
	F__ZSt9terminatev(m)
	mBase = m.M
	v1881 = m.ExcPending
	if v1881 != 0 {
		goto L355
	} else {
		goto L400
	}
L399:
	;
	goto L397
L400:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L401:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
	v1888 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1733)), 24, 4)))
	if v1888 != 0 {
		goto L405
	} else {
		goto L406
	}
L402:
	;
	goto L403
L403:
	;
	v1903 = F__ZN4ItemC2EP3THD(m, v1874, l0)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1903)), 80, 8))) = int64(0)
	v1906 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1903)), 70, 2))) = uint16(v1906)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1903)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1903)), 12, 4))) = int32(18522012)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1903)), 0, 4))) = int32(16363304)
	v1914 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1903)), 68, 2))))
	v1916 = v1914 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1903)), 68, 2))) = uint16(v1916)
	v1919 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1903)), 0, 4))) = int32(16216200)
	v1924 = v1919 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v1924)>>(uint(int64(32))%64))) != 0 {
		goto L408
	} else {
		goto L409
	}
L404:
	;
	goto L25
L405:
	;
	v1889 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1733)), 0, 4)))
	v1890 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1889)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1888)), 8, 4))) = v1890
	v1892 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1889)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1888)), 4, 4))) = v1892
	v1894 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1889)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1888)), 12, 4))) = v1894
	v1896 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1733)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1889)), 20, 4))) = v1896
	v1898 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1733)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1889)), 16, 4))) = v1898
	v1900 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1733)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1889)), 24, 4))) = v1900
	goto L407
L406:
	;
	goto L407
L407:
	;
	goto L404
L408:
	;
	v1929 = int32(-1)
	goto L410
L409:
	;
	v1929 = base.I32_wrap_i64(v1924)
	goto L410
L410:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1903)), 4, 4))) = v1929
	v1931 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1903)), 120, 8))) = v1931
	v1933 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1903)), 112, 1))) = uint8(v1933)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1903)), 104, 8))) = v1931
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1903)), 96, 4))) = int32(0)
	v1939 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 188, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1903)), 140, 4))) = v1939
	v1941 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1903)), 132, 4))) = v1941
	v1943 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 184, 4)))
	if v1939 != 0 {
		goto L411
	} else {
		goto L412
	}
L411:
	;
	v1946 = v1943
	goto L413
L412:
	;
	v1946 = v1903 + int32(132)
	goto L413
L413:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1903)), 136, 4))) = v1946
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1903)), 0, 4))) = int32(16251608)
	v1950 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1903)), 168, 4))) = v1950
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1903)), 128, 4))) = int32(16252508)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1903)), 164, 4))) = v1903 + int32(160)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1903)), 160, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1903)), 156, 4))) = v1950
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v1903
	v1962 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1903)), 0, 4)))
	v1963 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1962)), 108, 4)))
	m.T0[v1963].(func(*base.Module, int32))(m, v1903)
	mBase = m.M
	v1965 = m.ExcPending
	if v1965 != 0 {
		goto L355
	} else {
		goto L414
	}
L414:
	;
	v1966 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v1967 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1966)), 0, 4)))
	v1968 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1967)), 44, 4)))
	v1969 = m.T0[v1968].(func(*base.Module, int32, int32, int32) int32)(m, v1966, l0, l1)
	mBase = m.M
	v1970 = m.ExcPending
	if v1970 != 0 {
		goto L355
	} else {
		goto L415
	}
L415:
	;
	goto L354
L416:
	;
	{
		m.ExcTag = uint32(v1975)
		m.ExcVals[0] = uint64(v1976)
		m.ExcPending = 1
	}
	goto L11
L417:
	;
	v1982 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1733)), 0, 4)))
	v1983 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1982)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1981)), 8, 4))) = v1983
	v1985 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1982)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1981)), 4, 4))) = v1985
	v1987 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1982)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1981)), 12, 4))) = v1987
	v1989 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1733)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1982)), 20, 4))) = v1989
	v1991 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1733)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1982)), 16, 4))) = v1991
	v1993 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1733)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1982)), 24, 4))) = v1993
	goto L419
L418:
	;
	goto L419
L419:
	;
	goto L416
L420:
	;
	v2001 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1733)), 24, 4)))
	if v2001 != 0 {
		goto L422
	} else {
		goto L423
	}
L421:
	;
	goto L25
L422:
	;
	v2002 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1733)), 0, 4)))
	v2003 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2002)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2001)), 8, 4))) = v2003
	v2005 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2002)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2001)), 4, 4))) = v2005
	v2007 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2002)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2001)), 12, 4))) = v2007
	v2009 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1733)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2002)), 20, 4))) = v2009
	v2011 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1733)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2002)), 16, 4))) = v2011
	v2013 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1733)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2002)), 24, 4))) = v2013
	goto L424
L423:
	;
	goto L424
L424:
	;
	goto L421
L425:
	;
	v2061 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v2061 != 0 {
		goto L429
	} else {
		goto L430
	}
L426:
	;
	v2047 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1733)), 0, 4)))
	v2048 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2047)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2046)), 8, 4))) = v2048
	v2050 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2047)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2046)), 4, 4))) = v2050
	v2052 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2047)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2046)), 12, 4))) = v2052
	v2054 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1733)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2047)), 20, 4))) = v2054
	v2056 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1733)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2047)), 16, 4))) = v2056
	v2058 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1733)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2047)), 24, 4))) = v2058
	goto L428
L427:
	;
	goto L428
L428:
	;
	goto L425
L429:
	;
	v2062 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2061)), 0, 4)))
	v2063 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2062)), 300, 4)))
	m.T0[v2063].(func(*base.Module, int32))(m, v2061)
	mBase = m.M
	v2065 = m.ExcPending
	if v2065 != 0 {
		goto L11
	} else {
		goto L432
	}
L430:
	;
	goto L431
L431:
	;
	if l5 == int32(0) {
		goto L434
	} else {
		goto L435
	}
L432:
	;
	v2066 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v2067 = int64(4294967860)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 76, 8))) = v2067
	v2069 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2066)), 0, 4)))
	v2070 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2069)), 408, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 8))) = v2067
	v2075 = int32(0)
	v2077 = m.T0[v2070].(func(*base.Module, int32, int32, int32, int32) int32)(m, v2066, v27+int32(16), v2075, v2075)
	mBase = m.M
	v2078 = m.ExcPending
	if v2078 != 0 {
		goto L11
	} else {
		goto L433
	}
L433:
	;
	goto L431
L434:
	;
	v2164 = int32(0)
	goto L442
L435:
	;
	v2083 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v2084 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2083)), 4, 4)))
	if v2084 == int32(0) {
		goto L434
	} else {
		goto L436
	}
L436:
	;
	v2089 = v2083
	v2093 = v2084
	goto L437
L437:
	;
	v2111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2093)), 0, 4)))
	v2112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2111)), 300, 4)))
	m.T0[v2112].(func(*base.Module, int32))(m, v2093)
	mBase = m.M
	v2114 = m.ExcPending
	if v2114 != 0 {
		goto L11
	} else {
		goto L439
	}
L438:
	;
	goto L434
L439:
	;
	v2115 = int64(4294967860)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 76, 8))) = v2115
	v2117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2093)), 0, 4)))
	v2118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2117)), 408, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 8))) = v2115
	v2123 = int32(0)
	v2125 = m.T0[v2118].(func(*base.Module, int32, int32, int32, int32) int32)(m, v2093, v27+int32(8), v2123, v2123)
	mBase = m.M
	v2126 = m.ExcPending
	if v2126 != 0 {
		goto L11
	} else {
		goto L440
	}
L440:
	;
	v2127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2089)), 0, 4)))
	v2128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2127)), 4, 4)))
	if v2128 != 0 {
		v2089 = v2127
		v2093 = v2128
		goto L437
	} else {
		goto L441
	}
L441:
	;
	goto L438
L442:
	;
	v2180 = v213 + v2164*int32(56)
	v2181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2180)), 40, 4)))
	if v2181 == int32(0) {
		goto L444
	} else {
		goto L445
	}
L443:
	;
	v2265 = int32(0)
	goto L1
L444:
	;
	v2256 = v2164 + int32(1)
	if v2256 != v35 {
		v2164 = v2256
		goto L442
	} else {
		goto L452
	}
L445:
	;
	v2187 = l5
	v2193 = int32(0)
	goto L446
L446:
	;
	v2209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2187)), 0, 4)))
	v2210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2209)), 4, 4)))
	if v2210 == int32(0) {
		goto L444
	} else {
		goto L448
	}
L447:
	;
	goto L444
L448:
	;
	v2213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2210)), 0, 4)))
	v2214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2213)), 300, 4)))
	m.T0[v2214].(func(*base.Module, int32))(m, v2210)
	mBase = m.M
	v2216 = m.ExcPending
	if v2216 != 0 {
		goto L11
	} else {
		goto L449
	}
L449:
	;
	v2217 = int64(4294967860)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 76, 8))) = v2217
	v2219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2210)), 0, 4)))
	v2220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2219)), 408, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 8))) = v2217
	v2223 = int32(0)
	v2225 = m.T0[v2220].(func(*base.Module, int32, int32, int32, int32) int32)(m, v2210, v27, v2223, v2223)
	mBase = m.M
	v2226 = m.ExcPending
	if v2226 != 0 {
		goto L11
	} else {
		goto L450
	}
L450:
	;
	v2228 = v2193 + int32(1)
	v2229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2180)), 40, 4)))
	if base.Ui32(v2228) < base.Ui32(v2229) {
		v2187 = v2209
		v2193 = v2228
		goto L446
	} else {
		goto L451
	}
L451:
	;
	goto L447
L452:
	;
	goto L443
}
func F__Z17show_create_tableP3THDP10TABLE_LISTP6StringP22Table_specification_st17enum_with_db_name(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v6 = F__Z20show_create_table_exP3THDP10TABLE_LISTPKcS4_P6StringP22Table_specification_st17enum_with_db_name(m, l0, l1, l2, l3, int32(1))
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F__Z17wild_case_comparePK15charset_info_stPKcS3_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v155 int32
	_ = v155
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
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
	var v180 int32
	_ = v180
	var v188 int32
	_ = v188
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v207 int32
	_ = v207
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27460240, 0, 1))))
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18551569, 0, 1))))
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18551568, 0, 1))))
	v17 = l1
	v18 = l2
	goto L3
L1:
	;
	return v207
L2:
	;
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))))
	if v110 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L3:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	if v25 == int32(0) {
		v90 = v17
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))))
	v207 = base.B2i32(v98 != int32(0))
	goto L1
L5:
	;
	goto L4
L6:
	;
	if base.B2i32(v25 != v15)&base.B2i32(v25 != v13) == int32(0) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v85 = int32(1)
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))))
	if v86 != 0 {
		v17 = v77 + v85
		v18 = v81
		goto L3
	} else {
		goto L30
	}
L8:
	;
	v34 = v18 + int32(1)
	if v25 == v13 {
		v77 = v17
		v81 = v34
		goto L7
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v38 = v17
	v39 = v18
	v40 = v25
	goto L13
L11:
	;
	v102 = v17
	v103 = v18
	v106 = v34
	goto L2
L12:
	;
	if v64 == int32(0) {
		v90 = v63
		goto L5
	} else {
		goto L28
	}
L13:
	;
	if v40 != v11 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	return int32(1)
L15:
	;
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+v36)), 0, 1))))
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+v56)), 0, 1))))
	if v55 == v58 {
		goto L22
	} else {
		goto L23
	}
L16:
	;
	v52 = v40
	v53 = v39
	goto L15
L17:
	;
	goto L18
L18:
	;
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1, 1))))
	if v49 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v50 = v39 + int32(1)
	goto L21
L20:
	;
	v50 = v39
	goto L21
L21:
	;
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))))
	v52 = v51
	v53 = v50
	goto L15
L22:
	;
	v60 = int32(1)
	v61 = v53 + v60
	v63 = v38 + v60
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 1, 1))))
	if v64 == int32(0) {
		goto L12
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	goto L14
L25:
	;
	if v64 == v15 {
		goto L12
	} else {
		goto L26
	}
L26:
	;
	if v64 == v13 {
		goto L12
	} else {
		goto L27
	}
L27:
	;
	v38 = v63
	v39 = v61
	v40 = v64
	goto L13
L28:
	;
	v74 = v53 + int32(2)
	if v64 != v13 {
		v102 = v63
		v103 = v61
		v106 = v74
		goto L2
	} else {
		goto L29
	}
L29:
	;
	v77 = v63
	v81 = v74
	goto L7
L30:
	;
	v207 = v85
	goto L1
L31:
	;
	return int32(0)
L32:
	;
	goto L33
L33:
	;
	if v110 == v15 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v188 = v102
	goto L69
L35:
	;
	if v110 == v13 {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v110 == v11 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))))
	if v119 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L38:
	;
	goto L39
L39:
	;
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))))
	if v155 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L40:
	;
	return int32(1)
L41:
	;
	goto L42
L42:
	;
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 2, 1))))
	if v124 != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v125 = v124
	goto L45
L44:
	;
	v125 = v11
	goto L45
L45:
	;
	v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+v125&int32(255))), 0, 1))))
	v131 = v102
	v133 = v119
	goto L46
L46:
	;
	v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+v117)), 0, 1))))
	if v129 != v140 {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	return int32(0)
L48:
	;
	v142 = int32(1)
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 1, 1))))
	if v143 != 0 {
		v131 = v131 + v142
		v133 = v143
		goto L46
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	v146 = F__Z17wild_case_comparePK15charset_info_stPKcS3_(m, l0, v131, v106)
	mBase = m.M
	if v146 != 0 {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	v207 = v142
	goto L1
L52:
	;
	v147 = int32(1)
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 1, 1))))
	if v148 == int32(0) {
		v207 = v147
		goto L1
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	goto L47
L55:
	;
	v131 = v131 + v147
	v133 = v148
	goto L46
L56:
	;
	return int32(1)
L57:
	;
	goto L58
L58:
	;
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+v117)), 0, 1))))
	v163 = v102
	v165 = v155
	goto L59
L59:
	;
	v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v117)), 0, 1))))
	if v161 != v172 {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	return int32(0)
L61:
	;
	v174 = int32(1)
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 1, 1))))
	if v175 != 0 {
		v163 = v163 + v174
		v165 = v175
		goto L59
	} else {
		goto L64
	}
L62:
	;
	goto L63
L63:
	;
	v178 = F__Z17wild_case_comparePK15charset_info_stPKcS3_(m, l0, v163, v106)
	mBase = m.M
	if v178 != 0 {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	v207 = v174
	goto L1
L65:
	;
	v179 = int32(1)
	v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 1, 1))))
	if v180 == int32(0) {
		v207 = v179
		goto L1
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	goto L60
L68:
	;
	v163 = v163 + v179
	v165 = v180
	goto L59
L69:
	;
	v196 = F__Z17wild_case_comparePK15charset_info_stPKcS3_(m, l0, v188, v106)
	mBase = m.M
	if v196 != 0 {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	return int32(0)
L71:
	;
	v197 = int32(1)
	v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 1))))
	if v198 != 0 {
		v188 = v188 + v197
		goto L69
	} else {
		goto L74
	}
L72:
	;
	goto L73
L73:
	;
	goto L70
L74:
	;
	v207 = v197
	goto L1
}
