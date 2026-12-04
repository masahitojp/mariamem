package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN8Datafile14open_or_createEb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	v5 = m.G0
	v7 = v5 - int32(160)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v9 != 0 {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		v14 = F__Z19os_file_create_funcPKc16os_file_create_tmbPb(m, v9, v10, int32(100), l1, v7+int32(155))
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v14
			v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 155, 1))))
			if v20 != 0 {
				v69 = int32(0)
				m.G0 = v7 + int32(160)
				return v69
			} else {
				v23 = F__Z22os_file_get_last_errorbb(m, int32(1), int32(0))
				mBase = m.M
				v24 = m.ExcPending
				if v24 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v23
					v27 = v7 + int32(12)
					base.MemoryFill(m, v27, int32(0), int32(140))
					v33 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v27)
					mBase = m.M
					v34 = m.ExcPending
					if v34 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = int32(8911986)
						v39 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v33, v7+int32(156))
						mBase = m.M
						v40 = m.ExcPending
						if v40 != 0 {
							v52 = int32(m.ExcTag)
							v53 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v7
							F__ZN2ib5errorD2Ev(m, v33)
							mBase = m.M
							v57 = m.ExcPending
							if v57 != 0 {
							} else {
								{
									m.ExcTag = uint32(v52)
									m.ExcVals[0] = uint64(v53)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							v43 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v39, l0+int32(4))
							mBase = m.M
							v44 = m.ExcPending
							if v44 != 0 {
								v52 = int32(m.ExcTag)
								v53 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v7
								F__ZN2ib5errorD2Ev(m, v33)
								mBase = m.M
								v57 = m.ExcPending
								if v57 != 0 {
								} else {
									{
										m.ExcTag = uint32(v52)
										m.ExcVals[0] = uint64(v53)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = int32(8912782)
								v49 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v43, v7+int32(156))
								mBase = m.M
								v50 = m.ExcPending
								if v50 != 0 {
									v52 = int32(m.ExcTag)
									v53 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v7
									F__ZN2ib5errorD2Ev(m, v33)
									mBase = m.M
									v57 = m.ExcPending
									if v57 != 0 {
									} else {
										{
											m.ExcTag = uint32(v52)
											m.ExcVals[0] = uint64(v53)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									F__ZN2ib5errorD2Ev(m, v33)
									mBase = m.M
									v65 = m.ExcPending
									if v65 != 0 {
										return int32(0)
									} else {
										v69 = int32(61)
										m.G0 = v7 + int32(160)
										return v69
									}
								}
							}
						}
					}
				}
			}
		}
	} else {
		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760683), int32(8705155), int32(51))
		mBase = m.M
		v63 = m.ExcPending
		if v63 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZN8Datafile15read_first_pageEb(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int64
	_ = v188
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v210 int32
	_ = v210
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v267 int64
	_ = v267
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	v6 = m.G0
	v8 = v6 - int32(160)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v10 == int32(-1) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v8 + int32(160)
	return v279
L2:
	;
	v13 = F__ZN8Datafile14open_or_createEb(m, l0, l1)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v18 = int32(65536)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v24 = F___wrap_posix_memalign(m, v8+int32(8), v22, v18)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L5
	} else {
		goto L8
	}
L5:
	;
	return int32(0)
L6:
	;
	if v13 != 0 {
		v279 = v13
		goto L1
	} else {
		goto L7
	}
L7:
	;
	goto L4
L8:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
	if v24 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v28 = int32(0)
	goto L11
L10:
	;
	v28 = v27
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v28
	v30 = int32(65536)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 152, 4))) = v30
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 148, 4))) = int32(0)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v41 = F__Z17os_file_read_funcRK9IORequestiPvymPm(m, int32(16858604), v35, v36, int64(0), v30, v8+int32(148))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L5
	} else {
		goto L14
	}
L12:
	;
	F__ZN2ib4infoD2Ev(m, v166)
	mBase = m.M
	v277 = m.ExcPending
	if v277 != 0 {
		goto L5
	} else {
		goto L78
	}
L13:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v197 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L14:
	;
	if v41 == int32(0) {
		v195 = v18
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v46 = base.B2i32(v41 != int32(100))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 148, 4)))
	if v46|v47 == int32(0) {
		v279 = v41
		goto L1
	} else {
		goto L16
	}
L16:
	;
	if v41 != int32(100) {
		v152 = v41
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744960, 0, 4)))
	if v156 == int32(2) {
		v279 = v152
		goto L1
	} else {
		goto L40
	}
L18:
	;
	if base.Ui32(v47) <= base.Ui32(int32(4095)) {
		v152 = v41
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v53 = int32(32768)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 152, 4))) = v53
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 148, 4))) = int32(0)
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v65 = F__Z17os_file_read_funcRK9IORequestiPvymPm(m, int32(16858604), v59, v60, int64(0), v53, v8+int32(148))
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L5
	} else {
		goto L20
	}
L20:
	;
	if v65 == int32(0) {
		v195 = v53
		goto L13
	} else {
		goto L21
	}
L21:
	;
	v70 = base.B2i32(v65 != int32(100))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 148, 4)))
	if v70|v71 == int32(0) {
		v279 = v65
		goto L1
	} else {
		goto L22
	}
L22:
	;
	if v65 != int32(100) {
		v152 = v65
		goto L17
	} else {
		goto L23
	}
L23:
	;
	if base.Ui32(v71) < base.Ui32(int32(4096)) {
		v152 = v65
		goto L17
	} else {
		goto L24
	}
L24:
	;
	v77 = int32(16384)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 152, 4))) = v77
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 148, 4))) = int32(0)
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v89 = F__Z17os_file_read_funcRK9IORequestiPvymPm(m, int32(16858604), v83, v84, int64(0), v77, v8+int32(148))
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L5
	} else {
		goto L25
	}
L25:
	;
	if v89 == int32(0) {
		v195 = v77
		goto L13
	} else {
		goto L26
	}
L26:
	;
	v94 = base.B2i32(v89 != int32(100))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 148, 4)))
	if v94|v95 == int32(0) {
		v279 = v89
		goto L1
	} else {
		goto L27
	}
L27:
	;
	if v89 != int32(100) {
		v152 = v89
		goto L17
	} else {
		goto L28
	}
L28:
	;
	if base.Ui32(v95) < base.Ui32(int32(4096)) {
		v152 = v89
		goto L17
	} else {
		goto L29
	}
L29:
	;
	v101 = int32(8192)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 152, 4))) = v101
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 148, 4))) = int32(0)
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v113 = F__Z17os_file_read_funcRK9IORequestiPvymPm(m, int32(16858604), v107, v108, int64(0), v101, v8+int32(148))
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L5
	} else {
		goto L30
	}
L30:
	;
	if v113 == int32(0) {
		v195 = v101
		goto L13
	} else {
		goto L31
	}
L31:
	;
	v118 = base.B2i32(v113 != int32(100))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 148, 4)))
	if v118|v119 == int32(0) {
		v279 = v113
		goto L1
	} else {
		goto L32
	}
L32:
	;
	if v113 != int32(100) {
		v152 = v113
		goto L17
	} else {
		goto L33
	}
L33:
	;
	v123 = int32(4096)
	if base.Ui32(v119) < base.Ui32(v123) {
		v152 = v113
		goto L17
	} else {
		goto L34
	}
L34:
	;
	v126 = int32(4096)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 152, 4))) = v126
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 148, 4))) = int32(0)
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v137 = F__Z17os_file_read_funcRK9IORequestiPvymPm(m, int32(16858604), v131, v132, int64(0), v126, v8+int32(148))
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L5
	} else {
		goto L35
	}
L35:
	;
	if v137 == int32(0) {
		v195 = v123
		goto L13
	} else {
		goto L36
	}
