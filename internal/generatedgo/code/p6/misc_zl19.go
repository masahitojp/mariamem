package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL19_ma_check_print_msgP22st_handler_check_paramPK25st_mysql_const_lex_stringPKcPv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v55 int32
	_ = v55
	var v67 int32
	_ = v67
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v92 int64
	_ = v92
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v113 int32
	_ = v113
	var v123 int32
	_ = v123
	v7 = m.G0
	v9 = v7 - int32(608)
	m.G0 = v9
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2812, 1))))
	if v11&int32(32) != 0 {
		m.G0 = v9 + int32(608)
		return
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v18 = F_my_vsnprintf(m, v9+int32(96), int32(512), l2, l3)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return
		} else {
			v20 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 607, 1))) = uint8(v20)
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2808, 4)))
			if v22&int32(2097218) != 0 {
				if l1 == int32(16006032) {
					v33 = int32(2048)
				} else {
					v33 = int32(0)
				}
				if l1 == int32(16006024) {
					v36 = int32(1024)
				} else {
					v36 = v33
				}
				F_my_message(m, int32(1034), v9+int32(96), v36)
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					return
				} else {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2304, 4)))
					if base.Ui32(v39) < base.Ui32(int32(3)) {
						m.G0 = v9 + int32(608)
						return
					} else {
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						if l1 == int32(16006024) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 4))) = v42
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 4))) = v43
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 56, 4))) = v9 + int32(96)
							F__Z21sql_print_informationPKcz(m, int32(8513584), v9+int32(48))
							mBase = m.M
							v55 = m.ExcPending
							if v55 != 0 {
								return
							} else {
								m.G0 = v9 + int32(608)
								return
							}
						} else {
							if l1 == int32(16006032) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 68, 4))) = v42
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 64, 4))) = v43
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 4))) = v9 + int32(96)
								F__Z17sql_print_warningPKcz(m, int32(8513584), v9-int32(-64))
								mBase = m.M
								v67 = m.ExcPending
								if v67 != 0 {
									return
								} else {
									m.G0 = v9 + int32(608)
									return
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 84, 4))) = v42
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4))) = v43
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 88, 4))) = v9 + int32(96)
								F__Z15sql_print_errorPKcz(m, int32(8513584), v9+int32(80))
								mBase = m.M
								v77 = m.ExcPending
								if v77 != 0 {
									return
								} else {
									m.G0 = v9 + int32(608)
									return
								}
							}
						}
					}
				}
			} else {
				v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				F_print_check_msg(m, v14, v78, v79, v80, v81, v9+int32(96), int32(0))
				mBase = m.M
				v86 = m.ExcPending
				if v86 != 0 {
					return
				} else {
					v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2304, 4)))
					if base.Ui32(v87) < base.Ui32(int32(3)) {
						m.G0 = v9 + int32(608)
						return
					} else {
						if l1 == int32(16006024) {
							v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8))) = v92
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v9 + int32(96)
							F__Z21sql_print_informationPKcz(m, int32(8513584), v9)
							mBase = m.M
							v99 = m.ExcPending
							if v99 != 0 {
								return
							} else {
								m.G0 = v9 + int32(608)
								return
							}
						} else {
							v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							if l1 == int32(16006032) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v100
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v101
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v9 + int32(96)
								F__Z17sql_print_warningPKcz(m, int32(8513584), v9+int32(16))
								mBase = m.M
								v113 = m.ExcPending
								if v113 != 0 {
									return
								} else {
									m.G0 = v9 + int32(608)
									return
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = v100
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = v101
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v9 + int32(96)
								F__Z15sql_print_errorPKcz(m, int32(8513584), v9+int32(32))
								mBase = m.M
								v123 = m.ExcPending
								if v123 != 0 {
									return
								} else {
									m.G0 = v9 + int32(608)
									return
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZL19binlog_sync_initialv(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v79 int32
	_ = v79
	var v82 int64
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int64
	_ = v101
	var v103 int32
	_ = v103
	var v108 int64
	_ = v108
	var v114 int32
	_ = v114
	var v116 int64
	_ = v116
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v147 int64
	_ = v147
	var v154 int32
	_ = v154
	var v155 int64
	_ = v155
	var v158 int32
	_ = v158
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v172 int32
	_ = v172
	var v173 int64
	_ = v173
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v189 int64
	_ = v189
	var v190 int64
	_ = v190
	var v195 int32
	_ = v195
	var v199 int64
	_ = v199
	var v202 int64
	_ = v202
	var v203 int64
	_ = v203
	var v205 int64
	_ = v205
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v213 int64
	_ = v213
	var v217 int64
	_ = v217
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v226 int64
	_ = v226
	var v230 int32
	_ = v230
	var v237 int32
	_ = v237
	var v247 int32
	_ = v247
	var v248 int64
	_ = v248
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	v1 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(752)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 748, 4))) = int32(16875768)
	v12 = v7 + int32(24)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 688, 4))) = v1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 160, 4))) = v1
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v1
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v7 + int32(56)
	v28 = v7 + int32(188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 176, 4))) = v28
	v31 = v7 + int32(196)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 168, 4))) = v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 164, 4))) = v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 172, 4))) = v28
	goto L1
L1:
	;
	goto L2
L2:
	;
	v36 = F_lf_pinbox_get_pins(m, int32(27589628))
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	F__ZN5mtr_tD2Ev(m, v12)
	mBase = m.M
	v255 = m.ExcPending
	if v255 != 0 {
		goto L41
	} else {
		goto L43
	}
L4:
	;
	v247 = int32(m.ExcTag)
	v248 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v7
	F__ZN5mtr_tD2Ev(m, v12)
	mBase = m.M
	v252 = m.ExcPending
	if v252 != 0 {
		goto L41
	} else {
		goto L42
	}
L5:
	;
	if v36 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8477218), int32(8704550), int32(1604))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L4
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	v45 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 688, 4))) = v45
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 160, 4))) = v45
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 2))) = uint16(v45)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v45
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v45
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 712, 4))) = v45
	v62 = v7 + int32(188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 176, 4))) = v62
	v65 = v7 + int32(196)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 168, 4))) = v65
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 164, 4))) = v65
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 172, 4))) = v62
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 6, 1))))
	v71 = v69 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 6, 1))) = uint8(v71)
	goto L10
L9:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L10:
	;
	F__Z20fsp_binlog_write_recP15chunk_data_baseP5mtr_thP7LF_PINS(m, v7+int32(8), v7+int32(748), v12, int32(255), v36)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L4
	} else {
		goto L11
	}
L11:
	;
	v82 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589512), int32(0), 8)))))
	F__ZN5mtr_t6commitEv(m, v12)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L4
	} else {
		goto L12
	}
L12:
	;
	F_lf_pinbox_put_pins(m, v36)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L4
	} else {
		goto L13
	}
L13:
	;
	F__Z24log_buffer_flush_to_diskb(m, int32(1))
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L4
	} else {
		goto L14
	}
L14:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589600, 0, 4)))
	F__ZN20fsp_binlog_page_fifo11flush_up_toEyj(m, v91, int64(0), int32(0))
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L4
	} else {
		goto L15
	}
L15:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589600, 0, 4)))
	F__ZN20fsp_binlog_page_fifo12do_fdatasyncEy(m, v97, int64(0))
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L4
	} else {
		goto L16
	}
L16:
	;
	v101 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 696, 8)))
	v103 = int32(3)
	v108 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, base.I32_wrap_i64(v82)&v103<<(uint(v103)%32), int32(27589568), 8)))))
	v114 = F___pthread_mutex_lock(m, int32(27589428))
	mBase = m.M
	v116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614384, 0, 8)))
	if base.Ui64(v101) <= base.Ui64(v116) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L3
L18:
	;
	v237 = F___pthread_mutex_unlock(m, int32(27589428))
	mBase = m.M
	goto L17
L19:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614400, 0, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614404, 0, 4)))
	if v119 != v121+int32(1024) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v127 = v119 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614400, 0, 4))) = v127
	v129 = v127
	goto L22
L21:
	;
	v129 = v119
	goto L22
L22:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614384, 0, 8))) = v101
	v137 = (v129 - int32(1)) & int32(1023) * int32(24)
	v139 = v137 + int32(27589800)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 8, 8))) = v82
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 8))) = v101
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+int32(27589816))), 0, 8))) = v108
	v147 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746192), int32(0), 8)))))
	if v129 == v121 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v226 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614376, 0, 8)))
	if v226 != int64(0) {
		goto L18
	} else {
		goto L40
	}
L24:
	;
	v154 = v121&int32(1023)*int32(24) + int32(27589800)
	v155 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 8)))
	if base.Ui64(v147) < base.Ui64(v155) {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v158 = v121 + int32(1)
	if v129 == v158 {
		v181 = v129
		v184 = v154
		goto L26
	} else {
		goto L27
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614404, 0, 4))) = v181
	v189 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589512), int32(0), 8)))))
	v190 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 8, 8)))
	if base.Ui64(v189) <= base.Ui64(v190+int64(1)) {
		goto L34
	} else {
		goto L35
	}
L27:
	;
	v164 = v158
	v166 = v154
	goto L28
L28:
	;
	v172 = v164&int32(1023)*int32(24) + int32(27589800)
	v173 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 8)))
	if base.Ui64(v147) < base.Ui64(v173) {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v181 = v129
	v184 = v172
	goto L26
L30:
	;
	v181 = v164
	v184 = v166
	goto L26
L31:
	;
	goto L32
L32:
	;
	v176 = v164 + int32(1)
	if v129 != v176 {
		v164 = v176
		v166 = v172
		goto L28
	} else {
		goto L33
	}
L33:
	;
	goto L29
L34:
	;
	v195 = int32(3)
	v199 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 16, 8)))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, base.I32_wrap_i64(v190)&v195<<(uint(v195)%32), int32(27589536), 8))), uint64(v199))
	v202 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 8, 8)))
	v203 = v202
	goto L36
L35:
	;
	v203 = v190
	goto L36
L36:
	;
	v205 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614392, 0, 8)))
	if v203 != v205 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v208 = int32(3)
	v211 = base.I32_wrap_i64(v205) & v208 << (uint(v208) % 32)
	v213 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v211, int32(27589568), 8)))))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v211, int32(27589536), 8))), uint64(v213))
	v217 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614392, 0, 8))) = v217
	goto L39
L38:
	;
	goto L39
L39:
	;
	v221 = F_pthread_cond_broadcast(m, int32(27589456))
	mBase = m.M
	v223 = F___pthread_mutex_unlock(m, int32(27589428))
	mBase = m.M
	goto L17
L40:
	;
	v230 = F_pthread_cond_signal(m, int32(27589456))
	mBase = m.M
	goto L18
L41:
	;
	return
L42:
	;
	{
		m.ExcTag = uint32(v247)
		m.ExcVals[0] = uint64(v248)
		m.ExcPending = 1
	}
	goto L41
