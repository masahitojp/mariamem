package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN8MDL_lock13remove_ticketEP7LF_PINSMS_NS_11Ticket_listEP10MDL_ticket(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	v9 = l0 + int32(396)
	v11 = F___pthread_mutex_lock(m, v9)
	mBase = m.M
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 4)))
	if v12 != 0 {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 4))) = v13 + int32(1)
		for {
			v21 = F_pthread_cond_wait(m, l0+int32(420), v9)
			mBase = m.M
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 4)))
			if v22 != 0 {
				continue
			} else {
				break
			}
			break
		}
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 4))) = v23 - int32(1)
	} else {
	}
	v29 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 1))) = uint8(v29)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = v32
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4))) = v31
	v35 = l0 + l2
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	v39 = v35 + v36<<(uint(int32(2))%32)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4)))
	v42 = v40 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4))) = v42
	if v42 == int32(0) {
		v46 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 2))))
		v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
		v50 = v46 & base.I32_rotl(int32(-2), v48)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 2))) = uint16(v50)
	} else {
	}
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 484, 4)))
	if v52 != l0+int32(484) {
		F__ZN8MDL_lock18reschedule_waitersEv(m, l0)
		mBase = m.M
		v91 = m.ExcPending
		if v91 != 0 {
			return
		} else {
			v92 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 628, 2))))
			v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
			if int32(base.Ui32(v92)>>(uint(v93)%32))&int32(1) != 0 {
			} else {
				v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 4)))
				if v97 == int32(0) {
				} else {
					v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749044, 0, 4)))
					if v101 == int32(0) {
					} else {
						v104 = int32(0)
						v109 = v104
						v110 = v104
						for {
							v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 4)))
							v114 = v113 + v109
							v115 = F___pthread_mutex_lock(m, v114)
							mBase = m.M
							v117 = v114 + int32(36)
							v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
							v119 = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4))) = v118 - v119
							v122 = F___pthread_mutex_unlock(m, v114)
							mBase = m.M
							v126 = v110 + v119
							v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749044, 0, 4)))
							if base.Ui32(v126) < base.Ui32(v128) {
								v109 = v109 - int32(-64)
								v110 = v126
								continue
							} else {
								break
							}
							break
						}
					}
				}
			}
			v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 1))))
			if v138 != 0 {
				v139 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 1))) = uint8(v139)
				v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 4)))
				if v141 != 0 {
					v153 = F_pthread_cond_signal(m, l0+int32(420))
					mBase = m.M
				} else {
				}
			} else {
				v142 = F___pthread_mutex_lock(m, v9)
				mBase = m.M
				v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 4)))
				v145 = v143 - int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 4))) = v145
				if v145 != 0 {
				} else {
					v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 4)))
					if v147 == int32(0) {
					} else {
						v153 = F_pthread_cond_signal(m, l0+int32(420))
						mBase = m.M
					}
				}
			}
			v155 = F___pthread_mutex_unlock(m, v9)
			mBase = m.M
			return
		}
	} else {
		v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
		if v56 != l0+int32(552) {
			F__ZN8MDL_lock18reschedule_waitersEv(m, l0)
			mBase = m.M
			v91 = m.ExcPending
			if v91 != 0 {
				return
			} else {
				v92 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 628, 2))))
				v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
				if int32(base.Ui32(v92)>>(uint(v93)%32))&int32(1) != 0 {
				} else {
					v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 4)))
					if v97 == int32(0) {
					} else {
						v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749044, 0, 4)))
						if v101 == int32(0) {
						} else {
							v104 = int32(0)
							v109 = v104
							v110 = v104
							for {
								v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 4)))
								v114 = v113 + v109
								v115 = F___pthread_mutex_lock(m, v114)
								mBase = m.M
								v117 = v114 + int32(36)
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
								v119 = int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4))) = v118 - v119
								v122 = F___pthread_mutex_unlock(m, v114)
								mBase = m.M
								v126 = v110 + v119
								v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749044, 0, 4)))
								if base.Ui32(v126) < base.Ui32(v128) {
									v109 = v109 - int32(-64)
									v110 = v126
									continue
								} else {
									break
								}
								break
							}
						}
					}
				}
				v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 1))))
				if v138 != 0 {
					v139 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 1))) = uint8(v139)
					v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 4)))
					if v141 != 0 {
						v153 = F_pthread_cond_signal(m, l0+int32(420))
						mBase = m.M
					} else {
					}
				} else {
					v142 = F___pthread_mutex_lock(m, v9)
					mBase = m.M
					v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 4)))
					v145 = v143 - int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 4))) = v145
					if v145 != 0 {
					} else {
						v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 4)))
						if v147 == int32(0) {
						} else {
							v153 = F_pthread_cond_signal(m, l0+int32(420))
							mBase = m.M
						}
					}
				}
				v155 = F___pthread_mutex_unlock(m, v9)
				mBase = m.M
				return
			}
		} else {
			v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
			if v60 == int32(0) {
				v92 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 628, 2))))
				v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
				if int32(base.Ui32(v92)>>(uint(v93)%32))&int32(1) != 0 {
				} else {
					v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 4)))
					if v97 == int32(0) {
					} else {
						v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749044, 0, 4)))
						if v101 == int32(0) {
						} else {
							v104 = int32(0)
							v109 = v104
							v110 = v104
							for {
								v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 4)))
								v114 = v113 + v109
								v115 = F___pthread_mutex_lock(m, v114)
								mBase = m.M
								v117 = v114 + int32(36)
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
								v119 = int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4))) = v118 - v119
								v122 = F___pthread_mutex_unlock(m, v114)
								mBase = m.M
								v126 = v110 + v119
								v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749044, 0, 4)))
								if base.Ui32(v126) < base.Ui32(v128) {
									v109 = v109 - int32(-64)
									v110 = v126
									continue
								} else {
									break
								}
								break
							}
						}
					}
				}
				v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 1))))
				if v138 != 0 {
					v139 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 1))) = uint8(v139)
					v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 4)))
					if v141 != 0 {
						v153 = F_pthread_cond_signal(m, l0+int32(420))
						mBase = m.M
					} else {
					}
				} else {
					v142 = F___pthread_mutex_lock(m, v9)
					mBase = m.M
					v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 4)))
					v145 = v143 - int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 4))) = v145
					if v145 != 0 {
					} else {
						v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 4)))
						if v147 == int32(0) {
						} else {
							v153 = F_pthread_cond_signal(m, l0+int32(420))
							mBase = m.M
						}
					}
				}
				v155 = F___pthread_mutex_unlock(m, v9)
				mBase = m.M
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 4))) = int32(0)
				v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 1))))
				if v66 != 0 {
					v67 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 1))) = uint8(v67)
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 4)))
					if v69 != 0 {
						v81 = F_pthread_cond_signal(m, l0+int32(420))
						mBase = m.M
					} else {
					}
				} else {
					v70 = F___pthread_mutex_lock(m, v9)
					mBase = m.M
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 4)))
					v73 = v71 - int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 4))) = v73
					if v73 != 0 {
					} else {
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 4)))
						if v75 == int32(0) {
						} else {
							v81 = F_pthread_cond_signal(m, l0+int32(420))
							mBase = m.M
						}
					}
				}
				v83 = F___pthread_mutex_unlock(m, v9)
				mBase = m.M
				v87 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
				v88 = F_lf_hash_delete(m, int32(27749052), l1, l0+int32(8), v87)
				mBase = m.M
				v89 = m.ExcPending
				if v89 != 0 {
					return
				} else {
					return
				}
			}
		}
	}
}
func F__ZN8MDL_lock16try_acquire_lockEP10MDL_ticketb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int64
	_ = v34
	var v36 int64
	_ = v36
	var v37 int64
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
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
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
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
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v234 int32
	_ = v234
	var v242 int32
	_ = v242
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
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v260 int32
	_ = v260
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v362 int32
	_ = v362
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v402 int32
	_ = v402
	var v406 int32
	_ = v406
	var v409 int32
	_ = v409
	var v411 int32
	_ = v411
	var v414 int32
	_ = v414
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v431 int32
	_ = v431
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v446 int32
	_ = v446
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v460 int32
	_ = v460
	var v466 int32
	_ = v466
	var v468 int32
	_ = v468
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4))) = l0
	v14 = l0 + int32(624)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 4)))
	if v16 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v63 = l0 + int32(396)
	v65 = F___pthread_mutex_lock(m, v63)
	mBase = m.M
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 72, 4)))
	if v66 != 0 {
		goto L10
	} else {
		goto L11
	}