L36:
	;
	v142 = base.B2i32(v137 != int32(100))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 148, 4)))
	if v142|v143 == int32(0) {
		v279 = v137
		goto L1
	} else {
		goto L37
	}
L37:
	;
	if v137 != int32(100) {
		v152 = v137
		goto L17
	} else {
		goto L38
	}
L38:
	;
	if base.Ui32(v143) < base.Ui32(int32(4096)) {
		v152 = v137
		goto L17
	} else {
		goto L39
	}
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 152, 4))) = int32(2048)
	v279 = int32(100)
	goto L1
L40:
	;
	v160 = v8 + int32(8)
	base.MemoryFill(m, v160, int32(0), int32(140))
	v166 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v160)
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L5
	} else {
		goto L41
	}
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 156, 4))) = int32(8911958)
	goto L42
L42:
	;
	v172 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v166, v8+int32(156))
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v187 = int32(m.ExcTag)
	v188 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v8
	F__ZN2ib4infoD2Ev(m, v166)
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L5
	} else {
		goto L49
	}
L45:
	;
	v176 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v172, l0+int32(4))
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L44
	} else {
		goto L46
	}
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 156, 4))) = int32(8929848)
	v182 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v176, v8+int32(156))
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L44
	} else {
		goto L47
	}
L47:
	;
	v184 = F__ZN2ib6loggerlsE7dberr_t(m, v182, v152)
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L44
	} else {
		goto L48
	}
L48:
	;
	goto L12
L49:
	;
	{
		m.ExcTag = uint32(v187)
		m.ExcVals[0] = uint64(v188)
		m.ExcPending = 1
	}
	goto L5
L50:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v201 = F__ZN8Datafile21read_first_page_flagsEPKh(m, l0, v200)
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L5
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v204&int32(16) != 0 {
		goto L57
	} else {
		goto L58
	}
L53:
	;
	if v201 != 0 {
		v279 = v201
		goto L1
	} else {
		goto L54
	}
L54:
	;
	goto L52
L55:
	;
	if base.Ui32(v227) <= base.Ui32(v195) {
		goto L64
	} else {
		goto L65
	}
L56:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210<<(uint(int32(2))%32))), 16858728, 4)))
	v227 = v225
	goto L55
L57:
	;
	v210 = v204&int32(15) - int32(3)
	if base.Ui32(v210) < base.Ui32(int32(5)) {
		goto L56
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v218 = int32(base.Ui32(v204)>>(uint(int32(1))%32)) & int32(7)
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v218 != 0 {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	v279 = int32(0)
	goto L1
L61:
	;
	v222 = int32(512) << (uint(v218) % 32)
	goto L63
L62:
	;
	v222 = v221
	goto L63
L63:
	;
	v227 = v222
	goto L55
L64:
	;
	v279 = int32(0)
	goto L1
L65:
	;
	goto L66
L66:
	;
	v231 = v8 + int32(8)
	base.MemoryFill(m, v231, int32(0), int32(140))
	v237 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v231)
	mBase = m.M
	v238 = m.ExcPending
	if v238 != 0 {
		goto L5
	} else {
		goto L67
	}
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 156, 4))) = int32(8923579)
	goto L68
L68:
	;
	v243 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v237, v8+int32(156))
	mBase = m.M
	v244 = m.ExcPending
	if v244 != 0 {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	F__ZN2ib5errorD2Ev(m, v237)
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L5
	} else {
		goto L77
	}
L70:
	;
	v266 = int32(m.ExcTag)
	v267 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v8
	F__ZN2ib5errorD2Ev(m, v237)
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L5
	} else {
		goto L76
	}
L71:
	;
	v247 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v243, l0+int32(4))
	mBase = m.M
	v248 = m.ExcPending
	if v248 != 0 {
		goto L70
	} else {
		goto L72
	}
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 156, 4))) = int32(8921984)
	v253 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v247, v8+int32(156))
	mBase = m.M
	v254 = m.ExcPending
	if v254 != 0 {
		goto L70
	} else {
		goto L73
	}
L73:
	;
	v257 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v253, v8+int32(152))
	mBase = m.M
	v258 = m.ExcPending
	if v258 != 0 {
		goto L70
	} else {
		goto L74
	}
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 156, 4))) = int32(8485047)
	v263 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v257, v8+int32(156))
	mBase = m.M
	v264 = m.ExcPending
	if v264 != 0 {
		goto L70
	} else {
		goto L75
	}
L75:
	;
	goto L69
L76:
	;
	{
		m.ExcTag = uint32(v266)
		m.ExcVals[0] = uint64(v267)
		m.ExcPending = 1
	}
	goto L5
L77:
	;
	v279 = int32(37)
	goto L1
L78:
	;
	v279 = v152
	goto L1
}
func F__ZN8PageBulk10insertPageILNS_6formatE1EEEvPhPt(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v76 int32
	_ = v76
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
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
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v164 int32
	_ = v164
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	var v258 int32
	_ = v258
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v307 int32
	_ = v307
	var v312 int64
	_ = v312
	var v315 int64
	_ = v315
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v326 int32
	_ = v326
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v342 int32
	_ = v342
	var v354 int32
	_ = v354
	var v358 int64
	_ = v358
	var v359 int32
	_ = v359
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v370 int32
	_ = v370
	var v373 int32
	_ = v373
	var v386 int32
	_ = v386
	var v389 int32
	_ = v389
	var v392 int64
	_ = v392
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v401 int32
	_ = v401
	var v407 int64
	_ = v407
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v421 int32
	_ = v421
	var v424 int32
	_ = v424
	var v430 int32
	_ = v430
	var v438 int32
	_ = v438
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v457 int32
	_ = v457
	var v460 int32
	_ = v460
	var v468 int32
	_ = v468
	var v482 int32
	_ = v482
	var v485 int32
	_ = v485
	var v488 int32
	_ = v488
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v497 int32
	_ = v497
	var v504 int32
	_ = v504
	var v507 int32
	_ = v507
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v525 int32
	_ = v525
	var v530 int64
	_ = v530
	var v533 int64
	_ = v533
	var v536 int32
	_ = v536
	var v538 int32
	_ = v538
	var v544 int32
	_ = v544
	var v549 int32
	_ = v549
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v556 int32
	_ = v556
	var v560 int32
	_ = v560
	var v572 int32
	_ = v572
	var v576 int64
	_ = v576
	var v577 int32
	_ = v577
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v588 int32
	_ = v588
	var v591 int32
	_ = v591
	var v604 int32
	_ = v604
	var v607 int32
	_ = v607
	var v610 int64
	_ = v610
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v619 int32
	_ = v619
	var v625 int64
	_ = v625
	var v629 int32
	_ = v629
	var v630 int32
	_ = v630
	var v631 int32
	_ = v631
	var v639 int32
	_ = v639
	var v642 int32
	_ = v642
	var v663 int32
	_ = v663
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v668 int32
	_ = v668
	var v670 int32
	_ = v670
	var v673 int32
	_ = v673
	v20 = l2 + int32(4)
	v21 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	v25 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+v21<<(uint(int32(1))%32))), 0, 2))))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 740, 4)))
	v28 = v26 - int32(2)
	v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 2))))
	v31 = l0 + int32(8)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 4)))
	v33 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))))
	v35 = v33 & int32(8191)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4)))
	v37 = v35 + v36
	F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EtEEbRK11buf_block_tPvT1_(m, v31, v32, v28, (v37-v26)&int32(65535))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v44 = l1 - int32(5)
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))))
	v47 = v45 & int32(240)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))) = uint8(v47)
	v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 2))))
	v52 = int32(8)
	v58 = v26 + (v29<<(uint(v52)%32) | int32(base.Ui32(v29)>>(uint(v52)%32))) - v37
	v61 = int32(65280)
	v65 = v58<<(uint(v52)%32) | int32(base.Ui32(v58&v61)>>(uint(v52)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1-int32(2))), 0, 2))) = uint16(v65)
	v68 = l1 - int32(4)
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 1, 1))))
	v76 = v69&int32(7) | v49<<(uint(int32(3))%32) + int32(16)
	v83 = v76<<(uint(v52)%32) | int32(base.Ui32(v76&v61)>>(uint(v52)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 2))) = uint16(v83)
	v87 = v35 + v25&int32(16383)
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 740, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
	if v88-v89 == int32(99) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 740, 4))) = v37
	v663 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4))) = v663 + v87
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4)))
	v667 = int32(1)
	v668 = v666 + v667
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4))) = v668
	v670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 764, 4)))
	v673 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 764, 4))) = v670 + int32(base.Ui32(v666<<(uint(v667)%32)+v673)>>(uint(v673)%32)) - (int32(base.Ui32(v668<<(uint(v667)%32)+v673)>>(uint(v673)%32)) + v87)
	return