L43:
	;
	m.G0 = v7 + int32(752)
	return
}
func F__ZL19btr_page_get_parentPtP16mem_block_info_tP9btr_cur_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v223 int32
	_ = v223
	var v235 int32
	_ = v235
	v5 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = l1
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 168, 4)))
	v25 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 64, 2))))
	v26 = int32(8)
	v30 = v25<<(uint(v26)%32) | int32(base.Ui32(v25)>>(uint(v26)%32))
	v33 = F__Z25dict_index_build_node_ptrPK12dict_index_tPKhmP16mem_block_info_tm(m, v18, v22, v5, l1, v30&int32(65535))
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	if v37 == int32(0) {
		v235 = v5
		goto L3
	} else {
		goto L4
	}
L3:
	;
	m.G0 = v15 + int32(16)
	return v235
L4:
	;
	v44 = l0
	v48 = v5
	v49 = v37
	v53 = v19
	goto L6
L5:
	;
	v138 = m.G1
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+int32(4))), 0, 4)))
	goto L23
L6:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v59 = v56 + v48<<(uint(int32(3))%32)
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4)))
	if int32(31) < v60 {
		v124 = v44
		v126 = v48
		v127 = v49
		v128 = v53
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v235 = int32(0)
	goto L3
L8:
	;
	goto L7
L9:
	;
	v130 = v126 + int32(1)
	if base.Ui32(v130) < base.Ui32(v127) {
		v44 = v124
		v48 = v130
		v49 = v127
		v53 = v128
		goto L6
	} else {
		goto L21
	}
L10:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	if v63 == int32(0) {
		v124 = v44
		v126 = v48
		v127 = v49
		v128 = v53
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	if v53 != v66 {
		v124 = v44
		v126 = v48
		v127 = v49
		v128 = v53
		goto L9
	} else {
		goto L12
	}
L12:
	;
	v68 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 10, 2))) = uint16(v68)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v63
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 2))) = uint16(v68)
	v79 = F__Z26page_cur_search_with_matchPK8dtuple_t15page_cur_mode_tPtS3_P10page_cur_tP8rtr_info(m, v33, int32(4), v15+int32(10), v15+int32(8), l2)
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L1
	} else {
		goto L13
	}
L13:
	;
	if v79 != 0 {
		v235 = v68
		goto L3
	} else {
		goto L14
	}
L14:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v86 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v81, v18, v44, int32(0), int32(-1), v15+int32(12))
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L1
	} else {
		goto L15
	}
L15:
	;
	v88 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 2, 2))))
	v90 = v88 - int32(1)
	if v90 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v94 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+v90<<(uint(int32(1))%32))), 4, 2))))
	v97 = v94 & int32(16383)
	goto L18
L17:
	;
	v97 = v68
	goto L18
L18:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97+v98)), 0, 4)))
	v106 = int32(8)
	v110 = int32(base.Ui32((v100^base.I32_rotr(v100, int32(16)))&int32(-16711936))>>(uint(v106)%32)) ^ base.I32_rotr(v100, v106)
	if v110 == v21 {
		goto L5
	} else {
		goto L19
	}
L19:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 168, 4)))
	v113 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 64, 2))))
	v114 = int32(8)
	if (v113<<(uint(v114)%32)|int32(base.Ui32(v113)>>(uint(v114)%32)))&int32(65535) == (v30+int32(1))&int32(65535) {
		goto L8
	} else {
		goto L20
	}
L20:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	v124 = v86
	v126 = int32(0)
	v127 = v122
	v128 = v110
	goto L9
L21:
	;
	goto L8
L22:
	;
	v235 = v86
	goto L3
L23:
	;
	v143 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v63, int32(164), 4)))))
	if v141 != v143 {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v145 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 160, 2))))
	if v145 != 0 {
		goto L22
	} else {
		goto L25
	}
L25:
	;
	v148 = base.AtomicRmwAdd32(m, v63, int32(156), int32(-2147483648))
	if v148 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v63+int32(32), v148)
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L1
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v153 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 162, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 160, 4))) = v153
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	if v158 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	goto L28
L30:
	;
	goto L22
L31:
	;
	goto L30
L32:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v163 = v158 << (uint(int32(3)) % 32)
	v164 = int32(8)
	v165 = v163 - v164
	if v165&v164 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4)))
	if v170 != v63 {
		goto L36
	} else {
		goto L37
	}
L34:
	;
	v183 = v161
	goto L35
L35:
	;
	if v165 == int32(0) {
		goto L31
	} else {
		goto L39
	}
L36:
	;
	v183 = v161 + int32(8)
	goto L35
L37:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 4, 4)))
	if v172&int32(4) == int32(0) {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 4, 4))) = v172 ^ int32(6)
	goto L36
L39:
	;
	v187 = v183
	goto L40
L40:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4)))
	if v192 != v63 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	goto L31
L42:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187+int32(8))), 0, 4)))
	if v208 != v63 {
		goto L45
	} else {
		goto L46
	}
L43:
	;
	v194 = int32(4)
	v195 = v187 + v194
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
	if v196&v194 == int32(0) {
		goto L42
	} else {
		goto L44
	}
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4))) = v196 ^ int32(6)
	goto L42
L45:
	;
	v223 = v187 + int32(16)
	if v223 != v161+v163 {
		v187 = v223
		goto L40
	} else {
		goto L48
	}
L46:
	;
	v211 = v187 + int32(12)
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 4)))
	if v212&int32(4) == int32(0) {
		goto L45
	} else {
		goto L47
	}
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 4))) = v212 ^ int32(6)
	goto L45
L48:
	;
	goto L41
}
func F__ZL19btr_pcur_open_levelP10btr_pcur_tmP5mtr_tP12dict_index_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v166 int32
	_ = v166
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v200 int32
	_ = v200
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v247 int32
	_ = v247
	v5 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(624)
	m.G0 = v16
	v18 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v18
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8))) = int64(4294967299)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 620, 4))) = v5
	v25 = int32(300)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 2))) = uint16(v25)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v32 = F__Z13btr_block_getRK12dict_index_tj14rw_lock_type_tP5mtr_tP7dberr_tPb(m, l3, v27, v18, l2, v16+int32(12), v5)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v16 + int32(624)
	return v247
L2:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 620, 4)))
	if v190 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L3:
	;
	return int32(0)
L4:
	;
	if v32 == int32(0) {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v45 = v32
	v47 = int32(-1)
	v50 = v16 + int32(16)
	goto L6
L6:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 168, 4)))
	v55 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 64, 2))))
	v56 = int32(8)
	v62 = (v55<<(uint(v56)%32) | int32(base.Ui32(v55)>>(uint(v56)%32))) & int32(65535)
	if v47 == int32(-1) {
		goto L11
	} else {
		goto L12
	}
L7:
	;
	goto L2
L8:
	;
	v137 = v109 + v98
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
	v139 = int32(0)
	v144 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v137, l3, v50, v139, int32(-1), v16+int32(620))
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L3
	} else {
		goto L28
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = int32(37)
	goto L2
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v45
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 168, 4)))
	v76 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 42, 1))))
	if int32(0) <= v76 {
		goto L17
	} else {
		goto L18
	}
L11:
	;
	if base.Ui32(l1) <= base.Ui32(v62) {
		v71 = v62
		goto L10
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	if v62 != v47 {
		goto L9
	} else {
		goto L15
	}
L14:
	;
	v247 = int32(37)
	goto L1
L15:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 4)))
	if v68 != int32(-1) {
		goto L9
	} else {
		goto L16
	}
L16:
	;
	v71 = v47
	goto L10
L17:
	;
	v79 = int32(101)
	goto L19
L18:
	;
	v79 = int32(99)
	goto L19
L19:
	;
	v80 = v73 + v79
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v80
	if l1 == v71 {
		goto L2
	} else {
		goto L20
	}
L20:
	;
	v85 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80-int32(2))), 0, 2))))
	v86 = int32(8)
	v92 = (v85<<(uint(v86)%32) | int32(base.Ui32(v85)>>(uint(v86)%32))) & int32(65535)
	v94 = int32(0)
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v98 = (v94 - v96) & v80
	v99 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 42, 1))))
	if v99 < v94 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	goto L9
L22:
	;
	if v85 == int32(0) {
		goto L21
	} else {
		goto L25
	}
L23:
	;
	v109 = v92
	v110 = int32(116)
	goto L24
L24:
	;
	if base.Ui32(v109) < base.Ui32(v110) {
		goto L21
	} else {
		goto L26
	}
L25:
	;
	v109 = (v96 - int32(1)) & (v92 + v80)
	v110 = int32(112)
	goto L24
L26:
	;
	v114 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98+int32(40))), 0, 2))))
	v115 = int32(8)
	if base.Ui32(v109) <= base.Ui32((v114<<(uint(v115)%32)|int32(base.Ui32(v114)>>(uint(v115)%32)))&int32(65535)) {
		goto L8
	} else {
		goto L27
	}
L27:
	;
	goto L21
L28:
	;
	v146 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 2, 2))))
	v148 = v146 - int32(1)
	if v148 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v152 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+v148<<(uint(int32(1))%32))), 4, 2))))
	v155 = v152 & int32(16383)
	goto L31
L30:
	;
	v155 = v139
	goto L31
L31:
	;
	v156 = int32(1)
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158+v155)), 0, 4)))
	v166 = int32(8)
	v175 = F__Z13btr_block_getRK12dict_index_tj14rw_lock_type_tP5mtr_tP7dberr_tPb(m, l3, int32(base.Ui32((v160^base.I32_rotr(v160, int32(16)))&int32(-16711936))>>(uint(v166)%32))^base.I32_rotr(v160, v166), v156, l2, v16+int32(12), int32(0))
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L3
	} else {
		goto L32
	}
L32:
	;
	if v175 != 0 {
		v45 = v175
		v47 = v71 - v156
		v50 = v144
		goto L6
	} else {
		goto L33
	}
L33:
	;
	goto L7
L34:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	if base.Ui32(int32(2)) <= base.Ui32(v225) {
		goto L41
	} else {
		goto L42
	}
L35:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 8, 4)))
	if v193 == int32(0) {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v200 = v193
	goto L37
L37:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v190, v200)
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L3
	} else {
		goto L39
	}
L38:
	;
	goto L34
L39:
	;
	if v209 != 0 {
		v200 = v209
		goto L37
	} else {
		goto L40
	}
L40:
	;
	goto L38