L2:
	;
	v19 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 628, 2))))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if int32(base.Ui32(v19)>>(uint(v20)%32))&int32(1) == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 96, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 4)))
	v29 = m.T0[v28].(func(*base.Module, int32) int32)(m, v26)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 10312, 8)))
	v36 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27749044, 0, 4))))
	v37 = base.I64_rem_u_s(v34, v36)
	v41 = v33 + base.I32_wrap_i64(v37)<<(uint(int32(6))%32)
	v42 = F___pthread_mutex_lock(m, v41)
	mBase = m.M
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 36, 4)))
	if v43 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 32, 4)))
	v48 = l1 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = v48
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 32, 4))) = v48
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v41 + int32(28)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v46
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(32), 4))), uint32(v41))
	v57 = F___pthread_mutex_unlock(m, v41)
	mBase = m.M
	return int32(1)
L7:
	;
	goto L8
L8:
	;
	v60 = F___pthread_mutex_unlock(m, v41)
	mBase = m.M
	goto L1
L9:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 4)))
	if v85 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L10:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 76, 4))) = v67 + int32(1)
	goto L13
L11:
	;
	goto L12
L12:
	;
	v83 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 80, 1))) = uint8(v83)
	goto L9
L13:
	;
	v75 = F_pthread_cond_wait(m, l0+int32(420), v63)
	mBase = m.M
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 72, 4)))
	if v76 != 0 {
		goto L13
	} else {
		goto L15
	}