L4:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4)))
	F__ZN5mtr_t6memcpyILNS_10write_typeE1EEEvRK11buf_block_tPvPKvm(m, v31, v93, v94, l1-v35, v87)
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L1
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4)))
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 1))))
	v100 = l1 - v35
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 1))))
	if v99 != v101 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L3
L8:
	;
	v146 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	v150 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+v146<<(uint(int32(1))%32))), 0, 2))))
	v153 = v88 + v150&int32(16383)
	if base.Ui32(v98) < base.Ui32(v153) {
		goto L15
	} else {
		goto L16
	}
L9:
	;
	v132 = v100
	v133 = v98
	goto L8
L10:
	;
	goto L11
L11:
	;
	v107 = v100
	v108 = v98
	goto L12
L12:
	;
	v121 = int32(1)
	v122 = v108 + v121
	v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))))
	v125 = v107 + v121
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))))
	if v123 == v126 {
		v107 = v125
		v108 = v122
		goto L12
	} else {
		goto L14
	}
L13:
	;
	v132 = v125
	v133 = v122
	goto L8
L14:
	;
	goto L13
L15:
	;
	v155 = v98
	goto L17
L16:
	;
	v155 = v153
	goto L17
L17:
	;
	v157 = v88 + (v132 - l1)
	if base.Ui32(v157) < base.Ui32(v89) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v242 = v98 + v87
	if base.Ui32(v235) <= base.Ui32(v231) {
		goto L34
	} else {
		goto L35
	}
L19:
	;
	v231 = v157
	v232 = v133
	v235 = v88
	v237 = v132
	goto L18
L20:
	;
	if base.Ui32(v155) <= base.Ui32(v157) {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v164 = int32(0)
	goto L24
L22:
	;
	v195 = v193 - v132
	if base.Ui32(v195) < base.Ui32(int32(3)) {
		goto L19
	} else {
		goto L28
	}
L23:
	;
	v192 = v181
	v193 = v179
	v194 = v164 + v133
	goto L22
L24:
	;
	v179 = v164 + v132
	v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))))
	v181 = v164 + v157
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 1))))
	if v180 != v182 {
		goto L23
	} else {
		goto L26
	}
L25:
	;
	v192 = v186
	v193 = v185 + v132
	v194 = v185 + v133
	goto L22
L26:
	;
	v185 = v164 + int32(1)
	v186 = v157 + v185
	if base.Ui32(v186) < base.Ui32(v155) {
		v164 = v185
		goto L24
	} else {
		goto L27
	}
L27:
	;
	goto L25
L28:
	;
	if v195 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	base.MemoryCopy(m, v133, v157, v195)
	goto L31
L30:
	;
	goto L31
L31:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
	F__ZN5mtr_t7memmoveERK11buf_block_tmmm(m, v31, v199, v133-v200, v157-v200, v195)
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L1
	} else {
		goto L32
	}
L32:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 740, 4)))
	v231 = v192
	v232 = v194
	v235 = v205
	v237 = v193
	goto L18
L33:
	;
	if v242 == v507 {
		goto L3
	} else {
		goto L94
	}
L34:
	;
	v504 = v237
	v507 = v232
	goto L33
L35:
	;
	goto L36
L36:
	;
	v244 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	v248 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+v244<<(uint(int32(1))%32))), 0, 2))))
	if v248&int32(16383) == int32(0) {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	if v155-v235-v258 < int32(3) {
		goto L77
	} else {
		goto L78
	}
L38:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 4)))
	v301 = v235 - v231
	v302 = int32(0)
	v303 = base.B2i32(v301 == v302)
	if v303 == v302 {
		goto L45
	} else {
		goto L46
	}
L39:
	;
	if v242 == v37 {
		goto L38
	} else {
		goto L40
	}
L40:
	;
	v258 = int32(0)
	goto L41
L41:
	;
	v273 = v258 + v37
	v274 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 1))))
	v275 = l1 + v258
	v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 0, 1))))
	if v274 != v276 {
		goto L37
	} else {
		goto L43
	}
L42:
	;
	goto L38
L43:
	;
	v279 = v258 + int32(1)
	if v37+v279 != v242 {
		v258 = v279
		goto L41
	} else {
		goto L44
	}
L44:
	;
	goto L42
L45:
	;
	base.MemoryCopy(m, v232, v237, v301)
	goto L47
L46:
	;
	goto L47
L47:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 168, 4)))
	v312 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v312) {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	v386 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 1))))
	if v386&int32(1) != 0 {
		goto L3
	} else {
		goto L66
	}
L49:
	;
	v315 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v300, int32(16), 8))), uint64(v315))
	goto L48
L50:
	;
	goto L51
L51:
	;
	v318 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 6, 1))))
	v320 = v318 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 6, 1))) = uint8(v320)
	if v318&int32(3) == int32(1) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	goto L48
L53:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 24, 4)))
	if v326 == int32(0) {
		goto L52
	} else {
		goto L54
	}
L54:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 20, 4)))
	v334 = v331
	v335 = v326 << (uint(int32(3)) % 32)
	goto L55
L55:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 4)))
	if v338 != v300 {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	goto L52
L57:
	;
	v370 = int32(8)
	v373 = v335 - v370
	if v373 != 0 {
		v334 = v334 + v370
		v335 = v373
		goto L55
	} else {
		goto L65
	}
L58:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334+int32(4))), 0, 4)))
	if v342&int32(6) == int32(0) {
		goto L57
	} else {
		goto L59
	}
L59:
	;
	if v342&int32(16) != 0 {
		goto L52
	} else {
		goto L60
	}
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334+int32(4))), 0, 4))) = v342 | int32(16)
	v354 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 6, 1))))
	if v354&int32(8) != 0 {
		goto L52
	} else {
		goto L61
	}
L61:
	;
	v358 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v300, int32(16), 8)))))
	v359 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 6, 1))))
	if base.Ui64(v358) < base.Ui64(int64(2)) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v366 = int32(8)
	goto L64
L63:
	;
	v366 = int32(0)
	goto L64
L64:
	;
	v367 = v359&int32(247) | v366
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 6, 1))) = uint8(v367)
	goto L48
L65:
	;
	goto L56
L66:
	;
	v389 = v232 - v307
	if base.Ui32(v301) <= base.Ui32(int32(490)) {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	v424 = v301 + v389
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 2))) = uint16(v424)
	goto L3
L68:
	;
	v392 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 8)))
	v396 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, v31, v392, v300, v301, int32(1), v389&int32(65535))
	mBase = m.M
	v397 = m.ExcPending
	if v397 != 0 {
		goto L1
	} else {
		goto L71
	}
L69:
	;
	goto L70