L41:
	;
	v228 = int32(1)
	F__ZN5mtr_t21rollback_to_savepointEmm(m, l2, v228, v225-v228)
	mBase = m.M
	v232 = m.ExcPending
	if v232 != 0 {
		goto L3
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	v247 = v233
	goto L1
L44:
	;
	goto L43
}
func F__ZL19buf_page_create_low9page_id_tmP5mtr_tP11buf_block_t(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v61 int64
	_ = v61
	var v63 int32
	_ = v63
	var v81 int32
	_ = v81
	var v98 int32
	_ = v98
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v230 int64
	_ = v230
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v283 int32
	_ = v283
	var v291 int32
	_ = v291
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v328 int32
	_ = v328
	var v343 int64
	_ = v343
	var v346 int32
	_ = v346
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v392 int32
	_ = v392
	var v397 int32
	_ = v397
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v431 int32
	_ = v431
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v444 int32
	_ = v444
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v479 int32
	_ = v479
	var v483 int32
	_ = v483
	var v488 int32
	_ = v488
	var v493 int32
	_ = v493
	var v497 int32
	_ = v497
	var v502 int32
	_ = v502
	var v504 int32
	_ = v504
	var v509 int32
	_ = v509
	var v517 int32
	_ = v517
	var v520 int32
	_ = v520
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v526 int32
	_ = v526
	var v527 int64
	_ = v527
	var v529 int32
	_ = v529
	var v540 int32
	_ = v540
	var v547 int32
	_ = v547
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v568 int32
	_ = v568
	var v572 int32
	_ = v572
	var v577 int32
	_ = v577
	var v580 int32
	_ = v580
	var v592 int32
	_ = v592
	var v595 int32
	_ = v595
	var v600 int32
	_ = v600
	var v602 int32
	_ = v602
	var v611 int32
	_ = v611
	var v614 int32
	_ = v614
	var v617 int32
	_ = v617
	var v619 int32
	_ = v619
	var v624 int32
	_ = v624
	var v634 int32
	_ = v634
	var v640 int32
	_ = v640
	var v656 int32
	_ = v656
	var v659 int32
	_ = v659
	var v661 int32
	_ = v661
	var v666 int32
	_ = v666
	var v681 int32
	_ = v681
	var v688 int32
	_ = v688
	var v690 int32
	_ = v690
	var v692 int32
	_ = v692
	var v697 int32
	_ = v697
	var v699 int32
	_ = v699
	var v701 int32
	_ = v701
	var v704 int32
	_ = v704
	var v706 int32
	_ = v706
	var v709 int32
	_ = v709
	var v711 int32
	_ = v711
	var v730 int32
	_ = v730
	var v733 int32
	_ = v733
	var v736 int32
	_ = v736
	var v740 int32
	_ = v740
	var v744 int32
	_ = v744
	var v747 int64
	_ = v747
	var v751 int32
	_ = v751
	v12 = m.G0
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742312, 0, 4)))
	v24 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18742308), int32(0), 4)))))
	v25 = base.I32_rem_u_s(base.I32_wrap_i64(l0)+base.I32_wrap_i64(int64(base.Ui64(l0)>>(uint(int64(32))%64)))*int32(1048577), v24)
	v26 = int32(2)
	v30 = base.I32_div_u_s(v25, int32(15))
	v35 = v14 + v25<<(uint(v26)%32) + v30<<(uint(v26)%32) + int32(4)
	goto L3
L1:
	;
	F__ZN8sux_lockI14ssux_lock_implILb1EEE4freeEv(m, v176)
	mBase = m.M
	v736 = m.ExcPending
	if v736 != 0 {
		goto L174
	} else {
		goto L177
	}
L2:
	;
	F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t(m, v54, int32(0))
	mBase = m.M
	v733 = m.ExcPending
	if v733 != 0 {
		goto L174
	} else {
		goto L176
	}
L3:
	;
	goto L12
L5:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v730 = m.ExcPending
	if v730 != 0 {
		goto L174
	} else {
		goto L175
	}
L6:
	;
	v540 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v54, int32(180), 4)))))
	if base.Ui32(v540) < base.Ui32(int32(1073741824)) {
		goto L130
	} else {
		goto L131
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 160, 4))) = int32(1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v54, int32(164), 4))), uint32(v180))
	goto L6
L8:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = l0
	v343 = int64(0)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l3, int32(16), 8))), uint64(v343))
	v346 = int32(0)
	base.AtomicStore32_16(m, l3, int32(30), v346)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 176, 2))) = uint16(v346)
	base.AtomicStore32_16(m, l3, int32(178), v98)
	v353 = int32(1610612737)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l3, int32(180), 4))), uint32(v353))
	v356 = m.G1
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356+int32(4))), 0, 4)))
	goto L89
L9:
	;
	goto L79
L10:
	;
	v261 = v116
	goto L69
L11:
	;
	v240 = F___pthread_mutex_unlock(m, int32(18742272))
	mBase = m.M
	v243 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v54, int32(180), 4)))))
	if base.Ui32(v243) < base.Ui32(int32(1073741824)) {
		goto L66
	} else {
		goto L67
	}
L12:
	;
	v48 = F___pthread_mutex_lock(m, int32(18742272))
	mBase = m.M
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	if v49 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v238 = F___pthread_mutex_lock(m, int32(18742272))
	mBase = m.M
	goto L6
L14:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	if v119 != 0 {
		goto L31
	} else {
		goto L32
	}
L15:
	;
	v54 = v49
	goto L18
L16:
	;
	goto L17
L17:
	;
	if l1 != 0 {
		goto L22
	} else {
		goto L23
	}
L18:
	;
	v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 8)))
	if v61 == l0 {
		goto L14
	} else {
		goto L20
	}
L19:
	;
	goto L17
L20:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 4)))
	if v63 != 0 {
		v54 = v63
		goto L18
	} else {
		goto L21
	}
L21:
	;
	goto L19
L22:
	;
	v81 = int32(1)
	goto L25
L23:
	;
	v98 = int32(0)
	goto L24
L24:
	;
	v105 = v35 & int32(-64)
	v106 = int32(0)
	v109 = base.AtomicRmwCmpxchg32(m, v105, v106, v106, int32(-2147483648))
	if v109 == v106 {
		goto L8
	} else {
		goto L28
	}
L25:
	;
	if base.Ui32(int32(512)<<(uint(v81)%32)) < base.Ui32(l1) {
		v81 = v81 + int32(1)
		goto L25
	} else {
		goto L27
	}
L26:
	;
	v98 = v81
	goto L24
L27:
	;
	goto L26
L28:
	;
	v113 = int32(0)
	v114 = base.AtomicRmwOr32(m, v105, v113, int32(1073741824))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744948, 0, 4)))
	if v116 == v113 {
		goto L9
	} else {
		goto L29
	}
L29:
	;
	goto L10
L30:
	;
	if v171 != 0 {
		goto L11
	} else {
		goto L40
	}
L31:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v128 = v122
	v130 = v119 << (uint(int32(3)) % 32)
	goto L34
L32:
	;
	goto L33
L33:
	;
	v171 = int32(0)
	goto L30
L34:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	if v134 != v54 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	goto L33
L36:
	;
	v144 = int32(8)
	v147 = v130 - v144
	if v147 != 0 {
		v128 = v128 + v144
		v130 = v147
		goto L34
	} else {
		goto L39
	}
L37:
	;
	v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+int32(4))), 0, 1))))
	if v138&int32(2) == int32(0) {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	v171 = int32(1)
	goto L30
L39:
	;
	goto L35
L40:
	;
	v174 = base.AtomicRmwAdd32(m, v54, int32(180), int32(1))
	v176 = v54 + int32(32)
	v177 = m.G1
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177+int32(4))), 0, 4)))
	goto L41
L41:
	;
	v182 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v54, int32(164), 4)))))
	if v180 == v182 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 160, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 160, 4))) = v184 + int32(1)
	goto L6
L43:
	;
	goto L44
L44:
	;
	v188 = int32(0)
	v191 = base.AtomicRmwCmpxchg32(m, v176, v188, v188, int32(3))
	if v191 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v206 = F___pthread_mutex_unlock(m, int32(18742272))
	mBase = m.M
	v208 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v54, int32(164), 4)))))
	if v180 == v208 {
		goto L51
	} else {
		goto L52
	}
L46:
	;
	v192 = int32(0)
	v195 = base.AtomicRmwCmpxchg32(m, v54, int32(156), v192, int32(-2147483648))
	if v195 == v192 {
		goto L7
	} else {
		goto L47
	}
L47:
	;
	v198 = int32(3)
	v200 = base.AtomicRmwSub32(m, v176, int32(0), v198)
	if v200 == v198 {
		goto L45
	} else {
		goto L48
	}
L48:
	;
	F__ZN14srw_mutex_implILb1EE4wakeEv(m, v176)
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L5
	} else {
		goto L49
	}
L49:
	;
	goto L45
L50:
	;
	v230 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 8)))
	if l0 != v230 {
		goto L62
	} else {
		goto L63
	}
L51:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 160, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 160, 4))) = v210 + int32(1)
	goto L50
L52:
	;
	goto L53
L53:
	;
	v214 = int32(0)
	v217 = base.AtomicRmwCmpxchg32(m, v176, v214, v214, int32(3))
	if v217 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v176)
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L5
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	v222 = base.AtomicRmwOr32(m, v54, int32(156), int32(-2147483648))
	if v222 != 0 {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	goto L56
L58:
	;
	F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v176, v222)
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L5
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 160, 4))) = int32(1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v54, int32(164), 4))), uint32(v180))
	goto L50
L61:
	;
	goto L60
L62:
	;
	v234 = base.AtomicRmwSub32(m, v54, int32(180), int32(1))
	F__ZN8sux_lockI14ssux_lock_implILb1EEE8x_unlockEb(m, v176)
	mBase = m.M
	v236 = m.ExcPending
	if v236 != 0 {
		goto L5
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	goto L13
L65:
	;
	goto L12
L66:
	;
	v250 = int32(1610612733)
	goto L68
L67:
	;
	v250 = v243&int32(-536870912) ^ int32(1610612736)
	goto L68
L68:
	;
	v252 = base.AtomicRmwAdd32(m, v54, int32(180), v250)
	return v54
L69:
	;
	v265 = int32(1073741824)
	v268 = base.AtomicRmwCmpxchg32(m, v105, int32(0), v265, int32(-2147483648))
	v270 = base.B2i32(v268 == v265)
	if v268 == v265 {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	goto L9
L71:
	;
	if v268 == v265 {
		goto L8
	} else {
		goto L74
	}
L72:
	;
	if v268&int32(1073741824) != 0 {
		goto L71
	} else {
		goto L73
	}
L73:
	;
	v275 = base.AtomicRmwOr32(m, v105, int32(0), int32(1073741824))
	goto L71
L74:
	;
	v277 = v261 - int32(1)
	v283 = int32(-200)
	goto L75
L75:
	;
	v291 = v283 + int32(10)
	if v291 != 0 {
		v283 = v291
		goto L75
	} else {
		goto L77
	}
L76:
	;
	if v277 != 0 {
		v261 = v277
		goto L69
	} else {
		goto L78
	}
L77:
	;
	goto L76
L78:
	;
	goto L70
L79:
	;
	goto L81
L80:
	;
	goto L8
L81:
	;
	F_sched_yield(m)
	mBase = m.M
	goto L82
L82:
	;
	v318 = int32(1073741824)
	v321 = base.AtomicRmwCmpxchg32(m, v105, int32(0), v318, int32(-2147483648))
	v323 = base.B2i32(v321 == v318)
	if v321 == v318 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	if v323 == int32(0) {
		goto L79
	} else {
		goto L87
	}
L85:
	;
	if v321&int32(1073741824) != 0 {
		goto L84
	} else {
		goto L86
	}
L86:
	;
	v328 = base.AtomicRmwOr32(m, v105, int32(0), int32(1073741824))
	goto L84
L87:
	;
	goto L80
L88:
	;
	v392 = v35
	goto L101
L89:
	;
	v361 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l3, int32(164), 4)))))
	if v359 == v361 {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 160, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 160, 4))) = v363 + int32(1)
	goto L88
