package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN14Explain_delete13print_explainEP13Explain_queryP18select_result_sinkhb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 1))))
	if v6 == int32(1) {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18767380, 0, 4)))
		v15 = F__Z26print_explain_message_lineP18select_result_sinkhbjPKcPyS2_(m, l2, l3, l4, int32(1), v10, l0+int32(352), v14)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			return v15
		}
	} else {
		v20 = F__ZN14Explain_update13print_explainEP13Explain_queryP18select_result_sinkhb(m, l0, l1, l2, l3, l4)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			return v20
		}
	}
}
func F__ZN14Explain_insert13print_explainEP13Explain_queryP18select_result_sinkhb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v116 int32
	_ = v116
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v11 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v42 = int32(0)
	F__ZL17print_explain_rowP18select_result_sinkhbjPKcS2_S2_9join_typeP11String_listS2_S2_S2_PyPddS2_(m, l2, l3, l4, int32(8724702), v40, v42, int32(6), v42, v42, v42, v42, v42, float64(100), v42)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L13
	} else {
		goto L16
	}
L2:
	;
	v40 = int32(8951523)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 1))))
	if v16 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v11)), 0, 1))))
	if v20 == int32(0) {
		v40 = v11
		goto L1
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v24 = l0 + int32(48)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if base.Ui32(v25) <= base.Ui32(v15) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L7
L9:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v40 = v38
	goto L1
L10:
	;
	v29 = F__ZN13Binary_string11realloc_rawEm(m, v24, v15+int32(1))
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	v34 = v11
	goto L12
L12:
	;
	v36 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+v15)), 0, 1))) = uint8(v36)
	goto L9
L13:
	;
	return int32(0)
L14:
	;
	if v29 != 0 {
		goto L9
	} else {
		goto L15
	}
L15:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v34 = v33
	goto L12
L16:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if int32(0) < v55 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v58 = int32(0)
	v66 = v58
	v67 = v58
	v69 = v55
	goto L20
L18:
	;
	v116 = v42
	goto L19
L19:
	;
	return v116
L20:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+v66)), 0, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if base.Ui32(v72) < base.Ui32(v73) {
		goto L24
	} else {
		goto L25
	}
L21:
	;
	v116 = int32(0)
	goto L19
L22:
	;
	v103 = v67 + int32(1)
	if v103 < v99 {
		v66 = v66 + int32(4)
		v67 = v103
		v69 = v99
		goto L20
	} else {
		goto L34
	}
L23:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 8, 4)))
	v93 = m.T0[v92].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v90, l1, l2, l3, l4)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L13
	} else {
		goto L30
	}
L24:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75+v72<<(uint(int32(2))%32))), 0, 4)))
	if v79 != 0 {
		v90 = v79
		goto L23
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	if base.Ui32(v81) <= base.Ui32(v72) {
		v99 = v69
		goto L22
	} else {
		goto L28
	}
L27:
	;
	goto L26
L28:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+v72<<(uint(int32(2))%32))), 0, 4)))
	if v87 == int32(0) {
		v99 = v69
		goto L22
	} else {
		goto L29
	}
L29:
	;
	v90 = v87
	goto L23
L30:
	;
	if v93 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	return int32(1)
L32:
	;
	goto L33
L33:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v99 = v97
	goto L22