L70:
	;
	v407 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 8)))
	v411 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, v31, v407, v300, v301, int32(0), v389&int32(65535))
	mBase = m.M
	v412 = m.ExcPending
	if v412 != 0 {
		goto L1
	} else {
		goto L75
	}
L71:
	;
	if v303 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	base.MemoryCopy(m, v396, v232, v301)
	goto L74
L73:
	;
	goto L74
L74:
	;
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 516, 4))) = v396 + v301 - v401 - int32(8)
	goto L67
L75:
	;
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 516, 4))) = v411 - v413 - int32(8)
	F__ZN9mtr_buf_t4pushEPKhj(m, l0+int32(168), v232, v301)
	mBase = m.M
	v421 = m.ExcPending
	if v421 != 0 {
		goto L1
	} else {
		goto L76
	}
L76:
	;
	goto L67
L77:
	;
	v504 = v237
	v507 = v232
	goto L33
L78:
	;
	goto L79
L79:
	;
	v430 = v258 + v235
	if base.Ui32(v155) <= base.Ui32(v430) {
		v468 = v275
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v482 = v468 - l1 - v258
	if base.Ui32(v482) < base.Ui32(int32(3)) {
		goto L86
	} else {
		goto L87
	}
L81:
	;
	v438 = int32(0)
	goto L82
L82:
	;
	v454 = v438 + (l1 + v258)
	v455 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 1))))
	v457 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438+v430)), 0, 1))))
	if v455 != v457 {
		v468 = v454
		goto L80
	} else {
		goto L84
	}
L83:
	;
	v468 = l1 + (v155 - v235)
	goto L80
L84:
	;
	v460 = v438 + int32(1)
	if base.Ui32(v460+v430) < base.Ui32(v155) {
		v438 = v460
		goto L82
	} else {
		goto L85
	}
L85:
	;
	goto L83
L86:
	;
	v504 = v237
	v507 = v232
	goto L33
L87:
	;
	goto L88
L88:
	;
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 4)))
	F__ZN5mtr_t6memcpyILNS_10write_typeE2EEEvRK11buf_block_tPvPKvm(m, v31, v485, v232, v237, v235-v231)
	mBase = m.M
	v488 = m.ExcPending
	if v488 != 0 {
		goto L1
	} else {
		goto L89
	}
L89:
	;
	if v482 != 0 {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	base.MemoryCopy(m, v273, v430, v482)
	goto L92
L91:
	;
	goto L92
L92:
	;
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 4)))
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
	F__ZN5mtr_t7memmoveERK11buf_block_tmmm(m, v31, v490, v37-v491+v258, v235-v491+v258, v482)
	mBase = m.M
	v497 = m.ExcPending
	if v497 != 0 {
		goto L1
	} else {
		goto L93
	}
L93:
	;
	v504 = v468
	v507 = v273 + v482
	goto L33
L94:
	;
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 4)))
	v519 = v242 - v507
	v520 = int32(0)
	v521 = base.B2i32(v519 == v520)
	if v521 == v520 {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	base.MemoryCopy(m, v507, v504, v519)
	goto L97
L96:
	;
	goto L97
L97:
	;
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 168, 4)))
	v530 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v530) {
		goto L99
	} else {
		goto L100
	}
L98:
	;
	v604 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 1))))
	if v604&int32(1) != 0 {
		goto L3
	} else {
		goto L116
	}
L99:
	;
	v533 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v518, int32(16), 8))), uint64(v533))
	goto L98
L100:
	;
	goto L101
L101:
	;
	v536 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 6, 1))))
	v538 = v536 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 6, 1))) = uint8(v538)
	if v536&int32(3) == int32(1) {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	goto L98
L103:
	;
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 24, 4)))
	if v544 == int32(0) {
		goto L102
	} else {
		goto L104
	}
L104:
	;
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 20, 4)))
	v552 = v549
	v553 = v544 << (uint(int32(3)) % 32)
	goto L105
L105:
	;
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 0, 4)))
	if v556 != v518 {
		goto L107
	} else {
		goto L108
	}
L106:
	;
	goto L102
L107:
	;
	v588 = int32(8)
	v591 = v553 - v588
	if v591 != 0 {
		v552 = v552 + v588
		v553 = v591
		goto L105
	} else {
		goto L115
	}
L108:
	;
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552+int32(4))), 0, 4)))
	if v560&int32(6) == int32(0) {
		goto L107
	} else {
		goto L109
	}
L109:
	;
	if v560&int32(16) != 0 {
		goto L102
	} else {
		goto L110
	}
L110:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552+int32(4))), 0, 4))) = v560 | int32(16)
	v572 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 6, 1))))
	if v572&int32(8) != 0 {
		goto L102
	} else {
		goto L111
	}
L111:
	;
	v576 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v518, int32(16), 8)))))
	v577 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 6, 1))))
	if base.Ui64(v576) < base.Ui64(int64(2)) {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v584 = int32(8)
	goto L114
L113:
	;
	v584 = int32(0)
	goto L114
L114:
	;
	v585 = v577&int32(247) | v584
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 6, 1))) = uint8(v585)
	goto L98
L115:
	;
	goto L106
L116:
	;
	v607 = v507 - v525
	if base.Ui32(v519) <= base.Ui32(int32(490)) {
		goto L118
	} else {
		goto L119
	}
L117:
	;
	v642 = v519 + v607
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 2))) = uint16(v642)
	goto L3
L118:
	;
	v610 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 0, 8)))
	v614 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, v31, v610, v518, v519, int32(1), v607&int32(65535))
	mBase = m.M
	v615 = m.ExcPending
	if v615 != 0 {
		goto L1
	} else {
		goto L121
	}
L119:
	;
	goto L120
L120:
	;
	v625 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 0, 8)))
	v629 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, v31, v625, v518, v519, int32(0), v607&int32(65535))
	mBase = m.M
	v630 = m.ExcPending
	if v630 != 0 {
		goto L1
	} else {
		goto L125
	}
L121:
	;
	if v521 == int32(0) {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	base.MemoryCopy(m, v614, v507, v519)
	goto L124
L123:
	;
	goto L124
L124:
	;
	v619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 516, 4))) = v614 + v519 - v619 - int32(8)
	goto L117
L125:
	;
	v631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 516, 4))) = v629 - v631 - int32(8)
	F__ZN9mtr_buf_t4pushEPKhj(m, l0+int32(168), v507, v519)
	mBase = m.M
	v639 = m.ExcPending
	if v639 != 0 {
		goto L1
	} else {
		goto L126
	}
L126:
	;
	goto L117
}
func F__ZN8Protocol11net_send_okEP3THDjjyyPKcb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int64
	_ = v5
	var v6 int64
	_ = v6
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v51 int32
	_ = v51
	var v58 int32
	_ = v58
	var v61 int64
	_ = v61
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v82 int32
	_ = v82
	var v89 int32
	_ = v89
	var v92 int64
	_ = v92
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v107 int64
	_ = v107
	var v112 int32
	_ = v112
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int64
	_ = v158
	var v167 int32
	_ = v167
	var v174 int32
	_ = v174
	var v177 int64
	_ = v177
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int64
	_ = v209
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v227 int32
	_ = v227
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v253 int32
	_ = v253
	var v259 int32
	_ = v259
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v316 int32
	_ = v316
	var v321 int32
	_ = v321
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v358 int32
	_ = v358
	v5 = l4
	v6 = l5
	v11 = m.G0
	v13 = v11 - int32(32)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 572, 1))))
	if v16 == int32(1) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v13 + int32(32)
	return v358