L91:
	;
	goto L92
L92:
	;
	v368 = l3 + int32(32)
	v369 = int32(0)
	v372 = base.AtomicRmwCmpxchg32(m, v368, v369, v369, int32(3))
	if v372 != 0 {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v368)
	mBase = m.M
	v374 = m.ExcPending
	if v374 != 0 {
		goto L5
	} else {
		goto L96
	}
L94:
	;
	goto L95
L95:
	;
	v377 = base.AtomicRmwOr32(m, l3, int32(156), int32(-2147483648))
	if v377 != 0 {
		goto L97
	} else {
		goto L98
	}
L96:
	;
	goto L95
L97:
	;
	F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v368, v377)
	mBase = m.M
	v379 = m.ExcPending
	if v379 != 0 {
		goto L5
	} else {
		goto L100
	}
L98:
	;
	goto L99
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 160, 4))) = int32(1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l3, int32(164), 4))), uint32(v359))
	goto L88
L100:
	;
	goto L99
L101:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 0, 4)))
	if v397 != 0 {
		v392 = v397 + int32(8)
		goto L101
	} else {
		goto L103
	}
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 0, 4))) = l3
	v402 = int32(0)
	v403 = base.AtomicRmwSub32(m, v105, v402, int32(-2147483648))
	F__Z17buf_LRU_add_blockP10buf_page_tb(m, l3, v402)
	mBase = m.M
	v406 = m.ExcPending
	if v406 != 0 {
		goto L5
	} else {
		goto L104
	}
L103:
	;
	goto L102
L104:
	;
	if l1 != 0 {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v407 = int32(0)
	if base.Ui32(int32(1025)) <= base.Ui32(l1) {
		goto L108
	} else {
		goto L109
	}
L106:
	;
	goto L107
L107:
	;
	v456 = int32(18742064)
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742064, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742064, 0, 4))) = v458 + int32(1)
	v463 = F___pthread_mutex_unlock(m, int32(18742272))
	mBase = m.M
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	if base.Ui32(v465) <= base.Ui32(v464) {
		goto L116
	} else {
		goto L117
	}
L108:
	;
	v415 = v407
	v417 = int32(1024)
	goto L111
L109:
	;
	v431 = v407
	goto L110
L110:
	;
	v439 = F__Z19buf_buddy_alloc_lowmPb(m, v431, int32(0))
	mBase = m.M
	v440 = m.ExcPending
	if v440 != 0 {
		goto L5
	} else {
		goto L114
	}
L111:
	;
	v422 = int32(1)
	v423 = v415 + v422
	v425 = v417 << (uint(v422) % 32)
	if base.Ui32(v425) < base.Ui32(l1) {
		v415 = v423
		v417 = v425
		goto L111
	} else {
		goto L113
	}
L112:
	;
	v431 = v423
	goto L110
L113:
	;
	goto L112
L114:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 172, 4))) = v439
	F__Z23buf_unzip_LRU_add_blockP11buf_block_tm(m, l3, int32(0))
	mBase = m.M
	v444 = m.ExcPending
	if v444 != 0 {
		goto L5
	} else {
		goto L115
	}
L115:
	;
	goto L107
L116:
	;
	F__ZN17small_vector_base9grow_by_1EPvm(m, l2+int32(20), l2+int32(32), int32(8))
	mBase = m.M
	v473 = m.ExcPending
	if v473 != 0 {
		goto L5
	} else {
		goto L119
	}
L117:
	;
	v475 = v464
	goto L118
L118:
	;
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v479 = v476 + v475<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 4, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 0, 4))) = l3
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v483 + int32(1)
	v488 = base.AtomicLoad32_16u(m, l3, int32(30))
	if v488 == int32(0) {
		goto L120
	} else {
		goto L121
	}
L119:
	;
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	v475 = v474
	goto L118
L120:
	;
	v493 = base.AtomicLoad32_16u(m, int32(18742208), int32(0))
	base.AtomicStore32_16(m, l3, int32(30), v493)
	goto L122
L121:
	;
	goto L122
L122:
	;
	v497 = base.AtomicLoad32_16u(m, l3, int32(178))
	if v497&int32(16) != 0 {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 168, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 8, 8))) = int64(-1)
	v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 168, 4)))
	v524 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523)), 24, 2))) = uint16(v524)
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 168, 4)))
	v527 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 26, 8))) = v527
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 168, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 16, 8))) = v527
	return l3
L124:
	;
	v502 = base.AtomicLoad32_16u(m, int32(18742210), int32(0))
	if v502 != 0 {
		goto L125
	} else {
		goto L126
	}
L125:
	;
	v504 = base.AtomicLoad32_16u(m, l3, int32(30))
	if v504 == int32(0) {
		goto L123
	} else {
		goto L128
	}
L126:
	;
	goto L127
L127:
	;
	v517 = base.AtomicRmwOr32_16u(m, l3, int32(178), int32(16))
	goto L123
L128:
	;
	v509 = base.AtomicLoad32_16u(m, int32(18742208), int32(0))
	if base.Ui32((v509-v504)&int32(65535)) <= base.Ui32(v502) {
		goto L123
	} else {
		goto L129
	}
L129:
	;
	goto L127
L130:
	;
	v547 = int32(1610612733)
	goto L132
L131:
	;
	v547 = v540&int32(-536870912) ^ int32(1610612736)
	goto L132
L132:
	;
	v549 = base.AtomicRmwAdd32(m, v54, int32(180), v547)
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 168, 4)))
	if v550 != 0 {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	v552 = F___pthread_mutex_unlock(m, int32(18742272))
	mBase = m.M
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	if base.Ui32(v554) <= base.Ui32(v553) {
		goto L136
	} else {
		goto L137
	}
L134:
	;
	goto L135
L135:
	;
	v580 = v35 & int32(-64)
	goto L141
L136:
	;
	F__ZN17small_vector_base9grow_by_1EPvm(m, l2+int32(20), l2+int32(32), int32(8))
	mBase = m.M
	v562 = m.ExcPending
	if v562 != 0 {
		goto L5
	} else {
		goto L139
	}
L137:
	;
	v564 = v553
	goto L138
L138:
	;
	v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v568 = v565 + v564<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568)), 4, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568)), 0, 4))) = v54
	v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v572 + int32(1)
	v577 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v54, int32(216), 4)))))
	if v577 != 0 {
		goto L2
	} else {
		goto L140
	}
L139:
	;
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	v564 = v563
	goto L138
L140:
	;
	return v54
L141:
	;
	v592 = int32(0)
	v595 = base.AtomicRmwCmpxchg32(m, v580, v592, v592, int32(-2147483648))
	if v595 == v592 {
		goto L143
	} else {
		goto L144
	}
L142:
	;
	v690 = F___pthread_mutex_lock(m, int32(18742528))
	mBase = m.M
	F__ZL12buf_relocateP10buf_page_tS0_(m, v54, l3)
	mBase = m.M
	v692 = m.ExcPending
	if v692 != 0 {
		goto L5
	} else {
		goto L169
	}
L143:
	;
	v681 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v54, int32(180), 4)))))
	if v681&int32(536870911) != int32(1) {
		goto L166
	} else {
		goto L167
	}
L144:
	;
	v600 = base.AtomicRmwOr32(m, v580, int32(0), int32(1073741824))
	v602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744948, 0, 4)))
	v611 = v602
	goto L145
L145:
	;
	if v611 != 0 {
		goto L147
	} else {
		goto L148
	}
L146:
	;
	goto L157
L147:
	;
	v614 = int32(1073741824)
	v617 = base.AtomicRmwCmpxchg32(m, v580, int32(0), v614, int32(-2147483648))
	v619 = base.B2i32(v617 == v614)
	if v617 == v614 {
		goto L150
	} else {
		goto L151
	}
L148:
	;
	goto L149
L149:
	;
	goto L146
L150:
	;
	if v617 == v614 {
		goto L143
	} else {
		goto L153
	}
L151:
	;
	if v617&int32(1073741824) != 0 {
		goto L150
	} else {
		goto L152
	}
L152:
	;
	v624 = base.AtomicRmwOr32(m, v580, int32(0), int32(1073741824))
	goto L150
L153:
	;
	v634 = int32(-200)
	goto L154
L154:
	;
	v640 = v634 + int32(10)
	if v640 != 0 {
		v634 = v640
		goto L154
	} else {
		goto L156
	}
L155:
	;
	v611 = v611 - int32(1)
	goto L145
L156:
	;
	goto L155
L157:
	;
	goto L159
L158:
	;
	goto L143
L159:
	;
	F_sched_yield(m)
	mBase = m.M
	goto L160
L160:
	;
	v656 = int32(1073741824)
	v659 = base.AtomicRmwCmpxchg32(m, v580, int32(0), v656, int32(-2147483648))
	v661 = base.B2i32(v659 == v656)
	if v659 == v656 {
		goto L162
	} else {
		goto L163
	}
L162:
	;
	if v661 == int32(0) {
		goto L157
	} else {
		goto L165
	}
L163:
	;
	if v659&int32(1073741824) != 0 {
		goto L162
	} else {
		goto L164
	}
L164:
	;
	v666 = base.AtomicRmwOr32(m, v580, int32(0), int32(1073741824))
	goto L162
L165:
	;
	goto L158
L166:
	;
	v688 = base.AtomicRmwSub32(m, v580, int32(0), int32(-2147483648))
	goto L141
L167:
	;
	goto L168
L168:
	;
	goto L142
L169:
	;
	F__ZN8sux_lockI14ssux_lock_implILb1EEE6x_lockEb(m, l3+int32(32), int32(0))
	mBase = m.M
	v697 = m.ExcPending
	if v697 != 0 {
		goto L5
	} else {
		goto L170
	}
L170:
	;
	F__Z32buf_flush_relocate_on_flush_listP10buf_page_tS0_(m, v54, l3)
	mBase = m.M
	v699 = m.ExcPending
	if v699 != 0 {
		goto L5
	} else {
		goto L171
	}
L171:
	;
	v701 = F___pthread_mutex_unlock(m, int32(18742528))
	mBase = m.M
	F__Z23buf_unzip_LRU_add_blockP11buf_block_tm(m, l3, int32(0))
	mBase = m.M
	v704 = m.ExcPending
	if v704 != 0 {
		goto L5
	} else {
		goto L172
	}