L34:
	;
	goto L21
}
func F__ZN14Explain_insert18print_explain_jsonEP13Explain_queryP11Json_writerb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	v6 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8580808))
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		F__ZN11Json_writer12start_objectEv(m, v6)
		v9 = m.ExcPending
		if v9 != 0 {
			return
		} else {
			v11 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8666938))
			v12 = m.ExcPending
			if v12 != 0 {
				return
			} else {
				F__ZN11Json_writer6add_llEx(m, v11, int64(1))
				v15 = m.ExcPending
				if v15 != 0 {
					return
				} else {
					v17 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8647193))
					v18 = m.ExcPending
					if v18 != 0 {
						return
					} else {
						F__ZN11Json_writer12start_objectEv(m, v17)
						v20 = m.ExcPending
						if v20 != 0 {
							return
						} else {
							v22 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8637282))
							v23 = m.ExcPending
							if v23 != 0 {
								return
							} else {
								F__ZN11Json_writer7add_strERK6String(m, v22, l0+int32(44))
								v27 = m.ExcPending
								if v27 != 0 {
									return
								} else {
									F__ZN11Json_writer10end_objectEv(m, l2)
									v29 = m.ExcPending
									if v29 != 0 {
										return
									} else {
										F__ZN12Explain_node31print_explain_json_for_childrenEP13Explain_queryP11Json_writerb(m, l0, l1, l2, l3)
										v31 = m.ExcPending
										if v31 != 0 {
											return
										} else {
											F__ZN11Json_writer10end_objectEv(m, l2)
											v33 = m.ExcPending
											if v33 != 0 {
												return
											} else {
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
		}
	}
}
func F__ZN14Explain_select18print_explain_jsonEP13Explain_queryP11Json_writerb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int64
	_ = v41
	var v43 int32
	_ = v43
	var v44 int64
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int64
	_ = v50
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int64
	_ = v59
	var v61 int32
	_ = v61
	var v62 int64
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int64
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int64
	_ = v90
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v109 int32
	_ = v109
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int64
	_ = v145
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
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
	var v195 int64
	_ = v195
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v212 float64
	_ = v212
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 float64
	_ = v218
	var v220 int32
	_ = v220
	var v223 int64
	_ = v223
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int64
	_ = v229
	var v231 int32
	_ = v231
	var v232 int64
	_ = v232
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int64
	_ = v238
	var v243 int64
	_ = v243
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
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
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v327 int32
	_ = v327
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	v5 = int32(0)
	v10 = F__ZN12Explain_node24print_explain_json_cacheEP11Json_writerb(m, l0, l2, l3)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v12 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v128 != 0 {
		goto L48
	} else {
		goto L49
	}
L4:
	;
	v16 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8554518))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	F__ZN11Json_writer12start_objectEv(m, v16)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L1
	} else {
		goto L6
	}
L6:
	;
	if l3 == int32(0) {
		goto L3
	} else {
		goto L7
	}
L7:
	;
	v23 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8415051))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	if base.Ui32(v25) <= base.Ui32(int32(6)) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25<<(uint(int32(2))%32))), 16949492, 4)))
	v32 = v30
	goto L11
L10:
	;
	v32 = int32(8670327)
	goto L11
L11:
	;
	F__ZN11Json_writer7add_strEPKc(m, v23, v32)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 8)))
	if v35 != int64(0) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v39 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8468744))
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L1
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 56, 8)))
	if v44 != int64(0) {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 8)))
	F__ZN11Json_writer7add_ullEy(m, v39, v41)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L1
	} else {
		goto L17
	}
L17:
	;
	goto L15
L18:
	;
	v48 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8468545))
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L1
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 64, 8)))
	if v53 != int64(0) {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 56, 8)))
	F__ZN11Json_writer7add_ullEy(m, v48, v50)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L1
	} else {
		goto L22
	}
L22:
	;
	goto L20
L23:
	;
	v57 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8494916))
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L1
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8)))
	if v62 != int64(0) {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	v59 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 64, 8)))
	F__ZN11Json_writer7add_ullEy(m, v57, v59)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L1
	} else {
		goto L27
	}
L27:
	;
	goto L25
L28:
	;
	v66 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8610586))
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L1
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
	if v71 != 0 {
		goto L33
	} else {
		goto L34
	}
L31:
	;
	v68 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8)))
	F__ZN11Json_writer8add_sizeEx(m, v66, v68)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L1
	} else {
		goto L32
	}
L32:
	;
	goto L30
L33:
	;
	v73 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8481856))
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L1
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	goto L3
L36:
	;
	F__ZN11Json_writer11start_arrayEv(m, v73)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L1
	} else {
		goto L37
	}
L37:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
	if v77 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v83 = int32(0)
	v86 = v5
	goto L41
L39:
	;
	goto L40
L40:
	;
	F__ZN11Json_writer9end_arrayEv(m, l2)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L1
	} else {
		goto L45
	}
L41:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
	v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88+v86)), 0, 8)))
	F__ZN11Json_writer7add_ullEy(m, l2, v90)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L1
	} else {
		goto L43
	}
L42:
	;
	goto L40