L2:
	;
	v19 = m.G0
	v21 = v19 - int32(544)
	m.G0 = v21
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 8))) = int64(522)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(18521900)
	v27 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 2))) = uint16(v27)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = v21 + int32(22)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 576, 4)))
	if v32 == v27 {
		v259 = int32(0)
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v263 = int32(0)
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 528, 4)))
	if v264 == v263 {
		v358 = v263
		goto L1
	} else {
		goto L93
	}
L5:
	;
	m.G0 = v21 + int32(544)
	v358 = v259
	goto L1
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = int32(1)
	if l7 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v39 = int32(-2)
	goto L9
L8:
	;
	v39 = int32(0)
	goto L9
L9:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 22, 1))) = uint8(v39)
	goto L13
L10:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v238 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 17, 1))) = uint8(v238)
	v240 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 1))))
	if v240 != int32(1) {
		v259 = v236
		goto L5
	} else {
		goto L87
	}
L11:
	;
	v236 = base.B2i32(v206 != int32(0))
	goto L10
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(18521900)
	F_abort(m)
	mBase = m.M
	v232 = m.ExcPending
	if v232 != 0 {
		goto L84
	} else {
		goto L86
	}
L13:
	;
	v42 = v21 + int32(23)
	if base.Ui64(v5) <= base.Ui64(int64(250)) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	v208 = int32(m.ExcTag)
	v209 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v21
	v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 1))))
	if v212 == int32(1) {
		goto L77
	} else {
		goto L78
	}
L16:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = v70 - v71
	if base.Ui64(v6) <= base.Ui64(int64(250)) {
		goto L27
	} else {
		goto L28
	}
L17:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))) = uint8(v5)
	v70 = v21 + int32(24)
	goto L16
L18:
	;
	goto L19
L19:
	;
	if base.Ui64(v5) <= base.Ui64(int64(65535)) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 1, 2))) = uint16(v5)
	v51 = int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))) = uint8(v51)
	v70 = v21 + int32(26)
	goto L16
L21:
	;
	goto L22
L22:
	;
	if base.Ui64(v5) <= base.Ui64(int64(16777215)) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 1, 2))) = uint16(v5)
	v58 = int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))) = uint8(v58)
	v61 = int64(base.Ui64(v5) >> (uint(int64(16)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 3, 1))) = uint8(v61)
	v70 = v21 + int32(27)
	goto L16
L24:
	;
	goto L25
L25:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 1, 8))) = v5
	v66 = int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))) = uint8(v66)
	v70 = v21 + int32(32)
	goto L16
L26:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	v103 = v101 - v102
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = v103
	v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7192, 8)))
	if v107&int64(8388608) == int64(0) {
		goto L36
	} else {
		goto L37
	}
L27:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 1))) = uint8(v6)
	v101 = v70 + int32(1)
	goto L26
L28:
	;
	goto L29
L29:
	;
	if base.Ui64(v6) <= base.Ui64(int64(65535)) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 1, 2))) = uint16(v6)
	v82 = int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 1))) = uint8(v82)
	v101 = v70 + int32(3)
	goto L26
L31:
	;
	goto L32
L32:
	;
	if base.Ui64(v6) <= base.Ui64(int64(16777215)) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 1, 2))) = uint16(v6)
	v89 = int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 1))) = uint8(v89)
	v92 = int64(base.Ui64(v6) >> (uint(int64(16)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 3, 1))) = uint8(v92)
	v101 = v70 + int32(4)
	goto L26
L34:
	;
	goto L35
L35:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 1, 8))) = v6
	v97 = int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 1))) = uint8(v97)
	v101 = v70 + int32(9)
	goto L26
L36:
	;
	v112 = l2 & int32(-16385)
	goto L38
L37:
	;
	v112 = l2
	goto L38
L38:
	;
	if v107&int64(512) != int64(0) {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v142 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 17, 1))) = uint8(v142)
	v145 = v112 & int32(16384)
	if v145 != 0 {
		goto L51
	} else {
		goto L52
	}
L40:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	v138 = v136 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = v138
	v140 = v138
	goto L39
L41:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v103)), 0, 2))) = uint16(v112)
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	v121 = v119 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = v121
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	v125 = int32(65535)
	if base.Ui32(v125) <= base.Ui32(l3) {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	goto L43
L43:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 648, 4)))
	if v130 == int32(0) {
		v140 = v103
		goto L39
	} else {
		goto L47
	}
L44:
	;
	v128 = v125
	goto L46
L45:
	;
	v128 = l3
	goto L46
L46:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123+v121)), 0, 2))) = uint16(v128)
	goto L40
L47:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v103)), 0, 2))) = uint16(v112)
	goto L40
L48:
	;
	v202 = l1 + int32(576)
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	v204 = F_my_net_write(m, v202, v203, v199)
	mBase = m.M
	v205 = m.ExcPending
	if v205 != 0 {
		goto L15
	} else {
		goto L74
	}
L49:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	v157 = v156 + v140
	v158 = base.I64_extend_i32_u(v155)
	if base.Ui64(v158) <= base.Ui64(int64(250)) {
		goto L58
	} else {
		goto L59
	}
L50:
	;
	v153 = F_strlen(m, l6)
	mBase = m.M
	v154 = l6
	v155 = v153
	goto L49
L51:
	;
	if l6 != 0 {
		goto L50
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	if l6 == int32(0) {
		v199 = v140
		goto L48
	} else {
		goto L55
	}
L54:
	;
	v154 = int32(8953159)
	v155 = int32(0)
	goto L49
L55:
	;
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 1))))
	if v150 == int32(0) {
		v199 = v140
		goto L48
	} else {
		goto L56
	}
L56:
	;
	goto L50
L57:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	v188 = v186 - v187
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = v188
	if v155 != 0 {
		goto L67
	} else {
		goto L68
	}
L58:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 1))) = uint8(v158)
	v186 = v157 + int32(1)
	goto L57
L59:
	;
	goto L60
L60:
	;
	if base.Ui64(v158) <= base.Ui64(int64(65535)) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 1, 2))) = uint16(v158)
	v167 = int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 1))) = uint8(v167)
	v186 = v157 + int32(3)
	goto L57
L62:
	;
	goto L63
L63:
	;
	if base.Ui64(v158) <= base.Ui64(int64(16777215)) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 1, 2))) = uint16(v158)
	v174 = int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 1))) = uint8(v174)
	v177 = int64(base.Ui64(v158) >> (uint(int64(16)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 3, 1))) = uint8(v177)
	v186 = v157 + int32(4)
	goto L57
L65:
	;
	goto L66
L66:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 1, 8))) = v158
	v182 = int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 1))) = uint8(v182)
	v186 = v157 + int32(9)
	goto L57
L67:
	;
	if v155 != 0 {
		goto L70
	} else {
		goto L71
	}
L68:
	;
	v193 = v188
	goto L69
L69:
	;
	v194 = v193 + v155
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = v194
	if v145 != 0 {
		goto L12
	} else {
		goto L73
	}
L70:
	;
	base.MemoryCopy(m, v187+v188, v154, v155)
	goto L72
L71:
	;
	goto L72
L72:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	v193 = v192
	goto L69
L73:
	;
	v199 = v194
	goto L48
L74:
	;
	if v204 != 0 {
		v236 = int32(1)
		goto L10
	} else {
		goto L75
	}
L75:
	;
	v206 = F_net_flush(m, v202)
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L15
	} else {
		goto L76
	}
L76:
	;
	goto L11
L77:
	;
	v215 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 1))) = uint8(v215)
	goto L80
L78:
	;
	goto L79
L79:
	;
	{
		m.ExcTag = uint32(v208)
		m.ExcVals[0] = uint64(v209)
		m.ExcPending = 1
	}
	goto L84
L80:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	F_my_free(m, v217)
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	goto L79
L82:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		goto L84
	} else {
		goto L85
	}
L83:
	;
	goto L81