L172:
	;
	v706 = F___pthread_mutex_unlock(m, int32(18742272))
	mBase = m.M
	v709 = base.AtomicRmwSub32(m, v580, int32(0), int32(-2147483648))
	F__ZN8sux_lockI14ssux_lock_implILb1EEE8x_unlockEb(m, v176)
	mBase = m.M
	v711 = m.ExcPending
	if v711 != 0 {
		goto L5
	} else {
		goto L173
	}
L173:
	;
	goto L1
L174:
	;
	return int32(0)
L175:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L176:
	;
	return v54
L177:
	;
	if v54 == int32(0) {
		goto L179
	} else {
		goto L180
	}
L178:
	;
	F__ZN5mtr_t9memo_pushEP11buf_block_t15mtr_memo_type_t(m, l2, l3, int32(2))
	mBase = m.M
	v751 = m.ExcPending
	if v751 != 0 {
		goto L174
	} else {
		goto L182
	}
L179:
	;
	F_dlfree(m, v54)
	mBase = m.M
	goto L178
L180:
	;
	v740 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v740 == int32(0) {
		goto L179
	} else {
		goto L181
	}
L181:
	;
	v744 = F_malloc_usable_size(m, v54)
	mBase = m.M
	v747 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v744))
	goto L179
L182:
	;
	return l3
}
func F__ZL19cost_for_index_readPK3THDPK5TABLEjyb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int64
	_ = v14
	var v17 int64
	_ = v17
	var v20 int64
	_ = v20
	var v21 int64
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v36, v36__h uint64
	_, _ = v36, v36__h
	var v39, v39__h uint64
	_, _ = v39, v39__h
	var v42 int32
	_ = v42
	var v43 float64
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int64
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int64
	_ = v54
	var v55 int32
	_ = v55
	var v56 int64
	_ = v56
	var v60 int64
	_ = v60
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v73, v73__h uint64
	_, _ = v73, v73__h
	var v76, v76__h uint64
	_, _ = v76, v76__h
	var v79 int32
	_ = v79
	var v80 float64
	_ = v80
	var v85 int64
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int64
	_ = v88
	var v91 int64
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int64
	_ = v94
	var v95 int64
	_ = v95
	var v103 int32
	_ = v103
	var v104, v104__h uint64
	_, _ = v104, v104__h
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 float64
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int64
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int64
	_ = v120
	var v121 int32
	_ = v121
	var v124 int64
	_ = v124
	var v127 int32
	_ = v127
	var v128 float64
	_ = v128
	var v129 float64
	_ = v129
	var v132 float64
	_ = v132
	var v136 int64
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int64
	_ = v139
	var v142 int64
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int64
	_ = v145
	var v146 int64
	_ = v146
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int64
	_ = v150
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int64
	_ = v155
	var v156 int32
	_ = v156
	var v157 int64
	_ = v157
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = int64(1)
	if base.Ui64(l4) <= base.Ui64(v14) {
		v17 = v14
	} else {
		v17 = l4
	}
	v20 = base.I64_extend_i32_u(l5 ^ int32(1))
	v21 = base.I64_extend_i32_u(l1)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 112, 4)))
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+l3*int32(120))), 9, 1))))
	if v28&int32(2) != 0 {
		F__ZN7handler25ha_keyread_clustered_timeEjmyy(m, v12, v22, l3, int32(1), v17+v20, int64(0))
		mBase = m.M
		v35 = int32(0)
		v39, v39__h = 0x0, 0x0
		base.Simd_p_fx832(m, v12, l0, v39, v39__h)
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 120, 4)))
		v43 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 56, 8)))
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = base.F64_mul(v43, base.F64_convert_i64_u(v17))
		v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
		v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 60, 4)))
		v49 = m.T0[v48].(func(*base.Module, int32) int64)(m, v22)
		mBase = m.M
		v50 = m.ExcPending
		if v50 != 0 {
			return
		} else {
			if base.Ui64(v49) < base.Ui64(v21) {
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 60, 4)))
				v54 = m.T0[v53].(func(*base.Module, int32) int64)(m, v22)
				mBase = m.M
				v55 = m.ExcPending
				if v55 != 0 {
					return
				} else {
					v56 = v54
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v56
					m.G0 = v12 + int32(16)
					return
				}
			} else {
				v56 = v21
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v56
				m.G0 = v12 + int32(16)
				return
			}
		}
	} else {
		v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 56, 8)))
		if int64(base.Ui64(v60)>>(uint(base.I64_extend_i32_u(l3))%64))&int64(1) == int64(0) {
			F__ZN7handler15ha_keyread_timeEjmyy(m, v12, v22, l3, int32(1), v17+v20, int64(0))
			mBase = m.M
			v103 = int32(0)
			v104, v104__h = base.Simd_p_fx119(m, v12, v103, l0)
			v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
			v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 80, 4)))
			m.T0[v108].(func(*base.Module, int32, int32, int64))(m, v12, v22, v17)
			mBase = m.M
			v110 = m.ExcPending
			if v110 != 0 {
				return
			} else {
				v111 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8)))
				v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
				v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 60, 4)))
				v114 = m.T0[v113].(func(*base.Module, int32) int64)(m, v22)
				mBase = m.M
				v115 = m.ExcPending
				if v115 != 0 {
					return
				} else {
					if base.F64_gt(v111, base.F64_convert_i64_u(v114)) != 0 {
						v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
						v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 60, 4)))
						v120 = m.T0[v119].(func(*base.Module, int32) int64)(m, v22)
						mBase = m.M
						v121 = m.ExcPending
						if v121 != 0 {
							return
						} else {
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = base.F64_convert_i64_u(v120)
							v124 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v124
							v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 120, 4)))
							v128 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 64, 8)))
							v129 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 56, 8)))
							v132 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8)))
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = base.F64_add(base.F64_mul(base.F64_convert_i64_u(v17), base.F64_add(v128, v129)), v132)
							v136 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 192, 8)))
							v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
							v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 64, 4)))
							v139 = m.T0[v138].(func(*base.Module, int32, int32, int32, int64) int64)(m, v22, l3, int32(1), v136)
							mBase = m.M
							if base.Ui64(v139) < base.Ui64(v21) {
								v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 192, 8)))
								v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
								v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 64, 4)))
								v145 = m.T0[v144].(func(*base.Module, int32, int32, int32, int64) int64)(m, v22, l3, int32(1), v142)
								mBase = m.M
								v146 = v145
							} else {
								v146 = v21
							}
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v146
							v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
							v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 60, 4)))
							v150 = m.T0[v149].(func(*base.Module, int32) int64)(m, v22)
							mBase = m.M
							v151 = m.ExcPending
							if v151 != 0 {
								return
							} else {
								if base.Ui64(v150) < base.Ui64(v21) {
									v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
									v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 60, 4)))
									v155 = m.T0[v154].(func(*base.Module, int32) int64)(m, v22)
									mBase = m.M
									v156 = m.ExcPending
									if v156 != 0 {
										return
									} else {
										v157 = v155
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = int64(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v157
										m.G0 = v12 + int32(16)
										return
									}
								} else {
									v157 = v21
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = int64(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v157
									m.G0 = v12 + int32(16)
									return
								}
							}
						}
					} else {
						v124 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v124
						v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 120, 4)))
						v128 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 64, 8)))
						v129 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 56, 8)))
						v132 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8)))
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = base.F64_add(base.F64_mul(base.F64_convert_i64_u(v17), base.F64_add(v128, v129)), v132)
						v136 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 192, 8)))
						v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
						v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 64, 4)))
						v139 = m.T0[v138].(func(*base.Module, int32, int32, int32, int64) int64)(m, v22, l3, int32(1), v136)
						mBase = m.M
						if base.Ui64(v139) < base.Ui64(v21) {
							v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 192, 8)))
							v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
							v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 64, 4)))
							v145 = m.T0[v144].(func(*base.Module, int32, int32, int32, int64) int64)(m, v22, l3, int32(1), v142)
							mBase = m.M
							v146 = v145
						} else {
							v146 = v21
						}
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v146
						v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
						v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 60, 4)))
						v150 = m.T0[v149].(func(*base.Module, int32) int64)(m, v22)
						mBase = m.M
						v151 = m.ExcPending
						if v151 != 0 {
							return
						} else {
							if base.Ui64(v150) < base.Ui64(v21) {
								v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
								v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 60, 4)))
								v155 = m.T0[v154].(func(*base.Module, int32) int64)(m, v22)
								mBase = m.M
								v156 = m.ExcPending
								if v156 != 0 {
									return
								} else {
									v157 = v155
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = int64(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v157
									m.G0 = v12 + int32(16)
									return
								}
							} else {
								v157 = v21
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = int64(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v157
								m.G0 = v12 + int32(16)
								return
							}
						}
					}
				}
			}
		} else {
			v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 518, 1))))
			if v67 != 0 {
				F__ZN7handler15ha_keyread_timeEjmyy(m, v12, v22, l3, int32(1), v17+v20, int64(0))
				mBase = m.M
				v103 = int32(0)
				v104, v104__h = base.Simd_p_fx119(m, v12, v103, l0)
				v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
				v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 80, 4)))
				m.T0[v108].(func(*base.Module, int32, int32, int64))(m, v12, v22, v17)
				mBase = m.M
				v110 = m.ExcPending
				if v110 != 0 {
					return
				} else {
					v111 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8)))
					v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
					v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 60, 4)))
					v114 = m.T0[v113].(func(*base.Module, int32) int64)(m, v22)
					mBase = m.M
					v115 = m.ExcPending
					if v115 != 0 {
						return
					} else {
						if base.F64_gt(v111, base.F64_convert_i64_u(v114)) != 0 {
							v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
							v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 60, 4)))
							v120 = m.T0[v119].(func(*base.Module, int32) int64)(m, v22)
							mBase = m.M
							v121 = m.ExcPending
							if v121 != 0 {
								return
							} else {
								*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = base.F64_convert_i64_u(v120)
								v124 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v124
								v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 120, 4)))
								v128 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 64, 8)))
								v129 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 56, 8)))
								v132 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8)))
								*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = base.F64_add(base.F64_mul(base.F64_convert_i64_u(v17), base.F64_add(v128, v129)), v132)
								v136 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 192, 8)))
								v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
								v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 64, 4)))
								v139 = m.T0[v138].(func(*base.Module, int32, int32, int32, int64) int64)(m, v22, l3, int32(1), v136)
								mBase = m.M
								if base.Ui64(v139) < base.Ui64(v21) {
									v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 192, 8)))
									v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
									v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 64, 4)))
									v145 = m.T0[v144].(func(*base.Module, int32, int32, int32, int64) int64)(m, v22, l3, int32(1), v142)
									mBase = m.M
									v146 = v145
								} else {
									v146 = v21
								}
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v146
								v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
								v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 60, 4)))
								v150 = m.T0[v149].(func(*base.Module, int32) int64)(m, v22)
								mBase = m.M
								v151 = m.ExcPending
								if v151 != 0 {
									return
								} else {
									if base.Ui64(v150) < base.Ui64(v21) {
										v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
										v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 60, 4)))
										v155 = m.T0[v154].(func(*base.Module, int32) int64)(m, v22)
										mBase = m.M
										v156 = m.ExcPending
										if v156 != 0 {
											return
										} else {
											v157 = v155
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = int64(0)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v157
											m.G0 = v12 + int32(16)
											return
										}
									} else {
										v157 = v21
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = int64(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v157
										m.G0 = v12 + int32(16)
										return
									}
								}
							}
						} else {
							v124 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v124
							v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 120, 4)))
							v128 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 64, 8)))
							v129 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 56, 8)))
							v132 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8)))
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = base.F64_add(base.F64_mul(base.F64_convert_i64_u(v17), base.F64_add(v128, v129)), v132)
							v136 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 192, 8)))
							v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
							v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 64, 4)))
							v139 = m.T0[v138].(func(*base.Module, int32, int32, int32, int64) int64)(m, v22, l3, int32(1), v136)
							mBase = m.M
							if base.Ui64(v139) < base.Ui64(v21) {
								v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 192, 8)))
								v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
								v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 64, 4)))
								v145 = m.T0[v144].(func(*base.Module, int32, int32, int32, int64) int64)(m, v22, l3, int32(1), v142)
								mBase = m.M
								v146 = v145
							} else {
								v146 = v21
							}
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v146
							v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
							v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 60, 4)))
							v150 = m.T0[v149].(func(*base.Module, int32) int64)(m, v22)
							mBase = m.M
							v151 = m.ExcPending
							if v151 != 0 {
								return
							} else {
								if base.Ui64(v150) < base.Ui64(v21) {
									v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
									v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 60, 4)))
									v155 = m.T0[v154].(func(*base.Module, int32) int64)(m, v22)
									mBase = m.M
									v156 = m.ExcPending
									if v156 != 0 {
										return
									} else {
										v157 = v155
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = int64(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v157
										m.G0 = v12 + int32(16)
										return
									}
								} else {
									v157 = v21
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = int64(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v157
									m.G0 = v12 + int32(16)
									return
								}
							}
						}
					}
				}
			} else {
				v68 = int32(1)
				F__ZN7handler15ha_keyread_timeEjmyy(m, v12, v22, l3, v68, v17+v20, int64(0))
				mBase = m.M
				v72 = int32(0)
				v76, v76__h = 0x0, 0x0
				base.Simd_p_fx832(m, v12, l0, v76, v76__h)
				v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 120, 4)))
				v80 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 24, 8)))
				*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = base.F64_mul(v80, base.F64_convert_i64_u(v17))
				v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 192, 8)))
				v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
				v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 64, 4)))
				v88 = m.T0[v87].(func(*base.Module, int32, int32, int32, int64) int64)(m, v22, l3, v68, v85)
				mBase = m.M
				if base.Ui64(v88) < base.Ui64(v21) {
					v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 192, 8)))
					v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
					v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 64, 4)))
					v94 = m.T0[v93].(func(*base.Module, int32, int32, int32, int64) int64)(m, v22, l3, int32(1), v91)
					mBase = m.M
					v95 = v94
				} else {
					v95 = v21
				}
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v95
				m.G0 = v12 + int32(16)
				return
			}
		}
	}
}
func F__ZL19default_initializerP10st_lf_hashPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v4 != 0 {
		base.MemoryCopy(m, l1, l2, v4)
	} else {
	}
	return
}
func F__ZL19dict_load_field_lowPhbP12dict_index_tP12dict_field_tPmS_P16mem_block_info_tP5mtr_tPKh(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v44 int64
	_ = v44
	var v46 int64
	_ = v46
	var v48 int64
	_ = v48
	var v49 int64
	_ = v49
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v134 int32
	_ = v134
	var v146 int64
	_ = v146
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v210 int32
	_ = v210
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v231 int32
	_ = v231
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v289 int32
	_ = v289
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = l6
	v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8-int32(4))), 0, 2))))
	if v22&int32(65031) != int32(2560) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v17 + int32(16)
	return v289