L43:
	;
	v96 = v83 + int32(1)
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
	if base.Ui32(v96) < base.Ui32(v97) {
		v83 = v96
		v86 = v86 + int32(8)
		goto L41
	} else {
		goto L44
	}
L44:
	;
	goto L42
L45:
	;
	goto L35
L46:
	;
	F__ZN11Json_writer10end_objectEv(m, l2)
	mBase = m.M
	v346 = m.ExcPending
	if v346 != 0 {
		goto L1
	} else {
		goto L141
	}
L47:
	;
	v188 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8580808))
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L1
	} else {
		goto L70
	}
L48:
	;
	v138 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8580808))
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L1
	} else {
		goto L52
	}
L49:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18767424, 0, 4)))
	if v129 == v131 {
		goto L48
	} else {
		goto L50
	}
L50:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18767428, 0, 4)))
	if v129 != v134 {
		goto L47
	} else {
		goto L51
	}
L51:
	;
	goto L48
L52:
	;
	F__ZN11Json_writer12start_objectEv(m, v138)
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L1
	} else {
		goto L53
	}
L53:
	;
	v143 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8666938))
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L1
	} else {
		goto L54
	}
L54:
	;
	v145 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))))
	F__ZN11Json_writer6add_llEx(m, v143, v145)
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L1
	} else {
		goto L55
	}
L55:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v150 = v148 - int32(1)
	if base.Ui32(v150) <= base.Ui32(int32(2)) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150<<(uint(int32(2))%32))), 16949456, 4)))
	v157 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8556009))
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L1
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	v163 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8647193))
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L1
	} else {
		goto L61
	}
L59:
	;
	F__ZN11Json_writer7add_strEPKc(m, v157, v155)
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L1
	} else {
		goto L60
	}
L60:
	;
	goto L58
L61:
	;
	F__ZN11Json_writer12start_objectEv(m, v163)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L1
	} else {
		goto L62
	}
L62:
	;
	v168 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8653847))
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L1
	} else {
		goto L63
	}
L63:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18767424, 0, 4)))
	if v171 == v173 {
		v180 = int32(8669555)
		goto L64
	} else {
		goto L65
	}
L64:
	;
	F__ZN11Json_writer7add_strEPKc(m, v168, v180)
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L1
	} else {
		goto L67
	}
L65:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18767428, 0, 4)))
	if v177 == v171 {
		v180 = int32(8456033)
		goto L64
	} else {
		goto L66
	}
L66:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v180 = v179
	goto L64
L67:
	;
	F__ZN11Json_writer10end_objectEv(m, l2)
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L1
	} else {
		goto L68
	}
L68:
	;
	F__ZN12Explain_node31print_explain_json_for_childrenEP13Explain_queryP11Json_writerb(m, l0, l1, l2, l3)
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L1
	} else {
		goto L69
	}
L69:
	;
	goto L46
L70:
	;
	F__ZN11Json_writer12start_objectEv(m, v188)
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L1
	} else {
		goto L71
	}
L71:
	;
	v193 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8666938))
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L1
	} else {
		goto L72
	}
L72:
	;
	v195 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))))
	F__ZN11Json_writer6add_llEx(m, v193, v195)
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L1
	} else {
		goto L73
	}
L73:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v200 = v198 - int32(1)
	if base.Ui32(v200) <= base.Ui32(int32(2)) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200<<(uint(int32(2))%32))), 16949456, 4)))
	v207 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8556009))
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L1
	} else {
		goto L77
	}
L75:
	;
	goto L76
L76:
	;
	v212 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8)))
	if base.F64_ne(v212, float64(0)) != 0 {
		goto L79
	} else {
		goto L80
	}
L77:
	;
	F__ZN11Json_writer7add_strEPKc(m, v207, v205)
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L1
	} else {
		goto L78
	}
L78:
	;
	goto L76
L79:
	;
	v216 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8436255))
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		goto L1
	} else {
		goto L82
	}
L80:
	;
	goto L81
L81:
	;
	if l3 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L82:
	;
	v218 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8)))
	F__ZN11Json_writer10add_doubleEd(m, v216, v218)
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L1
	} else {
		goto L83
	}
L83:
	;
	goto L81