L84:
	;
	return int32(0)
L85:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L86:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L87:
	;
	v243 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 1))) = uint8(v243)
	goto L88
L88:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	F_my_free(m, v245)
	mBase = m.M
	v247 = m.ExcPending
	if v247 != 0 {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	v259 = v236
	goto L5
L90:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L84
	} else {
		goto L92
	}
L91:
	;
	goto L89
L92:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = int32(64)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 8))) = int64(560)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v13 + int32(28)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v13 + int32(24)
	v279 = F_my_multi_malloc(m, int32(48), v13)
	mBase = m.M
	v280 = m.ExcPending
	if v280 != 0 {
		goto L84
	} else {
		goto L94
	}
L94:
	;
	if v279 == int32(0) {
		v358 = int32(1)
		goto L1
	} else {
		goto L95
	}
L95:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4)))
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4))) = v284
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 552, 4))) = v284
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 560, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 4))) = v284
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 560, 4))) = v289 + int32(12)
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 4, 4))) = v289
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 16, 8))) = v5
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 24, 8))) = v6
	if l6 != 0 {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 4, 4)))
	goto L101
L97:
	;
	goto L98
L98:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 528, 4)))
	if v327 != 0 {
		goto L108
	} else {
		goto L109
	}
L99:
	;
	goto L98
L100:
	;
	goto L99
L101:
	;
	v303 = v298 + int32(32)
	v304 = l6
	v305 = int32(511)
	goto L104
L103:
	;
	v321 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 1))) = uint8(v321)
	goto L100
L104:
	;
	v307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 1))) = uint8(v307)
	if v307 == int32(0) {
		goto L100
	} else {
		goto L106
	}
L105:
	;
	goto L103
L106:
	;
	v311 = int32(1)
	v312 = v303 + v311
	v316 = v305 - v311
	if v316 != 0 {
		v303 = v312
		v304 = v304 + v311
		v305 = v316
		goto L104
	} else {
		goto L107
	}
L107:
	;
	goto L105
L108:
	;
	v328 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10448, 1))))
	if v328 == int32(1) {
		goto L111
	} else {
		goto L112
	}
L109:
	;
	goto L110
L110:
	;
	v348 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 552, 4))) = v348
	v358 = v348
	goto L1
L111:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10340, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10340, 4))) = v331 & int32(-9)
	goto L113
L112:
	;
	goto L113