L2:
	;
	v289 = int32(8661610)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v31 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, l8, int32(0), v17+int32(8))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return int32(0)
L6:
	;
	v35 = int32(8738496)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	if v36 != int32(8) {
		v289 = v35
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v39 = l8 + v31
	if l2 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L8:
	;
	v105 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, l8, int32(2), v17+int32(8))
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L5
	} else {
		goto L25
	}
L9:
	;
	v289 = int32(8662720)
	goto L1
L10:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8666880), int32(8705806), int32(1578))
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L5
	} else {
		goto L24
	}
L11:
	;
	v61 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, l8, int32(1), v17+int32(8))
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L5
	} else {
		goto L17
	}
L12:
	;
	if l5 == int32(0) {
		goto L10
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 8)))
	v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if v48 != v49 {
		goto L9
	} else {
		goto L16
	}
L15:
	;
	v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v44
	v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
	v57 = base.B2i32(v44 != v46)
	goto L11
L16:
	;
	v51 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 30, 2))))
	v57 = base.B2i32(v51&int32(16368) == int32(0))
	goto L11
L17:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	if v63 != int32(4) {
		v289 = v35
		goto L1
	} else {
		goto L18
	}
L18:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+l8)), 0, 4)))
	v73 = int32(8)
	v77 = int32(base.Ui32((v67^base.I32_rotr(v67, int32(16)))&int32(-16711936))>>(uint(v73)%32)) ^ base.I32_rotr(v67, v73)
	if l2 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v101 = int32(base.Ui32(v77) >> (uint(int32(16)) % 32))
	goto L8
L20:
	;
	goto L21
L21:
	;
	v83 = int32(base.Ui32(v77) >> (uint(int32(16)) % 32))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	v88 = int32(base.Ui32(v84)>>(uint(int32(20))%32)) & int32(1023)
	if v88 == v77&int32(65535) {
		v101 = v83
		goto L8
	} else {
		goto L22
	}
L22:
	;
	if v88 == v83 {
		v101 = v83
		goto L8
	} else {
		goto L23
	}
L23:
	;
	v289 = int32(8593320)
	goto L1
L24:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L25:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	switch v107 + int32(1) {
	case 0, 7:
		goto L26
	default:
		v289 = v35
		goto L1
	}
L26:
	;
	v113 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, l8, int32(3), v17+int32(8))
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L5
	} else {
		goto L27
	}
L27:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	switch v115 + int32(1) {
	case 0, 8:
		goto L28
	default:
		v289 = v35
		goto L1
	}
L28:
	;
	if l1 != 0 {
		v189 = l8
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189-int32(6))), 0, 1))))
	if v194&int32(32) != 0 {
		goto L42
	} else {
		goto L43
	}
L30:
	;
	if l7 == int32(0) {
		v189 = l8
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v120 = l8 + v105
	v121 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 2))))
	v122 = int32(8)
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120+int32(2))), 0, 4)))
	v146 = base.I64_extend_i32_u(v121<<(uint(v122)%32)|int32(base.Ui32(v121)>>(uint(v122)%32)))&int64(65535)<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v134^base.I32_rotr(v134, int32(16)))&int32(-16711936))>>(uint(v122)%32))^base.I32_rotr(v134, v122))
	if v146 == int64(0) {
		v189 = l8
		goto L29
	} else {
		goto L32
	}
L32:
	;
	v150 = int32(0)
	v152 = F__ZN13rw_trx_hash_t4findEP5trx_tyb(m, int32(18672960), v150, v146, v150)
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L5
	} else {
		goto L33
	}
L33:
	;
	if v152 == int32(0) {
		v189 = l8
		goto L29
	} else {
		goto L34
	}
L34:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 24, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741884, 0, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 92, 4)))
	v165 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, l8, v159, int32(0), int32(1), int32(-1), v17+int32(12))
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L5
	} else {
		goto L35
	}
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v165
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	F__Z39row_vers_build_for_semi_consistent_readPKhP5mtr_tP12dict_index_tPPtPP16mem_block_info_tS8_PS0_PP8dtuple_t(m, l8, l7, v159, v17+int32(4), v17+int32(12), v172, v17, int32(0))
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L5
	} else {
		goto L36
	}
L36:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 24, 4)))
	F__ZN5mtr_t21rollback_to_savepointEmm(m, l7, v156, v176)
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L5
	} else {
		goto L37
	}
L37:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	if v179 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179-int32(6))), 0, 1))))
	if v182&int32(32) == int32(0) {
		v189 = v179
		goto L29
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v289 = int32(8662720)
	goto L1
L41:
	;
	goto L40
L42:
	;
	v289 = int32(8738534)
	goto L1
L43:
	;
	goto L44
L44:
	;
	v201 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, v189, int32(4), v17+int32(8))
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L5
	} else {
		goto L45
	}
L45:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	if base.Ui32(v203+int32(1)) < base.Ui32(int32(2)) {
		v289 = v35
		goto L1
	} else {
		goto L46
	}
L46:
	;
	v210 = v57 | base.B2i32(base.Ui32(int32(65535)) < base.Ui32(v77))
	v215 = v210 & int32(base.Ui32(v77&int32(32768))>>(uint(int32(15))%32))
	if v210 != 0 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v217 = v77
	goto L49
L48:
	;
	v217 = int32(0)
	goto L49
L49:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	v220 = F__Z16mem_heap_strduplP16mem_block_info_tPKcm(m, v218, v201+v189, v203)
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L5
	} else {
		goto L50
	}
L50:
	;
	if l2 != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4))) = (v222-int32(-1048576))&int32(1072693248) | v222&int32(-1072693249)
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	v238 = v231 + int32(base.Ui32(v222)>>(uint(int32(20))%32))&int32(1023)*int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 4, 4))) = v220
	v240 = int32(0)
	v241 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 8, 2))))
	v243 = v238 + int32(10)
	v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 1))))
	if v215 != 0 {
		goto L54
	} else {
		goto L55
	}
L52:
	;
	goto L53
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = v220
	v262 = int32(0)
	v263 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 2))))
	v265 = l3 + int32(10)
	v266 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 0, 1))))
	if v215 != 0 {
		goto L57
	} else {
		goto L58
	}
L54:
	;
	v254 = int32(4194304)
	goto L56
L55:
	;
	v254 = v240
	goto L56
L56:
	;
	v256 = (v241|v244<<(uint(int32(16))%32))&int32(12578816) | (v217&int32(4095) | v254)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 8, 2))) = uint16(v256)
	v259 = int32(base.Ui32(v256) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 1))) = uint8(v259)
	v289 = v240
	goto L1
L57:
	;
	v276 = int32(4194304)
	goto L59
L58:
	;
	v276 = v262
	goto L59
L59:
	;
	v278 = (v263|v266<<(uint(int32(16))%32))&int32(12578816) | (v217&int32(4095) | v276)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 2))) = uint16(v278)
	v281 = int32(base.Ui32(v278) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 0, 1))) = uint8(v281)
	if v210 != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v283 = v101
	goto L62