L14:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 76, 4))) = v77 - int32(1)
	goto L12
L15:
	;
	goto L14
L16:
	;
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 80, 1))))
	if v89 != 0 {
		goto L22
	} else {
		goto L23
	}
L17:
	;
	goto L18
L18:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v115 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 2))))
	if int32(base.Ui32(v115)>>(uint(v109)%32))&int32(1) != 0 {
		goto L29
	} else {
		goto L30
	}
L19:
	;
	return int32(0)
L20:
	;
	v106 = F___pthread_mutex_unlock(m, v63)
	mBase = m.M
	goto L19
L21:
	;
	v104 = F_pthread_cond_signal(m, l0+int32(420))
	mBase = m.M
	goto L20
L22:
	;
	v90 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 80, 1))) = uint8(v90)
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 76, 4)))
	if v92 != 0 {
		goto L21
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v93 = F___pthread_mutex_lock(m, v63)
	mBase = m.M
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 72, 4)))
	v96 = v94 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 72, 4))) = v96
	if v96 != 0 {
		goto L20
	} else {
		goto L26
	}
L25:
	;
	goto L20
L26:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 76, 4)))
	if v98 == int32(0) {
		goto L20
	} else {
		goto L27
	}
L27:
	;
	goto L21
L28:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 4)))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4)))
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 4, 4)))
	v208 = m.T0[v207].(func(*base.Module, int32) int32)(m, v205)
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L4
	} else {
		goto L42
	}
L29:
	;
	goto L28
L30:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	if v119 == int32(0) {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749044, 0, 4)))
	if v123 == int32(0) {
		goto L29
	} else {
		goto L32
	}
L32:
	;
	v130 = int32(0)
	goto L33
L33:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v136 = v133 + v130<<(uint(int32(6))%32)
	v137 = F___pthread_mutex_lock(m, v136)
	mBase = m.M
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 36, 4))) = v138 + int32(1)
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 28, 4)))
	v144 = v136 + int32(28)
	if v142 != v144 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	goto L29
L35:
	;
	v147 = v142
	goto L38
L36:
	;
	goto L37
L37:
	;
	v191 = F___pthread_mutex_unlock(m, v136)
	mBase = m.M
	v193 = v130 + int32(1)
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749044, 0, 4)))
	if base.Ui32(v193) < base.Ui32(v195) {
		v130 = v193
		goto L33
	} else {
		goto L41
	}
L38:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 4, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 4))) = v154
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 4, 4))) = v153
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 40, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 488, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 4))) = v147
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 488, 4))) = v147
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4))) = v157 + int32(484)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 4, 4))) = v158
	v165 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 492, 2))))
	v166 = int32(1)
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 32, 4)))
	v169 = v165 | v166<<(uint(v167)%32)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 492, 2))) = uint16(v169)
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 32, 4)))
	v174 = v157 + v171<<(uint(int32(2))%32)
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 496, 4))) = v175 + v166
	v179 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v147, int32(28), 4))), uint32(v179))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4)))
	if v182 != v144 {
		v147 = v182
		goto L38
	} else {
		goto L40
	}