L113:
	;
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 552, 4)))
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 8, 4))) = l2
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 552, 4)))
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 4, 4)))
	v341 = int32(65535)
	if base.Ui32(v341) <= base.Ui32(l3) {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	v344 = v341
	goto L116
L115:
	;
	v344 = l3
	goto L116
L116:
	;
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
	if v345 != 0 {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v346 = int32(0)
	goto L119
L118:
	;
	v346 = v344
	goto L119
L119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 4, 4))) = v346
	goto L110
}
func F__ZN8Protocol22end_partial_result_setEP3THD(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10340, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 124, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, v3, int32(0))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return
	} else {
		return
	}
}
func F__ZN8SEQUENCE18read_stored_valuesEP5TABLE(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int64
	_ = v64
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int64
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int64
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int64
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int64
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int64
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int64
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int64
	_ = v118
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int64
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int64
	_ = v140
	var v142 int64
	_ = v142
	var v146 int64
	_ = v146
	var v148 int64
	_ = v148
	var v150 int64
	_ = v150
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v163 int64
	_ = v163
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v173 int64
	_ = v173
	var v179 int64
	_ = v179
	var v185 int64
	_ = v185
	var v187 int64
	_ = v187
	var v192 int64
	_ = v192
	var v194 int64
	_ = v194
	var v196 int64
	_ = v196
	var v204 int64
	_ = v204
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = int32(17026776)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = int32(0)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v22 = v14 + int32(8)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 10680, 4)))
	if v24 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4))) = v24
	} else {
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 10680, 4))) = v22
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 336, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 336, 4))) = v28 + int32(312)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 300, 4)))
	v37 = m.T0[v36].(func(*base.Module, int32, int32, int32) int32)(m, v32, v33, int32(64))
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		return int32(0)
	} else {
		if v37 != 0 {
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 472, 4))) = int32(2)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 336, 4))) = v27
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 10680, 4)))
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 10680, 4))) = v46
			if v37 == int32(194) {
				v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 10463, 1))))
				if v51 != 0 {
					v216 = int32(0)
					m.G0 = v14 + int32(16)
					return v216
				} else {
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 40, 4)))
					m.T0[v56].(func(*base.Module, int32, int32, int32))(m, v53, v37, int32(0))
					mBase = m.M
					v58 = m.ExcPending
					if v58 != 0 {
						return int32(0)
					} else {
						v216 = v37
						m.G0 = v14 + int32(16)
						return v216
					}
				}
			} else {
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 40, 4)))
				m.T0[v56].(func(*base.Module, int32, int32, int32))(m, v53, v37, int32(0))
				mBase = m.M
				v58 = m.ExcPending
				if v58 != 0 {
					return int32(0)
				} else {
					v216 = v37
					m.G0 = v14 + int32(16)
					return v216
				}
			}
		} else {
			v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 367, 1))))
			if v61 != 0 {
				v62 = int32(456)
			} else {
				v62 = int32(448)
			}
			v63 = v32 + v62
			v64 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 8))) = v64 + int64(1)
			v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 472, 4))) = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 336, 4))) = v27
			v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
			v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
			v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
			v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 116, 4)))
			v76 = m.T0[v75].(func(*base.Module, int32) int64)(m, v73)
			mBase = m.M
			v77 = m.ExcPending
			if v77 != 0 {
				return int32(0)
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v76
				v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
				v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4)))
				v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
				v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 116, 4)))
				v83 = m.T0[v82].(func(*base.Module, int32) int64)(m, v80)
				mBase = m.M
				v84 = m.ExcPending
				if v84 != 0 {
					return int32(0)
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v83
					v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
					v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 4)))
					v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 116, 4)))
					v90 = m.T0[v89].(func(*base.Module, int32) int64)(m, v87)
					mBase = m.M
					v91 = m.ExcPending
					if v91 != 0 {
						return int32(0)
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v90
						v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
						v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 12, 4)))
						v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
						v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 116, 4)))
						v97 = m.T0[v96].(func(*base.Module, int32) int64)(m, v94)
						mBase = m.M
						v98 = m.ExcPending
						if v98 != 0 {
							return int32(0)
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = v97
							v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
							v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 4)))
							v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
							v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 116, 4)))
							v104 = m.T0[v103].(func(*base.Module, int32) int64)(m, v101)
							mBase = m.M
							v105 = m.ExcPending
							if v105 != 0 {
								return int32(0)
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8))) = v104
								v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
								v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 20, 4)))
								v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4)))
								v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 116, 4)))
								v111 = m.T0[v110].(func(*base.Module, int32) int64)(m, v108)
								mBase = m.M
								v112 = m.ExcPending
								if v112 != 0 {
									return int32(0)
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8))) = v111
									v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
									v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 24, 4)))
									v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 116, 4)))
									v118 = m.T0[v117].(func(*base.Module, int32) int64)(m, v115)
									mBase = m.M
									v119 = m.ExcPending
									if v119 != 0 {
										return int32(0)
									} else {
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(base.B2i32(v118 != int64(0)))
										v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
										v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 28, 4)))
										v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
										v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 116, 4)))
										v127 = m.T0[v126].(func(*base.Module, int32) int64)(m, v124)
										mBase = m.M
										v128 = m.ExcPending
										if v128 != 0 {
											return int32(0)
										} else {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = v127
											v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
											v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
											v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4)))
											v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 240, 4)))
											v134 = m.T0[v133].(func(*base.Module, int32) int32)(m, v131)
											mBase = m.M
											v135 = m.ExcPending
											if v135 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v134
												v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
												v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4)))
												v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 96, 1))))
												v140 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v140
												v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v142
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = int32(-1)
												v146 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8))) = v146
												v148 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 8))) = v148
												v150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8))) = v150
												v153 = int32(base.Ui32(v139) >> (uint(int32(5)) % 32))
												v155 = v153 & int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))) = uint8(v155)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))) = uint8(v155)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))) = uint8(v155)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))) = uint8(v155)
												if v150 == int64(0) {
													v163 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27403172, 0, 4))))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8))) = v163
													if v163 != int64(1) {
														v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403176, 0, 4)))
														v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403172, 0, 4)))
														v171 = base.I32_rem_u_s(v168, v170)
														v173 = base.I64_extend_i32_u(v171)
													} else {
														v173 = int64(0)
													}
													if v153&int32(1) == int32(0) {
														v179 = base.I64_rem_s(v148, v163)
														v185 = base.I64_rem_s(v163+v173-(v179+v179>>(uint(int64(63))%64)&v163), v163)
														if v142 < v148 {
															v204 = v142 + int64(1)
														} else {
															v187 = v185 + v148
															if v142 < v187 {
																v204 = v142 + int64(1)
															} else {
																if v142-v185 < v148 {
																	v204 = v142 + int64(1)
																} else {
																	v204 = v187
																}
															}
														}
													} else {
														v192 = base.I64_rem_u_s(v148, v163)
														v194 = base.I64_rem_s(v163+v173-v192, v163)
														if base.Ui64(v142) < base.Ui64(v148) {
															v204 = v142 + int64(1)
														} else {
															v196 = v194 + v148
															if base.Ui64(v142) < base.Ui64(v196) {
																v204 = v142 + int64(1)
															} else {
																if base.Ui64(v148) <= base.Ui64(v142-v194) {
																	v204 = v196
																} else {
																	v204 = v142 + int64(1)
																}
															}
														}
													}
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 8))) = v204
												} else {
												}
												v209 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 1))) = uint8(v209)
												v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 10680, 4)))
												v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 4, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 10680, 4))) = v213
												v216 = v209
												m.G0 = v14 + int32(16)
												return v216
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN8Sql_pathaSERKS_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if v8 != 0 {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		F_my_free(m, v9)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return
		} else {
			v12 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v12
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v14
			if v14 == v12 {
				return
			} else {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414736, 0, 4)))
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v23 = l1 + v14<<(uint(int32(3))%32)
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23-int32(8))), 0, 4)))
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23-int32(4))), 0, 4)))
				v35 = F_my_memdup(m, v20, v26+v29-v20+int32(1), int32(16))
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return
				} else {
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4)))
					if v37 == int32(0) {
					} else {
						v40 = l0
						v42 = l1
						v46 = int32(0)
						for {
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
							v48 = int32(4)
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v48)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+v48)), 0, 4))) = v52
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = v35 + (v47 - v20)
							v57 = int32(8)
							v62 = v46 + int32(1)
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4)))
							if base.Ui32(v62) < base.Ui32(v63) {
								v40 = v40 + v57
								v42 = v42 + v57
								v46 = v62
								continue
							} else {
								break
							}
							break
						}
					}
					return
				}
			}
		}
	} else {
		v12 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v12
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v14
		if v14 == v12 {
			return
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414736, 0, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v23 = l1 + v14<<(uint(int32(3))%32)
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23-int32(8))), 0, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23-int32(4))), 0, 4)))
			v35 = F_my_memdup(m, v20, v26+v29-v20+int32(1), int32(16))
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				return
			} else {
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4)))
				if v37 == int32(0) {
				} else {
					v40 = l0
					v42 = l1
					v46 = int32(0)
					for {
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
						v48 = int32(4)
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v48)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+v48)), 0, 4))) = v52
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = v35 + (v47 - v20)
						v57 = int32(8)
						v62 = v46 + int32(1)
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4)))
						if base.Ui32(v62) < base.Ui32(v63) {
							v40 = v40 + v57
							v42 = v42 + v57
							v46 = v62
							continue
						} else {
							break
						}
						break
					}
				}
				return
			}
		}
	}
}
func F__ZN8TR_tableC2EP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v15 int32
	_ = v15
	var v18 int64
	_ = v18
	var v21 int64
	_ = v21
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	v3 = l2
	v6 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1308, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4))) = l1
	base.MemoryFill(m, l0, v6, int32(1304))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 578, 1))) = uint8(v3)
	if v3 != 0 {
		v15 = int32(13)
	} else {
		v15 = int32(3)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4))) = v15
	v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18632632, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 8))) = v18
	v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18632656, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 8))) = v21
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 8))) = v21
	if v3 != 0 {
		v31 = int32(4)
	} else {
		v31 = int32(3)
	}
	F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, l0+int32(756), int32(2), base.I32_wrap_i64(v18), base.I32_wrap_i64(v21), v31, int32(1), int32(8595252), int32(2687))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		return int32(0)
	} else {
		return l0
	}
}
func F__ZN8TR_tableD2Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v29 int64
	_ = v29
	v3 = m.G0
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	if v4 != 0 {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 212, 4))) = int32(0)
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1308, 4)))
		F__Z15close_log_tableP3THDP18Open_tables_backup(m, v8, v9)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			m.ExcPending = 0
			m.G0 = v3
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
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1308, 4)))
			if v18 != 0 {
				if v18 == int32(0) {
				} else {
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
					if v22 == int32(0) {
					} else {
						v26 = F_malloc_usable_size(m, v18)
						mBase = m.M
						v29 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v26))
					}
				}
				F_dlfree(m, v18)
				mBase = m.M
			} else {
			}
			return
		}
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1308, 4)))
		if v18 != 0 {
			if v18 == int32(0) {
			} else {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
				if v22 == int32(0) {
				} else {
					v26 = F_malloc_usable_size(m, v18)
					mBase = m.M
					v29 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v26))
				}
			}
			F_dlfree(m, v18)
			mBase = m.M
		} else {
		}
		return
	}
}
func F__ZN8Temporal23str_to_datetime_or_dateEP3THDP20st_mysql_time_statusPKcmPK15charset_info_st11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	v16 = m.G0
	v18 = v16 - int32(48)
	m.G0 = v18
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 13, 1))))
	if v20&int32(32) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v80
	v92 = int32(1)
	v98 = m.G0
	v100 = v98 - int32(32)
	m.G0 = v100
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 24, 4))) = v80
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 28, 4))) = v79
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(0)
	v115 = F_find_body(m, v100+int32(23), v79, v80, l0, l2, v100+int32(28), v100+int32(24))
	mBase = m.M
	if v115 != 0 {
		v138 = v92
		goto L15
	} else {
		goto L16
	}
L2:
	;
	v26 = v18 + int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = v26
	v35 = l3
	v36 = int32(0)
	goto L6
L3:
	;
	goto L4
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = l3
	v79 = l3
	v80 = l4
	goto L1
L5:
	;
	v72 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 1))) = uint8(v72)
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(4))), 0, 4)))
	v79 = v74
	v80 = v69
	goto L1
L6:
	;
	v47 = v36 + v26
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 104, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 20, 4)))
	v52 = m.T0[v51].(func(*base.Module, int32, int32, int32, int32) int32)(m, l5, v18+int32(44), v35, l3+l4)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v69 = int32(31)
	v70 = v18 + int32(43)
	goto L5
L8:
	;
	return int32(0)
L9:
	;
	if v52 <= int32(0) {
		v69 = v36
		v70 = v47
		goto L5
	} else {
		goto L10
	}