L84:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v248 != 0 {
		goto L92
	} else {
		goto L93
	}
L85:
	;
	v223 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
	if v223 == int64(0) {
		goto L84
	} else {
		goto L86
	}
L86:
	;
	v227 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8468744))
	mBase = m.M
	v228 = m.ExcPending
	if v228 != 0 {
		goto L1
	} else {
		goto L87
	}
L87:
	;
	v229 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
	F__ZN11Json_writer6add_llEx(m, v227, v229)
	mBase = m.M
	v231 = m.ExcPending
	if v231 != 0 {
		goto L1
	} else {
		goto L88
	}
L88:
	;
	v232 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8)))
	if v232 == int64(0) {
		goto L84
	} else {
		goto L89
	}
L89:
	;
	v236 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8478175))
	mBase = m.M
	v237 = m.ExcPending
	if v237 != 0 {
		goto L1
	} else {
		goto L90
	}
L90:
	;
	v238 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8)))
	v243 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395216, 0, 8)))
	F__ZN11Json_writer10add_doubleEd(m, v236, base.F64_div(base.F64_mul(base.F64_convert_i64_u(v238), float64(1000)), base.F64_convert_i64_u(v243)))
	mBase = m.M
	v247 = m.ExcPending
	if v247 != 0 {
		goto L1
	} else {
		goto L91
	}
L91:
	;
	goto L84
L92:
	;
	v250 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8549109))
	mBase = m.M
	v251 = m.ExcPending
	if v251 != 0 {
		goto L1
	} else {
		goto L95
	}
L93:
	;
	goto L94
L94:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	if v255 != 0 {
		goto L97
	} else {
		goto L98
	}
L95:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	F__ZL10write_itemP11Json_writerP4Item(m, l2, v252)
	mBase = m.M
	v254 = m.ExcPending
	if v254 != 0 {
		goto L1
	} else {
		goto L96
	}
L96:
	;
	goto L94
L97:
	;
	v257 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8549225))
	mBase = m.M
	v258 = m.ExcPending
	if v258 != 0 {
		goto L1
	} else {
		goto L100
	}
L98:
	;
	goto L99
L99:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v262 == int32(0) {
		goto L103
	} else {
		goto L104
	}
L100:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	F__ZL10write_itemP11Json_writerP4Item(m, l2, v259)
	mBase = m.M
	v261 = m.ExcPending
	if v261 != 0 {
		goto L1
	} else {
		goto L101
	}
L101:
	;
	goto L99
L102:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	if v278 != 0 {
		goto L113
	} else {
		goto L114
	}
L103:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	if v265 != int32(3) {
		goto L102
	} else {
		goto L106
	}
L104:
	;
	goto L105
L105:
	;
	v269 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8549168))
	mBase = m.M
	v270 = m.ExcPending
	if v270 != 0 {
		goto L1
	} else {
		goto L107
	}
L106:
	;
	goto L105
L107:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v271 != 0 {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	F__ZL10write_itemP11Json_writerP4Item(m, l2, v271)
	mBase = m.M
	v273 = m.ExcPending
	if v273 != 0 {
		goto L1
	} else {
		goto L111
	}
L109:
	;
	goto L110
L110:
	;
	F__ZN11Json_writer7add_strEPKc(m, l2, int32(8824529))
	mBase = m.M
	v276 = m.ExcPending
	if v276 != 0 {
		goto L1
	} else {
		goto L112
	}
L111:
	;
	goto L102
L112:
	;
	goto L102
L113:
	;
	v283 = v278
	v285 = v5
	goto L116
L114:
	;
	goto L115
L115:
	;
	F__ZN18Explain_basic_join26print_explain_json_internsEP13Explain_queryP11Json_writerb(m, l0, l1, l2, l3)
	mBase = m.M
	v335 = m.ExcPending
	if v335 != 0 {
		goto L1
	} else {
		goto L140
	}
L116:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4)))
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 4)))
	v290 = m.T0[v289].(func(*base.Module, int32) int32)(m, v283)
	mBase = m.M
	v291 = m.ExcPending
	if v291 != 0 {
		goto L1
	} else {
		goto L123
	}