L39:
	;
	goto L37
L40:
	;
	goto L39
L41:
	;
	goto L34
L42:
	;
	v211 = v204 << (uint(int32(1)) % 32)
	v213 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208+v211)), 0, 2))))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 4)))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4)))
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 4)))
	v217 = m.T0[v216].(func(*base.Module, int32) int32)(m, v214)
	mBase = m.M
	v218 = m.ExcPending
	if v218 != 0 {
		goto L4
	} else {
		goto L43
	}
L43:
	;
	v219 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 2))))
	if v213&v219 != 0 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	if l2 != 0 {
		goto L67
	} else {
		goto L68
	}
L45:
	;
	v222 = l0 + int32(484)
	v223 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 492, 2))))
	v225 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211+v217)), 0, 2))))
	if v223&v225 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
	v275 = l1 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 4))) = v275
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4))) = v275
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v222
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v273
	v280 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 492, 2))))
	v281 = int32(1)
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v284 = v280 | v281<<(uint(v282)%32)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 492, 2))) = uint16(v284)
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v289 = l0 + v286<<(uint(int32(2))%32)
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 496, 4))) = v290 + v281
	v295 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 80, 1))))
	if v295 != 0 {
		goto L60
	} else {
		goto L61
	}
L47:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4)))
	if v229 == v222 {
		goto L46
	} else {
		goto L48
	}
L48:
	;
	v234 = v229
	goto L49
L49:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 36, 4)))
	if v15 != v242 {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	goto L46
L51:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 32, 4)))
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 40, 4)))
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 632, 4)))
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 4)))
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 4)))
	v249 = m.T0[v248].(func(*base.Module, int32) int32)(m, v246)
	mBase = m.M
	v250 = m.ExcPending
	if v250 != 0 {
		goto L4
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4)))
	if v260 != v222 {
		v234 = v260
		goto L49
	} else {
		goto L56
	}
L54:
	;
	v251 = int32(1)
	v254 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249+v204<<(uint(v251)%32))), 0, 2))))
	if int32(base.Ui32(v254)>>(uint(v244)%32))&v251 != 0 {
		goto L44
	} else {
		goto L55
	}
L55:
	;
	goto L53
L56:
	;
	goto L50
L57:
	;
	return int32(1)
L58:
	;
	v312 = F___pthread_mutex_unlock(m, v63)
	mBase = m.M
	goto L57
L59:
	;
	v310 = F_pthread_cond_signal(m, l0+int32(420))
	mBase = m.M
	goto L58
L60:
	;
	v296 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 80, 1))) = uint8(v296)
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 76, 4)))
	if v298 != 0 {
		goto L59
	} else {
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	v299 = F___pthread_mutex_lock(m, v63)
	mBase = m.M
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 72, 4)))
	v302 = v300 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 72, 4))) = v302
	if v302 != 0 {
		goto L58
	} else {
		goto L64
	}
L63:
	;
	goto L58
L64:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 76, 4)))
	if v304 == int32(0) {
		goto L58
	} else {
		goto L65
	}
L65:
	;
	goto L59
L66:
	;
	v451 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 80, 1))))
	if v451 != 0 {
		goto L90
	} else {
		goto L91
	}
L67:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4)))
	v328 = l1 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 4))) = v328
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4))) = v328
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = l0 + int32(552)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v326
	v335 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 2))))
	v336 = int32(1)
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v339 = v335 | v336<<(uint(v337)%32)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 2))) = uint16(v339)
	v341 = int32(2)
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v345 = l0 + v342<<(uint(v341)%32)
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 564, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 564, 4))) = v346 + v336
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 4)))
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 0, 4)))
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 8, 4)))
	v353 = m.T0[v352].(func(*base.Module, int32, int32) int32)(m, v350, l1)
	mBase = m.M
	v354 = m.ExcPending
	if v354 != 0 {
		goto L4
	} else {
		goto L70
	}
L68:
	;
	goto L69