L10:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 4)))
	if base.Ui32(int32(127)) < base.Ui32(v58) {
		v69 = v36
		v70 = v47
		goto L5
	} else {
		goto L11
	}
L11:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))) = uint8(v58)
	v64 = v36 + int32(1)
	if v64 != int32(31) {
		v35 = v35 + v52
		v36 = v64
		goto L6
	} else {
		goto L12
	}
L12:
	;
	goto L7
L13:
	;
	m.G0 = v18 + int32(48)
	return v152
L14:
	;
	if v138 != 0 {
		v152 = v92
		goto L13
	} else {
		goto L20
	}
L15:
	;
	m.G0 = v100 + int32(32)
	goto L14
L16:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 28, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 24, 4)))
	v123 = F_str_to_datetime_or_date_body(m, v116, v117, l0, base.I64_extend_i32_u(l6&int32(58720256)), int32(1), l2, v100+int32(16), v100+int32(12))
	mBase = m.M
	if v123 != 0 {
		v138 = v92
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 23, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))) = uint8(v124)
	v126 = int32(0)
	if v124 == v126 {
		v138 = v126
		goto L15
	} else {
		goto L18
	}
L18:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v129 == int32(2) {
		v138 = v126
		goto L15
	} else {
		goto L19
	}
L19:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v132 | int32(2)
	v138 = int32(1)
	goto L15
L20:
	;
	if l6&int32(96) != int32(64) {
		v152 = int32(0)
		goto L13
	} else {
		goto L21
	}
L21:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v150 = F__ZN8Temporal26add_nanoseconds_with_roundEP3THDPi16date_conv_mode_tm(m, l0, l1, l2, l6&int32(58720285), v149)
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L8
	} else {
		goto L22
	}
L22:
	;
	v152 = v150
	goto L13
}
func F__ZN8Temporal24push_conversion_warningsEP3THDbiPKcS3_S3_S3_S3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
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
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	v11 = m.G0
	v13 = v11 - int32(560)
	m.G0 = v13
	if l2&int32(15) != 0 {
		F__ZN3THD37push_warning_wrong_or_truncated_valueEN21Sql_state_errno_level18enum_warning_levelEbPKcS3_S3_S3_S3_(m, l0, l1, l3, l7, l4, l5, l6)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return
		} else {
			m.G0 = v13 + int32(560)
			return
		}
	} else {
		if l2&int32(16) == int32(0) {
			m.G0 = v13 + int32(560)
			return
		} else {
			if l6 != 0 {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522116, 0, 4)))
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 40, 4)))
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1464, 4)))
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 688, 4)))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 64, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(32))), 0, 4))) = l6
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(36))), 0, 4))) = v31
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = l3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = l7
				if l4 != 0 {
					v41 = l4
				} else {
					v41 = int32(8953159)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = v41
				if l5 != 0 {
					v44 = l5
				} else {
					v44 = int32(8953159)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4))) = v44
				v52 = m.T0[v25].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18522012), v13+int32(48), int32(512), v28, v13+int32(16))
				mBase = m.M
				v53 = m.ExcPending
				if v53 != 0 {
					return
				} else {
					F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, l0, int32(0), int32(1292), v13+int32(48))
					mBase = m.M
					v59 = m.ExcPending
					if v59 != 0 {
						return
					} else {
						m.G0 = v13 + int32(560)
						return
					}
				}
			} else {
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522116, 0, 4)))
				v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 40, 4)))
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
				v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 1168, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = l3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = l7
				v72 = m.T0[v62].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18522012), v13+int32(48), int32(512), v65, v13)
				mBase = m.M
				v73 = m.ExcPending
				if v73 != 0 {
					return
				} else {
					F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, l0, int32(0), int32(1292), v13+int32(48))
					mBase = m.M
					v79 = m.ExcPending
					if v79 != 0 {
						return
					} else {
						m.G0 = v13 + int32(560)
						return
					}
				}
			}
		}
	}
}
func F__ZN8feedback8Url_http9set_proxyEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v83 int32
	_ = v83
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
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
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v8 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	F_my_free(m, v9)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	v18 = l0 + int32(44)
	v20 = l0 + int32(36)
	v21 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4))) = v21
	if l1 == v21 {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	return int32(0)
L5:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	F_my_free(m, v14)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	goto L3
L7:
	;
	return int32(0)
L8:
	;
	if l2 == int32(0) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 40, 4)))
	v32 = l1
	v33 = l1
	v34 = l2
	goto L10
L10:
	;
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(1)+v39)), 0, 1))))
	if v41&int32(8) == int32(0) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	goto L7
L12:
	;
	v48 = v33
	v50 = v39
	goto L15
L13:
	;
	goto L14
L14:
	;
	v134 = int32(1)
	v139 = v34 - v134
	if v139 != 0 {
		v32 = v32 + v134
		v33 = v33 + v134
		v34 = v139
		goto L10
	} else {
		goto L31
	}
L15:
	;
	v54 = v50 & int32(255)
	if v54 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4))) = v48 - v32
	if v33 == v48 {
		goto L7
	} else {
		goto L20
	}
L17:
	;
	goto L16
L18:
	;
	if v54 == int32(58) {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 1, 1))))
	v48 = v48 + int32(1)
	v50 = v59
	goto L15
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = int32(0)
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 1))))
	if v68 != int32(58) {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	v125 = F_my_strndup(m, v122, v123, int32(16))
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L4
	} else {
		goto L29
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(8821779)
	goto L21
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v48 + int32(1)
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 1, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v74-int32(48))&int32(255)) {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v83 = int32(1)
	goto L25
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = v83
	v91 = int32(1)
	v92 = v83 + v91
	v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+v48+v91)), 0, 1))))
	if base.Ui32((v95-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		v83 = v92
		goto L25
	} else {
		goto L27
	}
L26:
	;
	if v92 != int32(1) {
		goto L21
	} else {
		goto L28
	}
L27:
	;
	goto L26
L28:
	;
	goto L22
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v125
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	v131 = F_my_strndup(m, v128, v129, int32(16))
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L4
	} else {
		goto L30
	}
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v131
	goto L7
L31:
	;
	goto L11
}
func F__ZN8sp_instr16print_fetch_intoEP6String4ListI15sp_fetch_targetE(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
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
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v81 int64
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
	if v8 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v12 = l0 + int32(4)
	v14 = v8
	v17 = v7
	goto L3
L3:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	v22 = m.T0[v21].(func(*base.Module, int32) int32)(m, v19)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	goto L1
L5:
	;
	return
L6:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	v28 = v24 + (v25 + v26)
	v31 = F__ZN13Binary_string11realloc_rawEm(m, v12, v28+int32(11))
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	if v31 != 0 {
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v37 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+(v28+int32(10)))), 0, 1))) = uint8(v37)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v42 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+v40)), 0, 1))) = uint8(v42)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v45 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v44 + v45
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	v52 = v49 + v45
	if v52 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	v64 = v61 + int32(1)
	if v64 != 0 {
		goto L14
	} else {
		goto L15
	}
L10:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	base.MemoryCopy(m, v53+v54, v48, v52)
	goto L12
L11:
	;
	goto L12
L12:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v57 + v49
	goto L9
L13:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v75 = int32(64)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+v73)), 0, 1))) = uint8(v75)
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v77 + int32(1)
	v81 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	v85 = v83 + v84
	v87 = F_longlong10_to_str(m, v81, v85, int32(10))
	mBase = m.M
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v87 - v85 + v89
	goto L17
L14:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	base.MemoryCopy(m, v65+v66, v60, v64)
	goto L16
L15:
	;
	goto L16
L16:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v69 + v61
	goto L13
L17:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4)))
	if v93 != 0 {
		v14 = v93
		v17 = v92
		goto L3
	} else {
		goto L18
	}
L18:
	;
	goto L4
}