L61:
	;
	v283 = v77
	goto L62
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v283
	v289 = v262
	goto L1
}
func F__ZL19dict_load_index_lowPhbP16mem_block_info_tPKhP5mtr_tP12dict_table_tPP12dict_index_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v65 int64
	_ = v65
	var v67 int64
	_ = v67
	var v68 int64
	_ = v68
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int64
	_ = v80
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v113 int32
	_ = v113
	var v125 int64
	_ = v125
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v175 int64
	_ = v175
	var v179 int32
	_ = v179
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v235 int32
	_ = v235
	var v239 int64
	_ = v239
	var v241 int64
	_ = v241
	var v243 int64
	_ = v243
	var v246 int64
	_ = v246
	var v248 int64
	_ = v248
	var v250 int64
	_ = v250
	var v252 int64
	_ = v252
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v301 int32
	_ = v301
	var v310 int32
	_ = v310
	var v314 int32
	_ = v314
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v331 int32
	_ = v331
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v346 int32
	_ = v346
	v14 = m.G0
	v16 = v14 - int32(16)
	m.G0 = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = l2
	if l4 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(0)
	goto L3
L2:
	;
	goto L3
L3:
	;
	v21 = int32(50)
	v25 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3-int32(4))), 0, 2))))
	v26 = int32(9)
	switch (int32(base.Ui32(v25)>>(uint(v26)%32))|v25<<(uint(int32(7))%32))&int32(1023) - v26 {
	case 0:
		v52 = v21
		goto L5
	case 1:
		goto L6
	default:
		v346 = int32(8661482)
		goto L4
	}
L4:
	;
	m.G0 = v16 + int32(16)
	return v346
L5:
	;
	v56 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, l3, int32(0), v16+int32(8))
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L7
	} else {
		goto L10
	}
L6:
	;
	v38 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, l3, int32(9), v16+int32(8))
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	return int32(0)
L8:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	switch v43 + int32(1) {
	case 0:
		v52 = v21
		goto L5
	default:
		v346 = int32(8736538)
		goto L4
	case 5:
		goto L9
	}
L9:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v38)), 3, 1))))
	v52 = v47 & int32(63)
	goto L5
L10:
	;
	v58 = int32(8736499)
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	if v59 != int32(8) {
		v346 = v58
		goto L4
	} else {
		goto L11
	}
L11:
	;
	v62 = l3 + v56
	if l4 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v74 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, l3, int32(1), v16+int32(8))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L7
	} else {
		goto L17
	}
L13:
	;
	v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v65
	goto L12
L14:
	;
	goto L15
L15:
	;
	v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 8)))
	v68 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if v67 == v68 {
		goto L12
	} else {
		goto L16
	}
L16:
	;
	v346 = int32(8662691)
	goto L4
L17:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	if v76 != int32(8) {
		v346 = v58
		goto L4
	} else {
		goto L18
	}
L18:
	;
	v80 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v74)), 0, 8)))
	v84 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, l3, int32(2), v16+int32(8))
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L7
	} else {
		goto L19
	}
L19:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	switch v86 + int32(1) {
	case 0, 7:
		goto L20
	default:
		v346 = v58
		goto L4
	}
L20:
	;
	v92 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, l3, int32(3), v16+int32(8))
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L7
	} else {
		goto L21
	}
L21:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	switch v94 + int32(1) {
	case 0, 8:
		goto L22
	default:
		v346 = v58
		goto L4
	}
L22:
	;
	if l4 == int32(0) {
		v179 = l3
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v185 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, v179, int32(5), v16+int32(8))
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L7
	} else {
		goto L41
	}
L24:
	;
	if l1 != 0 {
		v179 = l3
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v99 = l3 + v84
	v100 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 2))))
	v101 = int32(8)
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+int32(2))), 0, 4)))
	v125 = base.I64_extend_i32_u(v100<<(uint(v101)%32)|int32(base.Ui32(v100)>>(uint(v101)%32)))&int64(65535)<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v113^base.I32_rotr(v113, int32(16)))&int32(-16711936))>>(uint(v101)%32))^base.I32_rotr(v113, v101))
	if v125 == int64(0) {
		v179 = l3
		goto L23
	} else {
		goto L26
	}
L26:
	;
	v129 = int32(0)
	v131 = F__ZN13rw_trx_hash_t4findEP5trx_tyb(m, int32(18672960), v129, v125, v129)
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L7
	} else {
		goto L27
	}
L27:
	;
	if v131 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741880, 0, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 92, 4)))
	v142 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, l3, v136, int32(0), int32(1), int32(-1), v16+int32(12))
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L7
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3-int32(6))), 0, 1))))
	if v167&int32(32) == int32(0) {
		v179 = l3
		goto L23
	} else {
		goto L38
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v142
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	F__Z39row_vers_build_for_semi_consistent_readPKhP5mtr_tP12dict_index_tPPtPP16mem_block_info_tS8_PS0_PP8dtuple_t(m, l3, l4, v136, v16+int32(4), v16+int32(12), v149, v16, int32(0))
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L7
	} else {
		goto L32
	}
L32:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4)))
	F__ZN5mtr_t21rollback_to_savepointEmm(m, l4, v133, v153)
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L7
	} else {
		goto L33
	}
L33:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if v156 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156-int32(6))), 0, 1))))
	if v159&int32(32) == int32(0) {
		v179 = v156
		goto L23
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v346 = int32(8662691)
	goto L4
L37:
	;
	goto L36
L38:
	;
	v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 29, 1))))
	if v172 == int32(255) {
		v179 = l3
		goto L23
	} else {
		goto L39
	}
L39:
	;
	v175 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 160, 8)))
	if base.Ui64(v125) <= base.Ui64(v175) {
		v179 = l3
		goto L23
	} else {
		goto L40
	}
L40:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 160, 8))) = v125
	v179 = l3
	goto L23
L41:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	if v187 != int32(4) {
		v346 = v58
		goto L4
	} else {
		goto L42
	}
L42:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179+v185)), 0, 4)))
	v195 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, v179, int32(6), v16+int32(8))
	mBase = m.M
	v196 = m.ExcPending
	if v196 != 0 {
		goto L7
	} else {
		goto L43
	}
L43:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	if v197 != int32(4) {
		v346 = v58
		goto L4
	} else {
		goto L44
	}
L44:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179+v195)), 0, 4)))
	v207 = int32(8)
	v211 = int32(base.Ui32((v201^base.I32_rotr(v201, int32(16)))&int32(-16711936))>>(uint(v207)%32)) ^ base.I32_rotr(v201, v207)
	if base.Ui32(int32(255)) < base.Ui32(v211) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v346 = int32(8464054)
	goto L4
L46:
	;
	goto L47
L47:
	;
	v215 = int32(8)
	v218 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, v179, v215, v16+v215)
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L7
	} else {
		goto L48
	}
L48:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	if v220 != int32(4) {
		v346 = v58
		goto L4
	} else {
		goto L49
	}
L49:
	;
	v226 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, v179, int32(4), v16+int32(8))
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		goto L7
	} else {
		goto L50
	}
L50:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	if base.Ui32(v228+int32(1)) < base.Ui32(int32(2)) {
		v346 = v58
		goto L4
	} else {
		goto L51
	}
L51:
	;
	v235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179-int32(6))), 0, 1))))
	if v235&int32(32) != 0 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v346 = int32(8736586)
	goto L4
L53:
	;
	goto L54
L54:
	;
	v239 = int64(56)
	v241 = int64(65280)
	v243 = int64(40)
	v246 = int64(16711680)
	v248 = int64(24)
	v250 = int64(4278190080)
	v252 = int64(8)
	v279 = int32(8)
	v283 = int32(base.Ui32((v191^base.I32_rotr(v191, int32(16)))&int32(-16711936))>>(uint(v279)%32)) ^ base.I32_rotr(v191, v279)
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	v288 = F__Z16mem_heap_strduplP16mem_block_info_tPKcm(m, v285, v179+int32(29), v228)
	mBase = m.M
	v289 = m.ExcPending
	if v289 != 0 {
		goto L7
	} else {
		goto L55
	}
L55:
	;
	if l4 != 0 {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 8))) = v80<<(uint(v239)%64) | v80&v241<<(uint(v243)%64) | (v80&v246<<(uint(v248)%64) | v80&v250<<(uint(v252)%64)) | (int64(base.Ui64(v80)>>(uint(v252)%64))&v250 | int64(base.Ui64(v80)>>(uint(v248)%64))&v246 | (int64(base.Ui64(v80)>>(uint(v243)%64))&v241 | int64(base.Ui64(v80)>>(uint(v239)%64))))
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218+v179)), 0, 4)))
	v331 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 20, 4))) = int32(base.Ui32((v325^base.I32_rotr(v325, int32(16)))&int32(-16711936))>>(uint(v331)%32)) ^ base.I32_rotr(v325, v331)
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 24, 4))) = v338&int32(-64) | v52
	v346 = int32(0)
	goto L4
L57:
	;
	v290 = F__Z21dict_mem_index_createP12dict_table_tPKcmm(m, l5, v288, v211, v283)
	mBase = m.M
	v291 = m.ExcPending
	if v291 != 0 {
		goto L7
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	v294 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 40, 4))) = v294
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 8, 4))) = v294
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 12, 4))) = v288
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 20, 4))) = int32(-1)
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 24, 4))) = v301&int32(-16384) | v211<<(uint(int32(6))%32) | int32(50)
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 32, 4)))
	v314 = v283 & int32(1023)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 32, 4))) = v310&int32(-1072694272) | v314<<(uint(int32(20))%32) | v314
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	v322 = v320
	goto L56
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v290
	v322 = v290
	goto L56
}
func F__ZL19heap_create_handlerP10handlertonP11TABLE_SHAREP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4, v4__h uint64
	_, _ = v4, v4__h
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int64
	_ = v22
	var v40, v40__h uint64
	_, _ = v40, v40__h
	var v61, v61__h uint64
	_, _ = v61, v61__h
	v4, v4__h = 0x0, 0x0
	v6 = m.G0
	v8 = F_alloc_root(m, l2, int32(1272))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		m.ExcPending = 0
		m.G0 = v6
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
		if v8 != 0 {
			v18 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 136, 4))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 124, 4))) = v18
			v22 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 116, 8))) = v22
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 112, 4))) = l0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 104, 4))) = v18
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 8))) = v22
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = l1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 132, 4))) = v8
			base.MemoryFill(m, v8+int32(144), v18, int32(68))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 232, 8))) = v22
			v40, v40__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v8, int32(216), v40, v40__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 368, 4))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 352, 4))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 332, 4))) = v18
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 252, 8))) = v22
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 248, 1))) = uint8(v18)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 240, 8))) = int64(8192)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 372, 1))) = uint8(v18)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1064, 8))) = v22
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 392, 8))) = int64(34359738432)
			v61, v61__h = 0xffffffffffffffff, 0x4000000040
			base.Simd_p_v128_store(m, v8, int32(376), v61, v61__h)
			base.Simd_p_v128_store(m, v8, int32(400), v4, v4__h)
			base.Simd_p_v128_store(m, v8, int32(416), v4, v4__h)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1080, 1))) = uint8(v18)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1084, 4))) = v18
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1088, 1))) = uint8(v18)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1072, 8))) = int64(64)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1120, 4))) = v18
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1112, 8))) = v22
			base.Simd_p_v128_store(m, v8, int32(1096), v4, v4__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1136, 4))) = v18
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1144, 8))) = v22
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1152, 4))) = v18
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1128, 8))) = v22
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1212, 8))) = int64(2)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1208, 2))) = uint16(v18)
			base.MemoryFill(m, v8+int32(432), v18, int32(632))
			base.Simd_p_v128_store(m, v8, int32(1224), v4, v4__h)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1256, 8))) = v22
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1240, 4))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16884168)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1264, 1))) = uint8(v18)
		} else {
		}
		return v8
	}
}
func F__ZL19innobase_flush_logsP10handlerton(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621232, 0, 1))))
	if v3 == int32(0) {
		F__Z24log_buffer_flush_to_diskb(m, int32(1))
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			return int32(0)
		}
	} else {
		return int32(0)
	}
}
func F__ZL19make_cond_for_indexP3THDP4ItemP5TABLEjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int64
	_ = v8
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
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
	var v26 int32
	_ = v26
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
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int64
	_ = v61
	var v63 int32
	_ = v63
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v93 int64
	_ = v93
	var v98 int64
	_ = v98
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int64
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v184 int32
	_ = v184
	var v185 int64
	_ = v185
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v195 int64
	_ = v195
	var v197 int32
	_ = v197
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v224 int32
	_ = v224
	var v227 int64
	_ = v227
	var v232 int64
	_ = v232
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int64
	_ = v244
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v274 int64
	_ = v274
	var v275 int32
	_ = v275
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int64
	_ = v310
	var v311 int32
	_ = v311
	var v314 int64
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v324 int64
	_ = v324
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v344 int32
	_ = v344
	v6 = int32(0)
	v8 = int64(0)
	v13 = m.G0
	if l1 == v6 {
		v344 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v344
L2:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 248, 4)))
	v18 = m.T0[v17].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v18 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return l1