L69:
	;
	v396 = int32(3)
	v397 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 628, 2))))
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if int32(base.Ui32(v397)>>(uint(v398)%32))&int32(1) != 0 {
		v446 = v396
		goto L66
	} else {
		goto L81
	}
L70:
	;
	if v353 == int32(0) {
		v446 = v341
		goto L66
	} else {
		goto L71
	}
L71:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 484, 4)))
	v359 = l0 + int32(484)
	if v357 == v359 {
		v446 = v341
		goto L66
	} else {
		goto L72
	}
L72:
	;
	v362 = v357
	goto L73
L73:
	;
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 36, 4)))
	if v372 == v15 {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	v446 = v341
	goto L66
L75:
	;
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 4)))
	if v394 != v359 {
		v362 = v394
		goto L73
	} else {
		goto L80
	}
L76:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 4)))
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 0, 4)))
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 12, 4)))
	v379 = m.T0[v378].(func(*base.Module, int32, int32) int32)(m, v374, v362-int32(4))
	mBase = m.M
	v380 = m.ExcPending
	if v380 != 0 {
		goto L4
	} else {
		goto L77
	}
L77:
	;
	if v379 == int32(0) {
		goto L75
	} else {
		goto L78
	}
L78:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 96, 4)))
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 36, 4)))
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 96, 4)))
	v386 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 100, 1))))
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 0, 4)))
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 24, 4)))
	v390 = m.T0[v389].(func(*base.Module, int32, int32, int32, int32) int32)(m, v383, v385, v386, int32(0))
	mBase = m.M
	v391 = m.ExcPending
	if v391 != 0 {
		goto L4
	} else {
		goto L79
	}
L79:
	;
	goto L75
L80:
	;
	goto L74
L81:
	;
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	if v402 == int32(0) {
		v446 = v396
		goto L66
	} else {
		goto L82
	}
L82:
	;
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749044, 0, 4)))
	if v406 == int32(0) {
		v446 = v396
		goto L66
	} else {
		goto L83
	}
L83:
	;
	v409 = int32(0)
	v411 = v409
	v414 = v409
	goto L84
L84:
	;
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v423 = v422 + v411
	v424 = F___pthread_mutex_lock(m, v423)
	mBase = m.M
	v426 = v423 + int32(36)
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 0, 4)))
	v428 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 0, 4))) = v427 - v428
	v431 = F___pthread_mutex_unlock(m, v423)
	mBase = m.M
	v435 = v414 + v428
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749044, 0, 4)))
	if base.Ui32(v435) < base.Ui32(v437) {
		v411 = v411 - int32(-64)
		v414 = v435
		goto L84
	} else {
		goto L86
	}
L85:
	;
	v446 = v396
	goto L66
L86:
	;
	goto L85
L87:
	;
	return v446
L88:
	;
	v468 = F___pthread_mutex_unlock(m, v63)
	mBase = m.M
	goto L87
L89:
	;
	v466 = F_pthread_cond_signal(m, l0+int32(420))
	mBase = m.M
	goto L88
L90:
	;
	v452 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 80, 1))) = uint8(v452)
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 76, 4)))
	if v454 != 0 {
		goto L89
	} else {
		goto L93
	}
L91:
	;
	goto L92
L92:
	;
	v455 = F___pthread_mutex_lock(m, v63)
	mBase = m.M
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 72, 4)))
	v458 = v456 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 72, 4))) = v458
	if v458 != 0 {
		goto L88
	} else {
		goto L94
	}
L93:
	;
	goto L88
L94:
	;
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 76, 4)))
	if v460 == int32(0) {
		goto L88
	} else {
		goto L95
	}
L95:
	;
	goto L89
}
func F__ZN8MDL_lock18reschedule_waitersEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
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
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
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
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v114 int32
	_ = v114
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v212 int32
	_ = v212
	var v223 int32
	_ = v223
	var v238 int32
	_ = v238
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
	v17 = m.T0[v16].(func(*base.Module, int32) int32)(m, v14)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 620, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18542276, 0, 4)))
	if base.Ui32(v21) <= base.Ui32(v19) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 2))))
	v29 = base.B2i32(v23&(v17^int32(-1)) != int32(0))
	goto L5
L4:
	;
	v29 = int32(0)
	goto L5
L5:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
	v32 = l0 + int32(552)
	if v30 != v32 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v39 = l0 + int32(484)
	v42 = v30
	goto L9