L117:
	;
	F__ZN18Explain_basic_join26print_explain_json_internsEP13Explain_queryP11Json_writerb(m, l0, l1, l2, l3)
	mBase = m.M
	v320 = m.ExcPending
	if v320 != 0 {
		goto L1
	} else {
		goto L135
	}
L118:
	;
	v317 = v285 - int32(1)
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 4, 4)))
	if v318 != 0 {
		v283 = v318
		v285 = v317
		goto L116
	} else {
		goto L134
	}
L119:
	;
	v310 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8554599))
	mBase = m.M
	v311 = m.ExcPending
	if v311 != 0 {
		goto L1
	} else {
		goto L131
	}
L120:
	;
	v305 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8577864))
	mBase = m.M
	v306 = m.ExcPending
	if v306 != 0 {
		goto L1
	} else {
		goto L129
	}
L121:
	;
	v298 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8441106))
	mBase = m.M
	v299 = m.ExcPending
	if v299 != 0 {
		goto L1
	} else {
		goto L126
	}
L122:
	;
	v293 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8642796))
	mBase = m.M
	v294 = m.ExcPending
	if v294 != 0 {
		goto L1
	} else {
		goto L124
	}
L123:
	;
	switch v290 {
	case 0:
		goto L122
	case 1:
		goto L121
	case 2:
		goto L120
	case 3:
		goto L119
	default:
		goto L118
	}
L124:
	;
	F__ZN11Json_writer12start_objectEv(m, v293)
	mBase = m.M
	v296 = m.ExcPending
	if v296 != 0 {
		goto L1
	} else {
		goto L125
	}
L125:
	;
	goto L118
L126:
	;
	F__ZN11Json_writer12start_objectEv(m, v298)
	mBase = m.M
	v301 = m.ExcPending
	if v301 != 0 {
		goto L1
	} else {
		goto L127
	}
L127:
	;
	F__ZN21Explain_aggr_filesort18print_json_membersEP11Json_writerb(m, v283, l2, l3)
	mBase = m.M
	v303 = m.ExcPending
	if v303 != 0 {
		goto L1
	} else {
		goto L128
	}
L128:
	;
	goto L118
L129:
	;
	F__ZN11Json_writer12start_objectEv(m, v305)
	mBase = m.M
	v308 = m.ExcPending
	if v308 != 0 {
		goto L1
	} else {
		goto L130
	}
L130:
	;
	goto L118
L131:
	;
	F__ZN11Json_writer12start_objectEv(m, v310)
	mBase = m.M
	v313 = m.ExcPending
	if v313 != 0 {
		goto L1
	} else {
		goto L132
	}
L132:
	;
	F__ZN25Explain_aggr_window_funcs18print_json_membersEP11Json_writerb(m, v283, l2, l3)
	mBase = m.M
	v315 = m.ExcPending
	if v315 != 0 {
		goto L1
	} else {
		goto L133
	}
L133:
	;
	goto L118
L134:
	;
	goto L117
L135:
	;
	v327 = v317
	goto L136
L136:
	;
	F__ZN11Json_writer10end_objectEv(m, l2)
	mBase = m.M
	v331 = m.ExcPending
	if v331 != 0 {
		goto L1
	} else {
		goto L138
	}
L137:
	;
	goto L46
L138:
	;
	v333 = v327 + int32(1)
	if v333 != 0 {
		v327 = v333
		goto L136
	} else {
		goto L139
	}
L139:
	;
	goto L137
L140:
	;
	goto L46
L141:
	;
	if v12 != 0 {
		goto L142
	} else {
		goto L143
	}
L142:
	;
	F__ZN11Json_writer10end_objectEv(m, l2)
	mBase = m.M
	v348 = m.ExcPending
	if v348 != 0 {
		goto L1
	} else {
		goto L145
	}
L143:
	;
	goto L144
L144:
	;
	if v10 != 0 {
		goto L146
	} else {
		goto L147
	}
L145:
	;
	goto L144
L146:
	;
	F__ZN11Json_writer10end_objectEv(m, l2)
	mBase = m.M
	v350 = m.ExcPending
	if v350 != 0 {
		goto L1
	} else {
		goto L149
	}
L147:
	;
	goto L148
L148:
	;
	return
L149:
	;
	goto L148
}