L6:
	;
	goto L7
L7:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 112, 4)))
	v25 = m.T0[v24].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L3
	} else {
		goto L10
	}
L8:
	;
	if v37 == int32(0) {
		v344 = v6
		goto L1
	} else {
		goto L59
	}
L9:
	;
	goto L25
L10:
	;
	if v25 == int32(11) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 872, 4)))
	v31 = m.T0[v30].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L3
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v46 = F__Z22uses_index_fields_onlyP4ItemP5TABLEjb(m, l1, l2, l3, l4)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L3
	} else {
		goto L21
	}
L14:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v31 != int32(12) {
		goto L9
	} else {
		goto L15
	}
L15:
	;
	goto L16
L16:
	;
	v37 = F_alloc_root(m, v33, int32(176))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L3
	} else {
		goto L20
	}
L19:
	;
	goto L8
L20:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L21:
	;
	if v46 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v48 = l1
	goto L24
L23:
	;
	v48 = int32(0)
	goto L24
L24:
	;
	v344 = v48
	goto L1
L25:
	;
	v50 = F_alloc_root(m, v33, int32(152))
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	if v50 == int32(0) {
		v344 = v6
		goto L1
	} else {
		goto L30
	}
L27:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L3
	} else {
		goto L29
	}
L28:
	;
	goto L26
L29:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L30:
	;
	v60 = F__ZN4ItemC2EP3THD(m, v50, l0)
	mBase = m.M
	v61 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 80, 8))) = v61
	v63 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 70, 2))) = uint16(v63)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4))) = int32(18522012)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = int32(16363304)
	v71 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 68, 2))))
	v73 = v71 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 68, 2))) = uint16(v73)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 120, 8))) = v61
	v77 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 112, 1))) = uint8(v77)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 104, 8))) = v61
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 96, 4))) = v63
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 140, 4))) = v63
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 128, 4))) = int32(16217100)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 132, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 136, 4))) = v60 + int32(132)
	v93 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = int32(16216200)
	v98 = v93 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v98)>>(uint(int64(32))%64))) != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v103 = int32(-1)
	goto L33
L32:
	;
	v103 = base.I32_wrap_i64(v98)
	goto L33
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4))) = v103
	goto L34
L34:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16216308, 0, 4)))
	m.T0[v106].(func(*base.Module, int32))(m, v60)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v116 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 112, 1))) = uint8(v116)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 128, 4))) = int32(16253456)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = int32(16252556)
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 4, 4)))
	if v123 != 0 {
		goto L39
	} else {
		goto L40
	}
L36:
	;
	v109 = int32(m.ExcTag)
	v110 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	v113 = F__ZN16Item_basic_valueD2Ev(m, v60)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L3
	} else {
		goto L38
	}
L37:
	;
	goto L35
L38:
	;
	{
		m.ExcTag = uint32(v109)
		m.ExcVals[0] = uint64(v110)
		m.ExcPending = 1
	}
	goto L3
L39:
	;
	v130 = v123
	v132 = v122
	goto L42
L40:
	;
	goto L41
L41:
	;
	F__ZN9Item_func15quick_fix_fieldEv(m, v60)
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L3
	} else {
		goto L58
	}
L42:
	;
	v136 = F__ZL19make_cond_for_indexP3THDP4ItemP5TABLEjb(m, l0, v130, l2, l3, l4)
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L3
	} else {
		goto L44
	}
L43:
	;
	goto L41
L44:
	;
	if v136 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	return int32(0)
L46:
	;
	goto L47
L47:
	;
	goto L48
L48:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v144 = F_alloc_root(m, v142, int32(8))
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	if v144 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L50:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L3
	} else {
		goto L52
	}
L51:
	;
	goto L49
L52:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L53:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 4, 4)))
	if v170 != 0 {
		v130 = v170
		v132 = v169
		goto L42
	} else {
		goto L57
	}
L54:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 136, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4))) = int32(0)
	goto L53
L55:
	;
	goto L56
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4))) = v136
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4))) = int32(18586424)
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 136, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4))) = v144
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 136, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 136, 4))) = v163
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 140, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 140, 4))) = v165 + int32(1)
	goto L53
L57:
	;
	goto L43
L58:
	;
	v185 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 104, 8))) = v185
	v187 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 68, 2))))
	v189 = v187 | int32(64)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 68, 2))) = uint16(v189)
	return v60
L59:
	;
	v194 = F__ZN4ItemC2EP3THD(m, v37, l0)
	mBase = m.M
	v195 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 80, 8))) = v195
	v197 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 70, 2))) = uint16(v197)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 12, 4))) = int32(18522012)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4))) = int32(16363304)
	v205 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 68, 2))))
	v207 = v205 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 68, 2))) = uint16(v207)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 120, 8))) = v195
	v211 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 112, 1))) = uint8(v211)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 104, 8))) = v195
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 96, 4))) = v197
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 140, 4))) = v197
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 128, 4))) = int32(16217100)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 132, 4))) = int32(18586424)
	v224 = v194 + int32(132)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 136, 4))) = v224
	v227 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4))) = int32(16216200)
	v232 = v227 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v232)>>(uint(int64(32))%64))) != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v237 = int32(-1)
	goto L62
L61:
	;
	v237 = base.I32_wrap_i64(v232)
	goto L62
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 4, 4))) = v237
	goto L63
L63:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16216308, 0, 4)))
	m.T0[v240].(func(*base.Module, int32))(m, v194)
	mBase = m.M
	v242 = m.ExcPending
	if v242 != 0 {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	v250 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 168, 4))) = v250
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 112, 1))) = uint8(v250)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 160, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 156, 4))) = v250
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 128, 4))) = int32(16252508)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4))) = int32(16251608)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 164, 4))) = v194 + int32(160)
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 4, 4)))
	if v266 != 0 {
		goto L68
	} else {
		goto L69
	}
L65:
	;
	v243 = int32(m.ExcTag)
	v244 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	v247 = F__ZN16Item_basic_valueD2Ev(m, v194)
	mBase = m.M
	v248 = m.ExcPending
	if v248 != 0 {
		goto L3
	} else {
		goto L67
	}
L66:
	;
	goto L64
L67:
	;
	{
		m.ExcTag = uint32(v243)
		m.ExcVals[0] = uint64(v244)
		m.ExcPending = 1
	}
	goto L3
L68:
	;
	v268 = v266
	v274 = v8
	v275 = v265
	goto L71
L69:
	;
	v324 = v8
	goto L70
L70:
	;
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 140, 4)))
	switch v330 {
	case 0:
		v344 = int32(0)
		goto L1
	case 1:
		goto L89
	default:
		goto L88
	}
L71:
	;
	v279 = F__ZL19make_cond_for_indexP3THDP4ItemP5TABLEjb(m, l0, v268, l2, l3, l4)
	mBase = m.M
	v280 = m.ExcPending
	if v280 != 0 {
		goto L3
	} else {
		goto L73
	}
L72:
	;
	v324 = v314
	goto L70
L73:
	;
	if v279 != 0 {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	goto L77
L75:
	;
	v314 = v274
	goto L76
L76:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 0, 4)))
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 4, 4)))
	if v316 != 0 {
		v268 = v316
		v274 = v314
		v275 = v315
		goto L71
	} else {
		goto L87
	}
L77:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v283 = F_alloc_root(m, v281, int32(8))
	mBase = m.M
	v284 = m.ExcPending
	if v284 != 0 {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	if v283 == int32(0) {
		goto L83
	} else {
		goto L84
	}
L79:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v290 = m.ExcPending
	if v290 != 0 {
		goto L3
	} else {
		goto L81
	}
L80:
	;
	goto L78
L81:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L82:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 4)))
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 236, 4)))
	v310 = m.T0[v309].(func(*base.Module, int32) int64)(m, v279)
	mBase = m.M
	v311 = m.ExcPending
	if v311 != 0 {
		goto L3
	} else {
		goto L86
	}
L83:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 136, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 4))) = int32(0)
	goto L82
L84:
	;
	goto L85
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 4, 4))) = v279
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4))) = int32(18586424)
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 136, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 0, 4))) = v283
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 136, 4)))
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 136, 4))) = v302
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 140, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 140, 4))) = v304 + int32(1)
	goto L82
L86:
	;
	v314 = v310 | v274
	goto L76
L87:
	;
	goto L72
L88:
	;
	F__ZN9Item_func15quick_fix_fieldEv(m, v194)
	mBase = m.M
	v335 = m.ExcPending
	if v335 != 0 {
		goto L3
	} else {
		goto L90
	}
L89:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 4)))
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 4, 4)))
	return v332
L90:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 104, 8))) = v324
	return v194
}
func F__ZL19sequence_initializePv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))) = int32(3204)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = int32(3205)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = int32(44)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(362)
	return int32(0)
}
func F__ZL19update_record_cacheP7sys_varP3THD13enum_var_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	if l2 == int32(2) {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403308, 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18129048, 0, 4))) = v8
	} else {
	}
	return int32(0)
}