L7:
	;
	goto L8
L8:
	;
	v238 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 2))))
	if v238&(v17^int32(-1)) == int32(0) {
		goto L50
	} else {
		goto L51
	}
L9:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 32, 4)))
	if int32(base.Ui32(v17)>>(uint(v53)%32))&int32(1)&v29 != 0 {
		v212 = v42
		goto L11
	} else {
		goto L12
	}
L10:
	;
	goto L8
L11:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 4)))
	if v223 != v32 {
		v42 = v223
		goto L9
	} else {
		goto L49
	}
L12:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 36, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
	v62 = m.T0[v61].(func(*base.Module, int32) int32)(m, v59)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L1
	} else {
		goto L13
	}
L13:
	;
	v65 = v53 << (uint(int32(1)) % 32)
	v67 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62+v65)), 0, 2))))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	v71 = m.T0[v70].(func(*base.Module, int32) int32)(m, v68)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L1
	} else {
		goto L14
	}
L14:
	;
	v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v65)), 0, 2))))
	if v29 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v77 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 2))))
	if v67&v77 != 0 {
		v212 = v42
		goto L11
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v79 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 492, 2))))
	if v74&v79 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	goto L17
L19:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 36, 4)))
	v130 = F___pthread_mutex_lock(m, v129)
	mBase = m.M
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 80, 4)))
	if v131 != 0 {
		goto L30
	} else {
		goto L31
	}
L20:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	if v83 == v39 {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v86 = v83
	goto L22
L22:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 36, 4)))
	if v58 != v98 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	goto L19
L24:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 32, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 40, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 632, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
	v105 = m.T0[v104].(func(*base.Module, int32) int32)(m, v102)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L1
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	if v114 != v39 {
		v86 = v114
		goto L22
	} else {
		goto L29
	}
L27:
	;
	v108 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v65)), 0, 2))))
	if int32(base.Ui32(v108)>>(uint(v100)%32))&int32(1) != 0 {
		v212 = v42
		goto L11
	} else {
		goto L28
	}
L28:
	;
	goto L26
L29:
	;
	goto L23
L30:
	;
	v132 = F___pthread_mutex_unlock(m, v129)
	mBase = m.M
	v212 = v42
	goto L11
L31:
	;
	goto L32
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 80, 4))) = int32(1)
	v136 = v129 + int32(28)
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
	if v138 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v162 = F___pthread_mutex_unlock(m, v129)
	mBase = m.M
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4))) = v164
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 4, 4))) = v163
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 32, 4)))
	v170 = l0 + int32(564) + v167<<(uint(int32(2))%32)
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 4)))
	v173 = v171 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 4))) = v173
	if v173 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L34:
	;
	v142 = F___private_cond_signal(m, v136, int32(1))
	mBase = m.M
	goto L33
L35:
	;
	goto L36
L36:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 12, 4)))
	if v143 != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v145 = v129 + int32(36)
	goto L40
L38:
	;
	goto L39
L39:
	;
	goto L33
L40:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4)))
	v152 = base.AtomicRmwCmpxchg32(m, v145, int32(0), v148, v148+int32(1))
	if v148 != v152 {
		goto L40
	} else {
		goto L42
	}
L41:
	;
	F___wasilibc_futex_wake_wasix(m, v145, int32(1))
	mBase = m.M
	goto L39
L42:
	;
	goto L41
L43:
	;
	v177 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 2))))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 32, 4)))
	v181 = v177 & base.I32_rotl(int32(-2), v179)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 2))) = uint16(v181)
	goto L45
L44:
	;
	goto L45
L45:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 4))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4))) = v183
	v188 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 492, 2))))
	v189 = int32(1)
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 32, 4)))
	v192 = v188 | v189<<(uint(v190)%32)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 492, 2))) = uint16(v192)
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 32, 4)))
	v197 = l0 + int32(496) + v194<<(uint(int32(2))%32)
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4))) = v198 + v189
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 32, 4)))
	if int32(base.Ui32(v17)>>(uint(v202)%32))&v189 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 620, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 620, 4))) = v206 + int32(1)
	goto L48
L47:
	;
	goto L48
L48:
	;
	v212 = v163
	goto L11
L49:
	;
	goto L10
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 620, 4))) = int32(0)
	goto L52
L51:
	;
	goto L52
L52:
	;
	return
}
