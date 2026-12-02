package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wc_ecc_cmp_point(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v73 int32
	_ = v73
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v108 int32
	_ = v108
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v165 int32
	_ = v165
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v200 int32
	_ = v200
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v243 int32
	_ = v243
	var v257 int32
	_ = v257
	var v265 int32
	_ = v265
	var v269 int32
	_ = v269
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	v4 = int32(-173)
	if l0 == int32(0) {
		v281 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v281
L2:
	;
	if l1 == int32(0) {
		v281 = v4
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l0 == l1 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	if v96 != 0 {
		v281 = v96
		goto L1
	} else {
		goto L30
	}
L5:
	;
	v96 = int32(0)
	goto L4
L6:
	;
	goto L7
L7:
	;
	v16 = int32(-1)
	if l0 == int32(0) {
		v85 = v16
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v96 = v85
	goto L4
L9:
	;
	if l1 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v96 = int32(1)
	goto L4
L11:
	;
	goto L12
L12:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
	if base.Ui32(v23) < base.Ui32(v22) {
		v85 = v16
		goto L8
	} else {
		goto L13
	}
L13:
	;
	v25 = int32(1)
	if base.Ui32(v22) < base.Ui32(v23) {
		v85 = v25
		goto L8
	} else {
		goto L14
	}
L14:
	;
	v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	if base.Ui32(v28) < base.Ui32(v27) {
		v73 = v25
		goto L15
	} else {
		goto L16
	}
L15:
	;
	if v22 == int32(1) {
		goto L27
	} else {
		goto L28
	}
L16:
	;
	if base.Ui32(v27) < base.Ui32(v28) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v73 = int32(-1)
	goto L15
L18:
	;
	v31 = int32(0)
	if v27 == v31 {
		v73 = v31
		goto L15
	} else {
		goto L19
	}
L19:
	;
	v39 = v27<<(uint(int32(2))%32) + int32(4)
	v42 = l0 + v39
	v43 = l1 + v39
	v48 = v27 + int32(1)
	goto L20
L20:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	if base.Ui32(v50) < base.Ui32(v49) {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v73 = v31
	goto L15
L22:
	;
	v73 = int32(1)
	goto L15
L23:
	;
	goto L24
L24:
	;
	if base.Ui32(v49) < base.Ui32(v50) {
		goto L17
	} else {
		goto L25
	}
L25:
	;
	v54 = int32(4)
	v59 = v48 - int32(1)
	if int32(2) <= v59 {
		v42 = v42 - v54
		v43 = v43 - v54
		v48 = v59
		goto L20
	} else {
		goto L26
	}
L26:
	;
	goto L21
L27:
	;
	v81 = int32(0) - v73
	goto L29
L28:
	;
	v81 = v73
	goto L29
L29:
	;
	v85 = v81
	goto L8
L30:
	;
	v97 = int32(2060)
	v98 = l0 + v97
	v100 = l1 + v97
	if v98 == v100 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	if v188 != 0 {
		v281 = v188
		goto L1
	} else {
		goto L57
	}
L32:
	;
	v188 = int32(0)
	goto L31
L33:
	;
	goto L34
L34:
	;
	v108 = int32(-1)
	if v98 == int32(0) {
		v177 = v108
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v188 = v177
	goto L31
L36:
	;
	if v100 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v188 = int32(1)
	goto L31
L38:
	;
	goto L39
L39:
	;
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 1))))
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 1))))
	if base.Ui32(v115) < base.Ui32(v114) {
		v177 = v108
		goto L35
	} else {
		goto L40
	}
L40:
	;
	v117 = int32(1)
	if base.Ui32(v114) < base.Ui32(v115) {
		v177 = v117
		goto L35
	} else {
		goto L41
	}
L41:
	;
	v119 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 2))))
	v120 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 2))))
	if base.Ui32(v120) < base.Ui32(v119) {
		v165 = v117
		goto L42
	} else {
		goto L43
	}
L42:
	;
	if v114 == int32(1) {
		goto L54
	} else {
		goto L55
	}
L43:
	;
	if base.Ui32(v119) < base.Ui32(v120) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v165 = int32(-1)
	goto L42
L45:
	;
	v123 = int32(0)
	if v119 == v123 {
		v165 = v123
		goto L42
	} else {
		goto L46
	}
L46:
	;
	v131 = v119<<(uint(int32(2))%32) + int32(4)
	v134 = v98 + v131
	v135 = v100 + v131
	v140 = v119 + int32(1)
	goto L47
L47:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
	if base.Ui32(v142) < base.Ui32(v141) {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	v165 = v123
	goto L42
L49:
	;
	v165 = int32(1)
	goto L42
L50:
	;
	goto L51
L51:
	;
	if base.Ui32(v141) < base.Ui32(v142) {
		goto L44
	} else {
		goto L52
	}
L52:
	;
	v146 = int32(4)
	v151 = v140 - int32(1)
	if int32(2) <= v151 {
		v134 = v134 - v146
		v135 = v135 - v146
		v140 = v151
		goto L47
	} else {
		goto L53
	}
L53:
	;
	goto L48
L54:
	;
	v173 = int32(0) - v165
	goto L56
L55:
	;
	v173 = v165
	goto L56
L56:
	;
	v177 = v173
	goto L35
L57:
	;
	v189 = int32(4120)
	v190 = l0 + v189
	v192 = l1 + v189
	if v190 == v192 {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	v281 = v280
	goto L1
L59:
	;
	v280 = int32(0)
	goto L58
L60:
	;
	goto L61
L61:
	;
	v200 = int32(-1)
	if v190 == int32(0) {
		v269 = v200
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v280 = v269
	goto L58
L63:
	;
	if v192 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v280 = int32(1)
	goto L58
L65:
	;
	goto L66
L66:
	;
	v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 4, 1))))
	v207 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 4, 1))))
	if base.Ui32(v207) < base.Ui32(v206) {
		v269 = v200
		goto L62
	} else {
		goto L67
	}
L67:
	;
	v209 = int32(1)
	if base.Ui32(v206) < base.Ui32(v207) {
		v269 = v209
		goto L62
	} else {
		goto L68
	}
L68:
	;
	v211 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 2))))
	v212 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 2))))
	if base.Ui32(v212) < base.Ui32(v211) {
		v257 = v209
		goto L69
	} else {
		goto L70
	}
L69:
	;
	if v206 == int32(1) {
		goto L81
	} else {
		goto L82
	}
L70:
	;
	if base.Ui32(v211) < base.Ui32(v212) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v257 = int32(-1)
	goto L69
L72:
	;
	v215 = int32(0)
	if v211 == v215 {
		v257 = v215
		goto L69
	} else {
		goto L73
	}
L73:
	;
	v223 = v211<<(uint(int32(2))%32) + int32(4)
	v226 = v190 + v223
	v227 = v192 + v223
	v232 = v211 + int32(1)
	goto L74
L74:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 4)))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4)))
	if base.Ui32(v234) < base.Ui32(v233) {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	v257 = v215
	goto L69
L76:
	;
	v257 = int32(1)
	goto L69
L77:
	;
	goto L78
L78:
	;
	if base.Ui32(v233) < base.Ui32(v234) {
		goto L71
	} else {
		goto L79
	}
L79:
	;
	v238 = int32(4)
	v243 = v232 - int32(1)
	if int32(2) <= v243 {
		v226 = v226 - v238
		v227 = v227 - v238
		v232 = v243
		goto L74
	} else {
		goto L80
	}
L80:
	;
	goto L75
L81:
	;
	v265 = int32(0) - v257
	goto L83
L82:
	;
	v265 = v257
	goto L83
L83:
	;
	v269 = v265
	goto L62
}
func F_wc_ecc_export_point_der_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	if l4 != 0 {
		v94 = int32(-174)
	} else {
		v12 = m.G0
		v14 = v12 - int32(272)
		m.G0 = v14
		v16 = int32(-170)
		if base.Ui32(int32(4)) < base.Ui32(l0) {
			v88 = v16
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0*int32(52)+int32(18535264))), 0, 4)))
			if l2 != 0 {
				if l2 == int32(0) {
					v88 = v16
				} else {
					if l1 == int32(0) {
						v88 = v16
					} else {
						if l3 == int32(0) {
							v88 = v16
						} else {
							v39 = v23 << (uint(int32(1)) % 32)
							v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
							if base.Ui32(v40) <= base.Ui32(v39) {
								v79 = v39
								v81 = int32(-132)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v79 | int32(1)
								v88 = v81
							} else {
								v42 = F_sp_unsigned_bin_size(m, l1)
								mBase = m.M
								if base.Ui32(v23) < base.Ui32(v42) {
									v88 = v16
								} else {
									v45 = l1 + int32(2060)
									v46 = F_sp_unsigned_bin_size(m, v45)
									mBase = m.M
									if base.Ui32(v23) < base.Ui32(v46) {
										v88 = v16
									} else {
										v48 = int32(4)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v48)
										base.MemoryFill(m, v14, int32(0), int32(257))
										v53 = F_sp_unsigned_bin_size(m, l1)
										mBase = m.M
										v56 = F_sp_to_unsigned_bin(m, l1, v14+(v23-v53))
										mBase = m.M
										if v56 != 0 {
											v88 = v56
										} else {
											v58 = l2 + int32(1)
											v59 = int32(0)
											v60 = base.B2i32(v23 == v59)
											if v60 == v59 {
												base.MemoryCopy(m, v58, v14, v23)
											} else {
											}
											base.MemoryFill(m, v14, int32(0), int32(257))
											v67 = F_sp_unsigned_bin_size(m, v45)
											mBase = m.M
											v70 = F_sp_to_unsigned_bin(m, v45, v14+(v23-v67))
											mBase = m.M
											if v70 != 0 {
												v88 = v70
											} else {
												if v60 == int32(0) {
													base.MemoryCopy(m, v23+v58, v14, v23)
												} else {
												}
												v79 = v39
												v81 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v79 | int32(1)
												v88 = v81
											}
										}
									}
								}
							}
						}
					}
				}
			} else {
				if l1 == int32(0) {
					if l2 == int32(0) {
						v88 = v16
					} else {
						if l1 == int32(0) {
							v88 = v16
						} else {
							if l3 == int32(0) {
								v88 = v16
							} else {
								v39 = v23 << (uint(int32(1)) % 32)
								v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
								if base.Ui32(v40) <= base.Ui32(v39) {
									v79 = v39
									v81 = int32(-132)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v79 | int32(1)
									v88 = v81
								} else {
									v42 = F_sp_unsigned_bin_size(m, l1)
									mBase = m.M
									if base.Ui32(v23) < base.Ui32(v42) {
										v88 = v16
									} else {
										v45 = l1 + int32(2060)
										v46 = F_sp_unsigned_bin_size(m, v45)
										mBase = m.M
										if base.Ui32(v23) < base.Ui32(v46) {
											v88 = v16
										} else {
											v48 = int32(4)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v48)
											base.MemoryFill(m, v14, int32(0), int32(257))
											v53 = F_sp_unsigned_bin_size(m, l1)
											mBase = m.M
											v56 = F_sp_to_unsigned_bin(m, l1, v14+(v23-v53))
											mBase = m.M
											if v56 != 0 {
												v88 = v56
											} else {
												v58 = l2 + int32(1)
												v59 = int32(0)
												v60 = base.B2i32(v23 == v59)
												if v60 == v59 {
													base.MemoryCopy(m, v58, v14, v23)
												} else {
												}
												base.MemoryFill(m, v14, int32(0), int32(257))
												v67 = F_sp_unsigned_bin_size(m, v45)
												mBase = m.M
												v70 = F_sp_to_unsigned_bin(m, v45, v14+(v23-v67))
												mBase = m.M
												if v70 != 0 {
													v88 = v70
												} else {
													if v60 == int32(0) {
														base.MemoryCopy(m, v23+v58, v14, v23)
													} else {
													}
													v79 = v39
													v81 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v79 | int32(1)
													v88 = v81
												}
											}
										}
									}
								}
							}
						}
					}
				} else {
					if l3 == int32(0) {
						if l2 == int32(0) {
							v88 = v16
						} else {
							if l1 == int32(0) {
								v88 = v16
							} else {
								if l3 == int32(0) {
									v88 = v16
								} else {
									v39 = v23 << (uint(int32(1)) % 32)
									v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
									if base.Ui32(v40) <= base.Ui32(v39) {
										v79 = v39
										v81 = int32(-132)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v79 | int32(1)
										v88 = v81
									} else {
										v42 = F_sp_unsigned_bin_size(m, l1)
										mBase = m.M
										if base.Ui32(v23) < base.Ui32(v42) {
											v88 = v16
										} else {
											v45 = l1 + int32(2060)
											v46 = F_sp_unsigned_bin_size(m, v45)
											mBase = m.M
											if base.Ui32(v23) < base.Ui32(v46) {
												v88 = v16
											} else {
												v48 = int32(4)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v48)
												base.MemoryFill(m, v14, int32(0), int32(257))
												v53 = F_sp_unsigned_bin_size(m, l1)
												mBase = m.M
												v56 = F_sp_to_unsigned_bin(m, l1, v14+(v23-v53))
												mBase = m.M
												if v56 != 0 {
													v88 = v56
												} else {
													v58 = l2 + int32(1)
													v59 = int32(0)
													v60 = base.B2i32(v23 == v59)
													if v60 == v59 {
														base.MemoryCopy(m, v58, v14, v23)
													} else {
													}
													base.MemoryFill(m, v14, int32(0), int32(257))
													v67 = F_sp_unsigned_bin_size(m, v45)
													mBase = m.M
													v70 = F_sp_to_unsigned_bin(m, v45, v14+(v23-v67))
													mBase = m.M
													if v70 != 0 {
														v88 = v70
													} else {
														if v60 == int32(0) {
															base.MemoryCopy(m, v23+v58, v14, v23)
														} else {
														}
														v79 = v39
														v81 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v79 | int32(1)
														v88 = v81
													}
												}
											}
										}
									}
								}
							}
						}
					} else {
						v79 = v23 << (uint(int32(1)) % 32)
						v81 = int32(-202)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v79 | int32(1)
						v88 = v81
					}
				}
			}
		}
		m.G0 = v14 + int32(272)
		v94 = v88
	}
	return v94
}
func F_wc_ecc_gen_z(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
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
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v152 int32
	_ = v152
	var v161 int32
	_ = v161
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v219 int32
	_ = v219
	var v225 int32
	_ = v225
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	var v252 int32
	_ = v252
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v294 int64
	_ = v294
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v310 int32
	_ = v310
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v327 int64
	_ = v327
	var v328 int64
	_ = v328
	var v330 int64
	_ = v330
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 int64
	_ = v337
	var v343 int32
	_ = v343
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v361 int32
	_ = v361
	var v368 int32
	_ = v368
	var v381 int32
	_ = v381
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v396 int32
	_ = v396
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v419 int32
	_ = v419
	var v424 int32
	_ = v424
	var v438 int32
	_ = v438
	var v446 int32
	_ = v446
	var v450 int32
	_ = v450
	var v461 int32
	_ = v461
	var v466 int32
	_ = v466
	var v473 int32
	_ = v473
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v487 int32
	_ = v487
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v495 int32
	_ = v495
	var v497 int32
	_ = v497
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v509 int32
	_ = v509
	var v511 int32
	_ = v511
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v529 int32
	_ = v529
	var v533 int32
	_ = v533
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v546 int32
	_ = v546
	var v549 int32
	_ = v549
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v565 int32
	_ = v565
	var v568 int32
	_ = v568
	var v571 int32
	_ = v571
	var v574 int32
	_ = v574
	var v579 int32
	_ = v579
	var v582 int32
	_ = v582
	var v585 int32
	_ = v585
	var v588 int32
	_ = v588
	var v594 int32
	_ = v594
	var v598 int32
	_ = v598
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v610 int32
	_ = v610
	var v617 int32
	_ = v617
	var v620 int32
	_ = v620
	var v622 int32
	_ = v622
	var v625 int32
	_ = v625
	var v630 int32
	_ = v630
	var v633 int32
	_ = v633
	var v636 int32
	_ = v636
	var v639 int32
	_ = v639
	var v645 int32
	_ = v645
	var v650 int32
	_ = v650
	var v657 int32
	_ = v657
	var v658 int32
	_ = v658
	var v659 int32
	_ = v659
	var v663 int32
	_ = v663
	var v666 int32
	_ = v666
	var v673 int32
	_ = v673
	var v674 int32
	_ = v674
	var v678 int32
	_ = v678
	var v679 int32
	_ = v679
	var v682 int32
	_ = v682
	var v685 int32
	_ = v685
	var v688 int32
	_ = v688
	var v691 int32
	_ = v691
	var v696 int32
	_ = v696
	var v699 int32
	_ = v699
	var v702 int32
	_ = v702
	var v705 int32
	_ = v705
	var v711 int32
	_ = v711
	var v716 int32
	_ = v716
	var v723 int32
	_ = v723
	var v724 int32
	_ = v724
	var v725 int32
	_ = v725
	var v729 int32
	_ = v729
	var v732 int32
	_ = v732
	var v739 int32
	_ = v739
	var v740 int32
	_ = v740
	var v744 int32
	_ = v744
	var v745 int32
	_ = v745
	var v748 int32
	_ = v748
	var v751 int32
	_ = v751
	var v754 int32
	_ = v754
	var v757 int32
	_ = v757
	var v762 int32
	_ = v762
	var v765 int32
	_ = v765
	var v768 int32
	_ = v768
	var v771 int32
	_ = v771
	var v777 int32
	_ = v777
	var v780 int32
	_ = v780
	var v784 int32
	_ = v784
	var v791 int32
	_ = v791
	var v792 int32
	_ = v792
	var v793 int32
	_ = v793
	var v797 int32
	_ = v797
	var v800 int32
	_ = v800
	var v807 int32
	_ = v807
	var v808 int32
	_ = v808
	var v812 int32
	_ = v812
	var v813 int32
	_ = v813
	var v816 int32
	_ = v816
	var v819 int32
	_ = v819
	var v822 int32
	_ = v822
	var v825 int32
	_ = v825
	var v830 int32
	_ = v830
	var v833 int32
	_ = v833
	var v836 int32
	_ = v836
	var v839 int32
	_ = v839
	var v845 int32
	_ = v845
	var v850 int32
	_ = v850
	v9 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(80)
	m.G0 = v13
	v21 = int32(-98)
	if l7 == v9 {
		v161 = v21
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v13 + int32(80)
	return v850
L2:
	;
	if v161 != 0 {
		v850 = v161
		goto L1
	} else {
		goto L41
	}
L3:
	;
	goto L2
L4:
	;
	if l3 == int32(0) {
		v161 = v21
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v26 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
	if v26 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v84 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 2, 2))))
	if base.Ui32(v84<<(uint(int32(5))%32)) <= base.Ui32(v79) {
		v161 = v21
		goto L3
	} else {
		goto L22
	}
L7:
	;
	v79 = v9
	goto L6
L8:
	;
	goto L9
L9:
	;
	v40 = v26<<(uint(int32(2))%32) + l3 + int32(4)
	v41 = v26 << (uint(int32(5)) % 32)
	v42 = v26 + int32(1)
	goto L11
L10:
	;
	if base.Ui32(v46) <= base.Ui32(int32(65535)) {
		goto L15
	} else {
		goto L16
	}
L11:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	if v46 != 0 {
		goto L10
	} else {
		goto L13
	}
L12:
	;
	v79 = int32(0)
	goto L6
L13:
	;
	v52 = v42 - int32(1)
	if int32(2) <= v52 {
		v40 = v40 - int32(4)
		v41 = v41 - int32(32)
		v42 = v52
		goto L11
	} else {
		goto L14
	}
L14:
	;
	goto L12
L15:
	;
	v79 = v41 - base.I32_clz(v46)
	goto L6
L16:
	;
	goto L17
L17:
	;
	if v46 < int32(0) {
		v79 = v41
		goto L6
	} else {
		goto L18
	}
L18:
	;
	v65 = v41
	v68 = v46
	goto L19
L19:
	;
	v70 = int32(1)
	v71 = v65 - v70
	v73 = v68 << (uint(v70) % 32)
	if int32(0) <= v73 {
		v65 = v71
		v68 = v73
		goto L19
	} else {
		goto L21
	}
L20:
	;
	v79 = v71
	goto L6
L21:
	;
	goto L20
L22:
	;
	v88 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 2))) = uint16(v88)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 8, 4))) = v88
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 4, 1))) = uint8(v88)
	v94 = int32(32)
	if base.Ui32(v79) <= base.Ui32(v94) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v97 = v94
	goto L25
L24:
	;
	v97 = v79
	goto L25
L25:
	;
	v99 = int32(base.Ui32(v97) >> (uint(int32(5)) % 32))
	if base.Ui32(v84) <= base.Ui32(v99) {
		v161 = v21
		goto L3
	} else {
		goto L26
	}
L26:
	;
	v102 = l7 + int32(8)
	v104 = v99 << (uint(int32(2)) % 32)
	v106 = v104 + int32(4)
	if v106 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	base.MemoryFill(m, v102, int32(0), v106)
	goto L29
L28:
	;
	goto L29
L29:
	;
	v109 = int32(1)
	v110 = v99 + v109
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 2))) = uint16(v110)
	v112 = v102 + v104
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4))) = v113 | v109<<(uint(v97)%32)
	v118 = F_sp_sub(m, l7, l3, l7)
	mBase = m.M
	if base.Ui32(int32(32)) < base.Ui32(v79) {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v125 = int32(0)
	v126 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 2))))
	if v126 == v125 {
		v161 = v125
		goto L3
	} else {
		goto L35
	}
L31:
	;
	if v118 != 0 {
		v161 = v118
		goto L3
	} else {
		goto L34
	}
L32:
	;
	if v118 != 0 {
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v123 = base.I32_rem_u_s(v121, v122)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4))) = v123
	goto L30
L34:
	;
	goto L30
L35:
	;
	v136 = v126
	v137 = v126<<(uint(int32(2))%32) + l7 + int32(4)
	goto L37
L36:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 2))) = uint16(v152)
	v161 = v125
	goto L3
L37:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4)))
	if v142 != 0 {
		v152 = v136
		goto L36
	} else {
		goto L39
	}
L38:
	;
	v152 = int32(0)
	goto L36
L39:
	;
	if base.B2i32(v136 < int32(2)) == int32(0) {
		v136 = v136 - int32(1)
		v137 = v137 - int32(4)
		goto L37
	} else {
		goto L40
	}
L40:
	;
	goto L38
L41:
	;
	if l1 < int32(0) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v850 = int32(-173)
	goto L1
L43:
	;
	if base.Ui32(int32(66)) < base.Ui32(l1) {
		goto L42
	} else {
		goto L44
	}
L44:
	;
	if l6 == int32(0) {
		goto L42
	} else {
		goto L45
	}
L45:
	;
	v171 = l1 + int32(8)
	v172 = F_wc_RNG_GenerateBlock(m, l0, v13, v171)
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	v505 = base.AtomicFence(m)
	v506 = int32(0)
	base.MemoryFill(m, v13, v506, int32(74))
	v509 = base.AtomicFence(m)
	v511 = int32(-98)
	if l6 == v506 {
		v527 = v511
		goto L127
	} else {
		goto L128
	}
L47:
	;
	v500 = base.AtomicFence(m)
	base.MemoryFill(m, v13, int32(0), int32(74))
	v504 = base.AtomicFence(m)
	v850 = v499
	goto L1
L48:
	;
	return int32(0)
L49:
	;
	if v172 != 0 {
		v499 = v172
		goto L47
	} else {
		goto L50
	}
L50:
	;
	v182 = m.G0
	v184 = v182 - int32(16)
	v185 = int32(-98)
	if l6 == int32(0) {
		v368 = v185
		goto L52
	} else {
		goto L53
	}
L51:
	;
	if v368 != 0 {
		v499 = v368
		goto L47
	} else {
		goto L80
	}
L52:
	;
	goto L51
L53:
	;
	if v171 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v189 = v13
	goto L56
L55:
	;
	v189 = int32(1)
	goto L56
L56:
	;
	if v189 == int32(0) {
		v368 = v185
		goto L52
	} else {
		goto L57
	}
L57:
	;
	v192 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 2, 2))))
	if base.Ui32(v192<<(uint(int32(2))%32)) < base.Ui32(v171) {
		v368 = v185
		goto L52
	} else {
		goto L58
	}
L58:
	;
	v197 = l1 + int32(11)
	v199 = int32(base.Ui32(v197) >> (uint(int32(2)) % 32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 2))) = uint16(v199)
	v202 = v171 - int32(1)
	if base.Ui32(int32(4)) <= base.Ui32(v171) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v210 = v197
	v214 = l6 + int32(8)
	goto L62
L60:
	;
	v244 = v202
	goto L61
L61:
	;
	v248 = int32(0)
	if v248 <= v244 {
		goto L65
	} else {
		goto L66
	}
L62:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+v210-int32(7))), 0, 4)))
	v225 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4))) = int32(base.Ui32((v219^base.I32_rotr(v219, int32(16)))&int32(-16711936))>>(uint(v225)%32)) ^ base.I32_rotr(v219, v225)
	v231 = int32(4)
	v234 = v210 - v231
	if base.Ui32(int32(6)) < base.Ui32(v234) {
		v210 = v234
		v214 = v214 + v231
		goto L62
	} else {
		goto L64
	}
L63:
	;
	v244 = v234 - int32(4)
	goto L61
L64:
	;
	goto L63
L65:
	;
	v252 = l6 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252+v199<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
	switch v244 - int32(1) {
	case 0:
		goto L69
	case 1:
		goto L70
	default:
		goto L68
	}
L66:
	;
	v277 = v199
	goto L67
L67:
	;
	v278 = int32(65535)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 14, 2))) = uint16(v278)
	v281 = v277 & v278
	if v281 == int32(0) {
		v361 = v248
		goto L71
	} else {
		goto L72
	}
L68:
	;
	v273 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252+v202)), 0, 1))) = uint8(v273)
	v275 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 2))))
	v277 = v275
	goto L67
L69:
	;
	v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171+v252-int32(2))), 0, 1))) = uint8(v270)
	goto L68
L70:
	;
	v265 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171+v252-int32(3))), 0, 1))) = uint8(v265)
	goto L69
L71:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 2))) = uint16(v361)
	v368 = int32(0)
	goto L52
L72:
	;
	if v277&int32(1) != 0 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v286 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 14, 2))))
	v290 = v281 - int32(1)
	v294 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6+int32(8)+v290<<(uint(int32(2))%32))), 0, 4))))
	v300 = v286 & base.I32_wrap_i64(int64(base.Ui64(v294-int64(1))>>(uint(int64(32))%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 14, 2))) = uint16(v300)
	v302 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 14, 2))))
	v304 = v290
	v305 = v302 + v277
	goto L75
L74:
	;
	v304 = v281
	v305 = v277
	goto L75
L75:
	;
	if v277&int32(65535) == int32(1) {
		v361 = v305
		goto L71
	} else {
		goto L76
	}
L76:
	;
	v310 = int32(2)
	v318 = l6 + v304<<(uint(v310)%32)
	v320 = v304 + v310
	v322 = v305
	goto L77
L77:
	;
	v324 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 14, 2))))
	v327 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318+int32(4))), 0, 4))))
	v328 = int64(1)
	v330 = int64(32)
	v333 = v324 & base.I32_wrap_i64(int64(base.Ui64(v327-v328)>>(uint(v330)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 14, 2))) = uint16(v333)
	v335 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 14, 2))))
	v336 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 14, 2))))
	v337 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 4))))
	v343 = v336 & base.I32_wrap_i64(int64(base.Ui64(v337-v328)>>(uint(v330)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 14, 2))) = uint16(v343)
	v347 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 14, 2))))
	v349 = v347 + (v335 + v322)
	v350 = int32(2)
	v351 = v320 - v350
	if v350 < v351 {
		v318 = v318 - int32(8)
		v320 = v351
		v322 = v349
		goto L77
	} else {
		goto L79
	}
L78:
	;
	v361 = v349
	goto L71
L79:
	;
	goto L78
L80:
	;
	if l6 == l3 {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	if v461 != int32(-1) {
		goto L107
	} else {
		goto L108
	}
L82:
	;
	v461 = int32(0)
	goto L81
L83:
	;
	goto L84
L84:
	;
	v381 = int32(-1)
	if l6 == int32(0) {
		v450 = v381
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v461 = v450
	goto L81
L86:
	;
	if l3 == int32(0) {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v461 = int32(1)
	goto L81
L88:
	;
	goto L89
L89:
	;
	v387 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 1))))
	v388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 1))))
	if base.Ui32(v388) < base.Ui32(v387) {
		v450 = v381
		goto L85
	} else {
		goto L90
	}
L90:
	;
	v390 = int32(1)
	if base.Ui32(v387) < base.Ui32(v388) {
		v450 = v390
		goto L85
	} else {
		goto L91
	}
L91:
	;
	v392 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 2))))
	v393 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
	if base.Ui32(v393) < base.Ui32(v392) {
		v438 = v390
		goto L92
	} else {
		goto L93
	}
L92:
	;
	if v387 == int32(1) {
		goto L104
	} else {
		goto L105
	}
L93:
	;
	if base.Ui32(v392) < base.Ui32(v393) {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v438 = int32(-1)
	goto L92
L95:
	;
	v396 = int32(0)
	if v392 == v396 {
		v438 = v396
		goto L92
	} else {
		goto L96
	}
L96:
	;
	v404 = v392<<(uint(int32(2))%32) + int32(4)
	v407 = l6 + v404
	v408 = l3 + v404
	v413 = v392 + int32(1)
	goto L97
L97:
	;
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 0, 4)))
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 0, 4)))
	if base.Ui32(v415) < base.Ui32(v414) {
		goto L99
	} else {
		goto L100
	}
L98:
	;
	v438 = v396
	goto L92
L99:
	;
	v438 = int32(1)
	goto L92
L100:
	;
	goto L101
L101:
	;
	if base.Ui32(v414) < base.Ui32(v415) {
		goto L94
	} else {
		goto L102
	}
L102:
	;
	v419 = int32(4)
	v424 = v413 - int32(1)
	if int32(2) <= v424 {
		v407 = v407 - v419
		v408 = v408 - v419
		v413 = v424
		goto L97
	} else {
		goto L103
	}
L103:
	;
	goto L98
L104:
	;
	v446 = int32(0) - v438
	goto L106
L105:
	;
	v446 = v438
	goto L106
L106:
	;
	v450 = v446
	goto L85
L107:
	;
	v466 = int32(-98)
	if l6 == int32(0) {
		v491 = v466
		goto L111
	} else {
		goto L112
	}
L108:
	;
	goto L109
L109:
	;
	v497 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 2))))
	if v497 != 0 {
		goto L46
	} else {
		goto L125
	}
L110:
	;
	if v495 != 0 {
		v499 = v495
		goto L47
	} else {
		goto L124
	}
L111:
	;
	v495 = v491
	goto L110
L112:
	;
	if l3 == int32(0) {
		v491 = v466
		goto L111
	} else {
		goto L113
	}
L113:
	;
	if l6 == int32(0) {
		v491 = v466
		goto L111
	} else {
		goto L114
	}
L114:
	;
	v473 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 2))))
	if l3 == l6 {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	if base.Ui32(int32(512)) < base.Ui32(v473) {
		v491 = v466
		goto L111
	} else {
		goto L123
	}
L116:
	;
	if base.Ui32(int32(512)) < base.Ui32(v473) {
		goto L115
	} else {
		goto L117
	}
L117:
	;
	v478 = F_sp_div_2(m, l6, l3, int32(0), l6)
	mBase = m.M
	if v478 != 0 {
		v491 = v478
		goto L111
	} else {
		goto L118
	}
L118:
	;
	v479 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 2))))
	if v479 == int32(0) {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	v495 = int32(0)
	goto L110
L120:
	;
	goto L121
L121:
	;
	v484 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 1))))
	v485 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 1))))
	if v484 == v485 {
		v491 = int32(0)
		goto L111
	} else {
		goto L122
	}
L122:
	;
	v487 = F_sp_add(m, l6, l3, l6)
	mBase = m.M
	v495 = v487
	goto L110
L123:
	;
	v490 = F__sp_mod(m, l6, l3, l6)
	mBase = m.M
	v491 = v490
	goto L111
L124:
	;
	goto L109
L125:
	;
	v499 = int32(-121)
	goto L47
L126:
	;
	if v527 != 0 {
		v850 = v527
		goto L1
	} else {
		goto L136
	}
L127:
	;
	goto L126
L128:
	;
	if l7 == int32(0) {
		v527 = v511
		goto L127
	} else {
		goto L129
	}
L129:
	;
	if l3 == int32(0) {
		v527 = v511
		goto L127
	} else {
		goto L130
	}
L130:
	;
	if l6 == int32(0) {
		v527 = v511
		goto L127
	} else {
		goto L131
	}
L131:
	;
	if l3 != l6 {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	v521 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 2, 2))))
	v522 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 2))))
	v523 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 2))))
	if base.Ui32(v521) < base.Ui32(v522+v523) {
		v527 = v511
		goto L127
	} else {
		goto L135
	}
L133:
	;
	goto L134
L134:
	;
	v526 = F__sp_mulmod(m, l6, l7, l3, l6)
	mBase = m.M
	v527 = v526
	goto L127
L135:
	;
	goto L134
L136:
	;
	v529 = l2 + int32(4120)
	v533 = int32(-98)
	if v529 == int32(0) {
		v568 = v533
		goto L138
	} else {
		goto L139
	}
L137:
	;
	if v568 != 0 {
		v850 = v568
		goto L1
	} else {
		goto L153
	}
L138:
	;
	goto L137
L139:
	;
	if l6 == int32(0) {
		v568 = v533
		goto L138
	} else {
		goto L140
	}
L140:
	;
	if v529 == int32(0) {
		v568 = v533
		goto L138
	} else {
		goto L141
	}
L141:
	;
	v540 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 2, 2))))
	v541 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 2))))
	v542 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 0, 2))))
	if base.Ui32(v540) < base.Ui32(v541+v542) {
		v568 = v533
		goto L138
	} else {
		goto L142
	}
L142:
	;
	if v541 != 0 {
		goto L144
	} else {
		goto L145
	}
L143:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 4, 1))) = uint8(v565)
	v568 = int32(0)
	goto L138
L144:
	;
	v546 = v542
	goto L146
L145:
	;
	v546 = int32(0)
	goto L146
L146:
	;
	if v546 == int32(0) {
		goto L147
	} else {
		goto L148
	}
L147:
	;
	v549 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 0, 2))) = uint16(v549)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 8, 4))) = v549
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 4, 1))) = uint8(v549)
	v565 = v549
	goto L143
L148:
	;
	goto L149
L149:
	;
	v556 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 4, 1))))
	v557 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 1))))
	F__sp_mul(m, v529, l6, v529)
	mBase = m.M
	v561 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 0, 2))))
	if v561 != 0 {
		goto L150
	} else {
		goto L151
	}
L150:
	;
	v562 = v556 ^ v557
	goto L152
L151:
	;
	v562 = int32(0)
	goto L152
L152:
	;
	v565 = v562
	goto L143
L153:
	;
	v571 = int32(0)
	v574 = int32(-98)
	if v529 == v571 {
		v594 = v574
		goto L155
	} else {
		goto L156
	}
L154:
	;
	if v594 != 0 {
		v850 = v594
		goto L1
	} else {
		goto L162
	}
L155:
	;
	goto L154
L156:
	;
	if l3 == int32(0) {
		v594 = v574
		goto L155
	} else {
		goto L157
	}
L157:
	;
	v579 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
	if v579 == int32(0) {
		v594 = v574
		goto L155
	} else {
		goto L158
	}
L158:
	;
	v582 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 4, 1))))
	if v582 == int32(1) {
		v594 = v574
		goto L155
	} else {
		goto L159
	}
L159:
	;
	v585 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 1))))
	if v585 == int32(1) {
		v594 = v574
		goto L155
	} else {
		goto L160
	}
L160:
	;
	v588 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 2, 2))))
	if base.Ui32(v588) <= base.Ui32(v579<<(uint(int32(1))%32)) {
		v594 = v574
		goto L155
	} else {
		goto L161
	}
L161:
	;
	F__sp_mont_red(m, v529, l3, l4, v571)
	mBase = m.M
	v594 = int32(0)
	goto L155
L162:
	;
	v598 = int32(-98)
	if l6 == int32(0) {
		v620 = v598
		goto L164
	} else {
		goto L165
	}
L163:
	;
	if v620 != 0 {
		v850 = v620
		goto L1
	} else {
		goto L172
	}
L164:
	;
	goto L163
L165:
	;
	if l5 == int32(0) {
		v620 = v598
		goto L164
	} else {
		goto L166
	}
L166:
	;
	v603 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 2, 2))))
	v604 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 2))))
	if base.Ui32(v603) < base.Ui32(v604<<(uint(int32(1))%32)) {
		v620 = v598
		goto L164
	} else {
		goto L167
	}
L167:
	;
	if v604 == int32(0) {
		goto L169
	} else {
		goto L170
	}
L168:
	;
	v617 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 1))) = uint8(v617)
	v620 = v617
	goto L164
L169:
	;
	v610 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))) = uint16(v610)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = v610
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 1))) = uint8(v610)
	goto L168
L170:
	;
	goto L171
L171:
	;
	F__sp_sqr(m, l6, l5)
	mBase = m.M
	goto L168
L172:
	;
	v622 = int32(0)
	v625 = int32(-98)
	if l5 == v622 {
		v645 = v625
		goto L174
	} else {
		goto L175
	}
L173:
	;
	if v645 != 0 {
		v850 = v645
		goto L1
	} else {
		goto L181
	}
L174:
	;
	goto L173
L175:
	;
	if l3 == int32(0) {
		v645 = v625
		goto L174
	} else {
		goto L176
	}
L176:
	;
	v630 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
	if v630 == int32(0) {
		v645 = v625
		goto L174
	} else {
		goto L177
	}
L177:
	;
	v633 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 1))))
	if v633 == int32(1) {
		v645 = v625
		goto L174
	} else {
		goto L178
	}
L178:
	;
	v636 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 1))))
	if v636 == int32(1) {
		v645 = v625
		goto L174
	} else {
		goto L179
	}
L179:
	;
	v639 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 2, 2))))
	if base.Ui32(v639) <= base.Ui32(v630<<(uint(int32(1))%32)) {
		v645 = v625
		goto L174
	} else {
		goto L180
	}
L180:
	;
	F__sp_mont_red(m, l5, l3, l4, v622)
	mBase = m.M
	v645 = int32(0)
	goto L174
L181:
	;
	v650 = int32(-98)
	if l6 == int32(0) {
		v685 = v650
		goto L183
	} else {
		goto L184
	}
L182:
	;
	if v685 != 0 {
		v850 = v685
		goto L1
	} else {
		goto L198
	}
L183:
	;
	goto L182
L184:
	;
	if l5 == int32(0) {
		v685 = v650
		goto L183
	} else {
		goto L185
	}
L185:
	;
	if l6 == int32(0) {
		v685 = v650
		goto L183
	} else {
		goto L186
	}
L186:
	;
	v657 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 2, 2))))
	v658 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))))
	v659 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 2))))
	if base.Ui32(v657) < base.Ui32(v658+v659) {
		v685 = v650
		goto L183
	} else {
		goto L187
	}
L187:
	;
	if v658 != 0 {
		goto L189
	} else {
		goto L190
	}
L188:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 1))) = uint8(v682)
	v685 = int32(0)
	goto L183
L189:
	;
	v663 = v659
	goto L191
L190:
	;
	v663 = int32(0)
	goto L191
L191:
	;
	if v663 == int32(0) {
		goto L192
	} else {
		goto L193
	}
L192:
	;
	v666 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 2))) = uint16(v666)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 8, 4))) = v666
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 1))) = uint8(v666)
	v682 = v666
	goto L188
L193:
	;
	goto L194
L194:
	;
	v673 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 1))))
	v674 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 1))))
	F__sp_mul(m, l6, l5, l6)
	mBase = m.M
	v678 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 2))))
	if v678 != 0 {
		goto L195
	} else {
		goto L196
	}
L195:
	;
	v679 = v673 ^ v674
	goto L197
L196:
	;
	v679 = int32(0)
	goto L197
L197:
	;
	v682 = v679
	goto L188
L198:
	;
	v688 = int32(0)
	v691 = int32(-98)
	if l6 == v688 {
		v711 = v691
		goto L200
	} else {
		goto L201
	}
L199:
	;
	if v711 != 0 {
		v850 = v711
		goto L1
	} else {
		goto L207
	}
L200:
	;
	goto L199
L201:
	;
	if l3 == int32(0) {
		v711 = v691
		goto L200
	} else {
		goto L202
	}
L202:
	;
	v696 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
	if v696 == int32(0) {
		v711 = v691
		goto L200
	} else {
		goto L203
	}
L203:
	;
	v699 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 1))))
	if v699 == int32(1) {
		v711 = v691
		goto L200
	} else {
		goto L204
	}
L204:
	;
	v702 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 1))))
	if v702 == int32(1) {
		v711 = v691
		goto L200
	} else {
		goto L205
	}
L205:
	;
	v705 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 2, 2))))
	if base.Ui32(v705) <= base.Ui32(v696<<(uint(int32(1))%32)) {
		v711 = v691
		goto L200
	} else {
		goto L206
	}
L206:
	;
	F__sp_mont_red(m, l6, l3, l4, v688)
	mBase = m.M
	v711 = int32(0)
	goto L200
L207:
	;
	v716 = int32(-98)
	if l2 == int32(0) {
		v751 = v716
		goto L209
	} else {
		goto L210
	}
L208:
	;
	if v751 != 0 {
		v850 = v751
		goto L1
	} else {
		goto L224
	}
L209:
	;
	goto L208
L210:
	;
	if l5 == int32(0) {
		v751 = v716
		goto L209
	} else {
		goto L211
	}
L211:
	;
	if l2 == int32(0) {
		v751 = v716
		goto L209
	} else {
		goto L212
	}
L212:
	;
	v723 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	v724 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))))
	v725 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	if base.Ui32(v723) < base.Ui32(v724+v725) {
		v751 = v716
		goto L209
	} else {
		goto L213
	}
L213:
	;
	if v724 != 0 {
		goto L215
	} else {
		goto L216
	}
L214:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v748)
	v751 = int32(0)
	goto L209
L215:
	;
	v729 = v725
	goto L217
L216:
	;
	v729 = int32(0)
	goto L217
L217:
	;
	if v729 == int32(0) {
		goto L218
	} else {
		goto L219
	}
L218:
	;
	v732 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v732)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v732
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v732)
	v748 = v732
	goto L214
L219:
	;
	goto L220
L220:
	;
	v739 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))))
	v740 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 1))))
	F__sp_mul(m, l2, l5, l2)
	mBase = m.M
	v744 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	if v744 != 0 {
		goto L221
	} else {
		goto L222
	}
L221:
	;
	v745 = v739 ^ v740
	goto L223
L222:
	;
	v745 = int32(0)
	goto L223
L223:
	;
	v748 = v745
	goto L214
L224:
	;
	v754 = int32(0)
	v757 = int32(-98)
	if l2 == v754 {
		v777 = v757
		goto L226
	} else {
		goto L227
	}
L225:
	;
	if v777 != 0 {
		v850 = v777
		goto L1
	} else {
		goto L233
	}
L226:
	;
	goto L225
L227:
	;
	if l3 == int32(0) {
		v777 = v757
		goto L226
	} else {
		goto L228
	}
L228:
	;
	v762 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
	if v762 == int32(0) {
		v777 = v757
		goto L226
	} else {
		goto L229
	}
L229:
	;
	v765 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))))
	if v765 == int32(1) {
		v777 = v757
		goto L226
	} else {
		goto L230
	}
L230:
	;
	v768 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 1))))
	if v768 == int32(1) {
		v777 = v757
		goto L226
	} else {
		goto L231
	}
L231:
	;
	v771 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	if base.Ui32(v771) <= base.Ui32(v762<<(uint(int32(1))%32)) {
		v777 = v757
		goto L226
	} else {
		goto L232
	}
L232:
	;
	F__sp_mont_red(m, l2, l3, l4, v754)
	mBase = m.M
	v777 = int32(0)
	goto L226
L233:
	;
	v780 = l2 + int32(2060)
	v784 = int32(-98)
	if v780 == int32(0) {
		v819 = v784
		goto L235
	} else {
		goto L236
	}
L234:
	;
	if v819 != 0 {
		v850 = v819
		goto L1
	} else {
		goto L250
	}
L235:
	;
	goto L234
L236:
	;
	if l6 == int32(0) {
		v819 = v784
		goto L235
	} else {
		goto L237
	}
L237:
	;
	if v780 == int32(0) {
		v819 = v784
		goto L235
	} else {
		goto L238
	}
L238:
	;
	v791 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 2, 2))))
	v792 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 2))))
	v793 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 0, 2))))
	if base.Ui32(v791) < base.Ui32(v792+v793) {
		v819 = v784
		goto L235
	} else {
		goto L239
	}
L239:
	;
	if v792 != 0 {
		goto L241
	} else {
		goto L242
	}
L240:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 4, 1))) = uint8(v816)
	v819 = int32(0)
	goto L235
L241:
	;
	v797 = v793
	goto L243
L242:
	;
	v797 = int32(0)
	goto L243
L243:
	;
	if v797 == int32(0) {
		goto L244
	} else {
		goto L245
	}
L244:
	;
	v800 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 0, 2))) = uint16(v800)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 8, 4))) = v800
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 4, 1))) = uint8(v800)
	v816 = v800
	goto L240
L245:
	;
	goto L246
L246:
	;
	v807 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 4, 1))))
	v808 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 1))))
	F__sp_mul(m, v780, l6, v780)
	mBase = m.M
	v812 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 0, 2))))
	if v812 != 0 {
		goto L247
	} else {
		goto L248
	}
L247:
	;
	v813 = v807 ^ v808
	goto L249
L248:
	;
	v813 = int32(0)
	goto L249
L249:
	;
	v816 = v813
	goto L240
L250:
	;
	v822 = int32(0)
	v825 = int32(-98)
	if v780 == v822 {
		v845 = v825
		goto L252
	} else {
		goto L253
	}
L251:
	;
	v850 = v845
	goto L1
L252:
	;
	goto L251
L253:
	;
	if l3 == int32(0) {
		v845 = v825
		goto L252
	} else {
		goto L254
	}
L254:
	;
	v830 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
	if v830 == int32(0) {
		v845 = v825
		goto L252
	} else {
		goto L255
	}
L255:
	;
	v833 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 4, 1))))
	if v833 == int32(1) {
		v845 = v825
		goto L252
	} else {
		goto L256
	}
L256:
	;
	v836 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 1))))
	if v836 == int32(1) {
		v845 = v825
		goto L252
	} else {
		goto L257
	}
L257:
	;
	v839 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 2, 2))))
	if base.Ui32(v839) <= base.Ui32(v830<<(uint(int32(1))%32)) {
		v845 = v825
		goto L252
	} else {
		goto L258
	}
L258:
	;
	F__sp_mont_red(m, v780, l3, l4, v822)
	mBase = m.M
	v845 = int32(0)
	goto L252
}
func F_wc_ecc_get_curve_id_from_dp_params(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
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
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v319 int32
	_ = v319
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v343 int32
	_ = v343
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v372 int32
	_ = v372
	var v376 int32
	_ = v376
	var v379 int32
	_ = v379
	var v385 int32
	_ = v385
	var v390 int32
	_ = v390
	var v393 int32
	_ = v393
	v6 = int32(-173)
	if l0 == int32(0) {
		v393 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v393
L2:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v9 == int32(0) {
		v393 = v6
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v12 == int32(0) {
		v393 = v6
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v15 == int32(0) {
		v393 = v6
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v18 == int32(0) {
		v393 = v6
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v21 == int32(0) {
		v393 = v6
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v24 == int32(0) {
		v393 = v6
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v30 = int32(-260)
	goto L10
L9:
	;
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+int32(18535528))), 0, 4)))
	v393 = v390
	goto L1
L10:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+int32(18535524))), 0, 4)))
	if v33 != v36 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	return int32(-1)
L12:
	;
	v385 = v30 + int32(52)
	if v385 != 0 {
		v30 = v385
		goto L10
	} else {
		goto L121
	}
L13:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v40 = F_strlen(m, v39)
	mBase = m.M
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+int32(18535536))), 0, 4)))
	v45 = F_strlen(m, v44)
	mBase = m.M
	if v40 != v45 {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	if v40 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	if v95 != 0 {
		goto L12
	} else {
		goto L30
	}
L16:
	;
	v95 = int32(0)
	goto L15
L17:
	;
	goto L18
L18:
	;
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))))
	if v52 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 1))))
	v95 = v86 - v88
	goto L15
L20:
	;
	v84 = v39
	v86 = int32(0)
	goto L19
L21:
	;
	goto L22
L22:
	;
	v56 = int32(1)
	v60 = v44 + v56
	v61 = v39
	v62 = v40 - v56
	v63 = v52
	goto L24
L23:
	;
	v84 = v80
	v86 = v82
	goto L19
L24:
	;
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 1))))
	if v63 != v65 {
		v80 = v61
		v82 = v63
		goto L23
	} else {
		goto L26
	}
L25:
	;
	v80 = v74
	v82 = int32(0)
	goto L23
L26:
	;
	if v65 == int32(0) {
		v80 = v61
		v82 = v63
		goto L23
	} else {
		goto L27
	}
L27:
	;
	if v62 == int32(0) {
		v80 = v61
		v82 = v63
		goto L23
	} else {
		goto L28
	}
L28:
	;
	v71 = int32(1)
	v74 = v61 + v71
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
	if v75 != 0 {
		v60 = v60 + v71
		v61 = v74
		v62 = v62 - v71
		v63 = v75
		goto L24
	} else {
		goto L29
	}
L29:
	;
	goto L25
L30:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v98 = F_strlen(m, v97)
	mBase = m.M
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+int32(18535540))), 0, 4)))
	v103 = F_strlen(m, v102)
	mBase = m.M
	if v98 != v103 {
		goto L12
	} else {
		goto L31
	}
L31:
	;
	if v98 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	if v153 != 0 {
		goto L12
	} else {
		goto L47
	}
L33:
	;
	v153 = int32(0)
	goto L32
L34:
	;
	goto L35
L35:
	;
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))))
	if v110 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 1))))
	v153 = v144 - v146
	goto L32
L37:
	;
	v142 = v97
	v144 = int32(0)
	goto L36
L38:
	;
	goto L39
L39:
	;
	v114 = int32(1)
	v118 = v102 + v114
	v119 = v97
	v120 = v98 - v114
	v121 = v110
	goto L41
L40:
	;
	v142 = v138
	v144 = v140
	goto L36
L41:
	;
	v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 1))))
	if v121 != v123 {
		v138 = v119
		v140 = v121
		goto L40
	} else {
		goto L43
	}
L42:
	;
	v138 = v132
	v140 = int32(0)
	goto L40
L43:
	;
	if v123 == int32(0) {
		v138 = v119
		v140 = v121
		goto L40
	} else {
		goto L44
	}
L44:
	;
	if v120 == int32(0) {
		v138 = v119
		v140 = v121
		goto L40
	} else {
		goto L45
	}
L45:
	;
	v129 = int32(1)
	v132 = v119 + v129
	v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))))
	if v133 != 0 {
		v118 = v118 + v129
		v119 = v132
		v120 = v120 - v129
		v121 = v133
		goto L41
	} else {
		goto L46
	}
L46:
	;
	goto L42
L47:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v156 = F_strlen(m, v155)
	mBase = m.M
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+int32(18535544))), 0, 4)))
	v161 = F_strlen(m, v160)
	mBase = m.M
	if v156 != v161 {
		goto L12
	} else {
		goto L48
	}
L48:
	;
	if v156 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	if v211 != 0 {
		goto L12
	} else {
		goto L64
	}
L50:
	;
	v211 = int32(0)
	goto L49
L51:
	;
	goto L52
L52:
	;
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))))
	if v168 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 1))))
	v211 = v202 - v204
	goto L49
L54:
	;
	v200 = v155
	v202 = int32(0)
	goto L53
L55:
	;
	goto L56
L56:
	;
	v172 = int32(1)
	v176 = v160 + v172
	v177 = v155
	v178 = v156 - v172
	v179 = v168
	goto L58
L57:
	;
	v200 = v196
	v202 = v198
	goto L53
L58:
	;
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))))
	if v179 != v181 {
		v196 = v177
		v198 = v179
		goto L57
	} else {
		goto L60
	}
L59:
	;
	v196 = v190
	v198 = int32(0)
	goto L57
L60:
	;
	if v181 == int32(0) {
		v196 = v177
		v198 = v179
		goto L57
	} else {
		goto L61
	}
L61:
	;
	if v178 == int32(0) {
		v196 = v177
		v198 = v179
		goto L57
	} else {
		goto L62
	}
L62:
	;
	v187 = int32(1)
	v190 = v177 + v187
	v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 1))))
	if v191 != 0 {
		v176 = v176 + v187
		v177 = v190
		v178 = v178 - v187
		v179 = v191
		goto L58
	} else {
		goto L63
	}
L63:
	;
	goto L59
L64:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v214 = F_strlen(m, v213)
	mBase = m.M
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+int32(18535548))), 0, 4)))
	v219 = F_strlen(m, v218)
	mBase = m.M
	if v214 != v219 {
		goto L12
	} else {
		goto L65
	}
L65:
	;
	if v214 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	if v269 != 0 {
		goto L12
	} else {
		goto L81
	}
L67:
	;
	v269 = int32(0)
	goto L66
L68:
	;
	goto L69
L69:
	;
	v226 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 1))))
	if v226 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	v262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 1))))
	v269 = v260 - v262
	goto L66
L71:
	;
	v258 = v213
	v260 = int32(0)
	goto L70
L72:
	;
	goto L73
L73:
	;
	v230 = int32(1)
	v234 = v218 + v230
	v235 = v213
	v236 = v214 - v230
	v237 = v226
	goto L75
L74:
	;
	v258 = v254
	v260 = v256
	goto L70
L75:
	;
	v239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 1))))
	if v237 != v239 {
		v254 = v235
		v256 = v237
		goto L74
	} else {
		goto L77
	}
L76:
	;
	v254 = v248
	v256 = int32(0)
	goto L74
L77:
	;
	if v239 == int32(0) {
		v254 = v235
		v256 = v237
		goto L74
	} else {
		goto L78
	}
L78:
	;
	if v236 == int32(0) {
		v254 = v235
		v256 = v237
		goto L74
	} else {
		goto L79
	}
L79:
	;
	v245 = int32(1)
	v248 = v235 + v245
	v249 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 1))))
	if v249 != 0 {
		v234 = v234 + v245
		v235 = v248
		v236 = v236 - v245
		v237 = v249
		goto L75
	} else {
		goto L80
	}
L80:
	;
	goto L76
L81:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+int32(18535552))), 0, 4)))
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v274 = F_strlen(m, v273)
	mBase = m.M
	v278 = m.G0
	v280 = v278 - int32(4128)
	m.G0 = v280
	v282 = int32(-173)
	if v272 == int32(0) {
		v319 = v282
		goto L83
	} else {
		goto L84
	}
L82:
	;
	if v319 != 0 {
		goto L12
	} else {
		goto L100
	}
L83:
	;
	m.G0 = v280 + int32(4128)
	goto L82
L84:
	;
	if v273 == int32(0) {
		v319 = v282
		goto L83
	} else {
		goto L85
	}
L85:
	;
	goto L86
L86:
	;
	v290 = F_strlen(m, v272)
	mBase = m.M
	if v290 != v274 {
		v319 = int32(-1)
		goto L83
	} else {
		goto L89
	}
L89:
	;
	v294 = F_strncmp(m, v272, v273, v274)
	mBase = m.M
	if v294 != 0 {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v295 = int32(-1)
	goto L92
L91:
	;
	v295 = int32(0)
	goto L92
L92:
	;
	v319 = v295
	goto L83
L100:
	;
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+int32(18535556))), 0, 4)))
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v327 = F_strlen(m, v326)
	mBase = m.M
	v331 = m.G0
	v333 = v331 - int32(4128)
	m.G0 = v333
	v335 = int32(-173)
	if v325 == int32(0) {
		v372 = v335
		goto L102
	} else {
		goto L103
	}
L101:
	;
	if v372 != 0 {
		goto L12
	} else {
		goto L119
	}
L102:
	;
	m.G0 = v333 + int32(4128)
	goto L101
L103:
	;
	if v326 == int32(0) {
		v372 = v335
		goto L102
	} else {
		goto L104
	}
L104:
	;
	goto L105
L105:
	;
	v343 = F_strlen(m, v325)
	mBase = m.M
	if v343 != v327 {
		v372 = int32(-1)
		goto L102
	} else {
		goto L108
	}
L108:
	;
	v347 = F_strncmp(m, v325, v326, v327)
	mBase = m.M
	if v347 != 0 {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v348 = int32(-1)
	goto L111
L110:
	;
	v348 = int32(0)
	goto L111
L111:
	;
	v372 = v348
	goto L102
L119:
	;
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+int32(18535572))), 0, 4)))
	if v376 == v379 {
		goto L9
	} else {
		goto L120
	}
L120:
	;
	goto L12
L121:
	;
	goto L11
}
func F_wc_ecc_is_valid_idx(m *base.Module, l0 int32) int32 {
	return base.B2i32(base.Ui32(l0+int32(1)) < base.Ui32(int32(6)))
}
func F_wc_ecc_sign_hash_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v55, v55__h uint64
	_, _ = v55, v55__h
	var v58 int32
	_ = v58
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v133 int32
	_ = v133
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v154 int32
	_ = v154
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v177 int32
	_ = v177
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v199 int32
	_ = v199
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v213 int32
	_ = v213
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v248 int32
	_ = v248
	var v252 int32
	_ = v252
	var v257 int32
	_ = v257
	var v263 int32
	_ = v263
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v282 int32
	_ = v282
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v303 int32
	_ = v303
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v319 int32
	_ = v319
	var v324 int32
	_ = v324
	var v328 int32
	_ = v328
	var v332 int64
	_ = v332
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v348 int32
	_ = v348
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v365 int64
	_ = v365
	var v366 int64
	_ = v366
	var v368 int64
	_ = v368
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int64
	_ = v375
	var v381 int32
	_ = v381
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v399 int32
	_ = v399
	var v406 int32
	_ = v406
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v432 int32
	_ = v432
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v445 int32
	_ = v445
	var v449 int32
	_ = v449
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v474 int32
	_ = v474
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v484 int32
	_ = v484
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v500 int32
	_ = v500
	var v504 int32
	_ = v504
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v520 int32
	_ = v520
	var v522 int32
	_ = v522
	var v525 int32
	_ = v525
	var v530 int32
	_ = v530
	var v540 int32
	_ = v540
	var v552 int32
	_ = v552
	var v564 int32
	_ = v564
	var v567 int32
	_ = v567
	var v593 int32
	_ = v593
	var v599 int32
	_ = v599
	var v601 int32
	_ = v601
	var v603 int32
	_ = v603
	var v605 int32
	_ = v605
	var v608 int32
	_ = v608
	var v614 int32
	_ = v614
	var v616 int32
	_ = v616
	var v622 int32
	_ = v622
	var v624 int32
	_ = v624
	var v630 int32
	_ = v630
	var v632 int32
	_ = v632
	var v638 int32
	_ = v638
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v662 int32
	_ = v662
	var v664 int32
	_ = v664
	var v665 int32
	_ = v665
	var v669 int32
	_ = v669
	var v673 int32
	_ = v673
	var v677 int32
	_ = v677
	var v686 int32
	_ = v686
	var v693 int32
	_ = v693
	var v695 int32
	_ = v695
	var v696 int32
	_ = v696
	var v703 int32
	_ = v703
	var v706 int32
	_ = v706
	var v708 int32
	_ = v708
	var v715 int32
	_ = v715
	var v723 int32
	_ = v723
	var v733 int32
	_ = v733
	var v743 int32
	_ = v743
	var v744 int32
	_ = v744
	var v749 int32
	_ = v749
	var v753 int32
	_ = v753
	var v754 int32
	_ = v754
	var v757 int32
	_ = v757
	var v764 int32
	_ = v764
	var v766 int32
	_ = v766
	var v767 int32
	_ = v767
	var v771 int32
	_ = v771
	var v774 int32
	_ = v774
	var v779 int32
	_ = v779
	var v781 int32
	_ = v781
	var v784 int32
	_ = v784
	var v792 int32
	_ = v792
	var v796 int32
	_ = v796
	var v801 int32
	_ = v801
	var v807 int32
	_ = v807
	var v813 int32
	_ = v813
	var v816 int32
	_ = v816
	var v826 int32
	_ = v826
	var v830 int32
	_ = v830
	var v834 int32
	_ = v834
	var v847 int32
	_ = v847
	var v852 int32
	_ = v852
	var v855 int32
	_ = v855
	var v857 int32
	_ = v857
	var v859 int32
	_ = v859
	var v860 int32
	_ = v860
	var v863 int32
	_ = v863
	var v868 int32
	_ = v868
	var v872 int32
	_ = v872
	var v876 int64
	_ = v876
	var v882 int32
	_ = v882
	var v884 int32
	_ = v884
	var v886 int32
	_ = v886
	var v887 int32
	_ = v887
	var v892 int32
	_ = v892
	var v900 int32
	_ = v900
	var v902 int32
	_ = v902
	var v904 int32
	_ = v904
	var v906 int32
	_ = v906
	var v909 int64
	_ = v909
	var v910 int64
	_ = v910
	var v912 int64
	_ = v912
	var v915 int32
	_ = v915
	var v917 int32
	_ = v917
	var v918 int32
	_ = v918
	var v919 int64
	_ = v919
	var v925 int32
	_ = v925
	var v929 int32
	_ = v929
	var v931 int32
	_ = v931
	var v932 int32
	_ = v932
	var v933 int32
	_ = v933
	var v943 int32
	_ = v943
	var v950 int32
	_ = v950
	var v963 int32
	_ = v963
	var v969 int32
	_ = v969
	var v970 int32
	_ = v970
	var v972 int32
	_ = v972
	var v974 int32
	_ = v974
	var v975 int32
	_ = v975
	var v978 int32
	_ = v978
	var v986 int32
	_ = v986
	var v989 int32
	_ = v989
	var v990 int32
	_ = v990
	var v995 int32
	_ = v995
	var v996 int32
	_ = v996
	var v997 int32
	_ = v997
	var v1001 int32
	_ = v1001
	var v1006 int32
	_ = v1006
	var v1020 int32
	_ = v1020
	var v1028 int32
	_ = v1028
	var v1032 int32
	_ = v1032
	var v1043 int32
	_ = v1043
	var v1048 int32
	_ = v1048
	var v1055 int32
	_ = v1055
	var v1060 int32
	_ = v1060
	var v1061 int32
	_ = v1061
	var v1066 int32
	_ = v1066
	var v1067 int32
	_ = v1067
	var v1069 int32
	_ = v1069
	var v1072 int32
	_ = v1072
	var v1073 int32
	_ = v1073
	var v1077 int32
	_ = v1077
	var v1080 int32
	_ = v1080
	var v1081 int32
	_ = v1081
	var v1082 int32
	_ = v1082
	var v1086 int32
	_ = v1086
	var v1090 int32
	_ = v1090
	var v1109 int32
	_ = v1109
	var v1114 int32
	_ = v1114
	var v1116 int32
	_ = v1116
	var v1117 int32
	_ = v1117
	var v1118 int32
	_ = v1118
	var v1120 int32
	_ = v1120
	var v1122 int32
	_ = v1122
	var v1123 int32
	_ = v1123
	var v1137 int32
	_ = v1137
	var v1141 int32
	_ = v1141
	var v1142 int32
	_ = v1142
	var v1143 int32
	_ = v1143
	var v1145 int32
	_ = v1145
	var v1146 int32
	_ = v1146
	var v1147 int32
	_ = v1147
	var v1150 int32
	_ = v1150
	var v1157 int32
	_ = v1157
	var v1162 int32
	_ = v1162
	var v1163 int32
	_ = v1163
	var v1168 int32
	_ = v1168
	var v1169 int32
	_ = v1169
	var v1171 int32
	_ = v1171
	var v1174 int32
	_ = v1174
	var v1175 int32
	_ = v1175
	var v1179 int32
	_ = v1179
	var v1180 int32
	_ = v1180
	var v1183 int32
	_ = v1183
	var v1185 int32
	_ = v1185
	var v1195 int32
	_ = v1195
	var v1196 int32
	_ = v1196
	var v1197 int32
	_ = v1197
	var v1200 int32
	_ = v1200
	var v1201 int32
	_ = v1201
	var v1202 int32
	_ = v1202
	var v1203 int32
	_ = v1203
	var v1204 int32
	_ = v1204
	var v1206 int32
	_ = v1206
	var v1216 int32
	_ = v1216
	var v1217 int32
	_ = v1217
	var v1218 int32
	_ = v1218
	var v1221 int32
	_ = v1221
	var v1222 int32
	_ = v1222
	var v1223 int32
	_ = v1223
	var v1225 int32
	_ = v1225
	var v1235 int32
	_ = v1235
	var v1236 int32
	_ = v1236
	var v1237 int32
	_ = v1237
	var v1240 int32
	_ = v1240
	var v1241 int32
	_ = v1241
	var v1242 int32
	_ = v1242
	var v1244 int32
	_ = v1244
	var v1254 int32
	_ = v1254
	var v1255 int32
	_ = v1255
	var v1256 int32
	_ = v1256
	var v1259 int32
	_ = v1259
	var v1260 int32
	_ = v1260
	var v1261 int32
	_ = v1261
	var v1265 int64
	_ = v1265
	var v1269 int32
	_ = v1269
	var v1271 int32
	_ = v1271
	var v1272 int32
	_ = v1272
	var v1276 int32
	_ = v1276
	var v1278 int32
	_ = v1278
	var v1279 int32
	_ = v1279
	var v1292 int32
	_ = v1292
	var v1293 int32
	_ = v1293
	var v1295 int64
	_ = v1295
	var v1296 int64
	_ = v1296
	var v1298 int32
	_ = v1298
	var v1299 int32
	_ = v1299
	var v1303 int32
	_ = v1303
	var v1304 int32
	_ = v1304
	var v1308 int32
	_ = v1308
	var v1310 int32
	_ = v1310
	var v1311 int32
	_ = v1311
	var v1315 int32
	_ = v1315
	var v1316 int32
	_ = v1316
	var v1320 int64
	_ = v1320
	var v1322 int64
	_ = v1322
	var v1323 int64
	_ = v1323
	var v1325 int64
	_ = v1325
	var v1331 int64
	_ = v1331
	var v1335 int32
	_ = v1335
	var v1336 int32
	_ = v1336
	var v1338 int32
	_ = v1338
	var v1357 int32
	_ = v1357
	var v1358 int32
	_ = v1358
	var v1359 int64
	_ = v1359
	var v1365 int32
	_ = v1365
	var v1366 int64
	_ = v1366
	var v1369 int32
	_ = v1369
	var v1370 int32
	_ = v1370
	var v1373 int64
	_ = v1373
	var v1378 int32
	_ = v1378
	var v1380 int32
	_ = v1380
	var v1381 int32
	_ = v1381
	var v1385 int32
	_ = v1385
	var v1388 int32
	_ = v1388
	var v1390 int32
	_ = v1390
	var v1394 int32
	_ = v1394
	var v1398 int64
	_ = v1398
	var v1404 int32
	_ = v1404
	var v1406 int32
	_ = v1406
	var v1408 int32
	_ = v1408
	var v1409 int32
	_ = v1409
	var v1412 int32
	_ = v1412
	var v1419 int32
	_ = v1419
	var v1422 int32
	_ = v1422
	var v1423 int32
	_ = v1423
	var v1428 int32
	_ = v1428
	var v1431 int64
	_ = v1431
	var v1432 int64
	_ = v1432
	var v1434 int64
	_ = v1434
	var v1437 int32
	_ = v1437
	var v1439 int32
	_ = v1439
	var v1440 int32
	_ = v1440
	var v1441 int64
	_ = v1441
	var v1447 int32
	_ = v1447
	var v1451 int32
	_ = v1451
	var v1453 int32
	_ = v1453
	var v1454 int32
	_ = v1454
	var v1455 int32
	_ = v1455
	var v1469 int32
	_ = v1469
	var v1472 int32
	_ = v1472
	var v1476 int32
	_ = v1476
	var v1492 int32
	_ = v1492
	var v1498 int32
	_ = v1498
	var v1500 int32
	_ = v1500
	var v1510 int32
	_ = v1510
	var v1511 int32
	_ = v1511
	var v1512 int32
	_ = v1512
	var v1515 int32
	_ = v1515
	var v1516 int32
	_ = v1516
	var v1517 int32
	_ = v1517
	var v1523 int32
	_ = v1523
	var v1527 int32
	_ = v1527
	var v1535 int32
	_ = v1535
	var v1543 int32
	_ = v1543
	var v1547 int32
	_ = v1547
	var v1555 int32
	_ = v1555
	var v1563 int32
	_ = v1563
	var v1567 int32
	_ = v1567
	var v1575 int32
	_ = v1575
	var v1585 int32
	_ = v1585
	var v1587 int32
	_ = v1587
	var v1588 int32
	_ = v1588
	var v1590 int32
	_ = v1590
	var v1597 int32
	_ = v1597
	var v1600 int32
	_ = v1600
	var v1607 int32
	_ = v1607
	var v1610 int32
	_ = v1610
	var v1617 int32
	_ = v1617
	var v1620 int32
	_ = v1620
	var v1627 int32
	_ = v1627
	var v1633 int32
	_ = v1633
	var v1634 int32
	_ = v1634
	var v1638 int32
	_ = v1638
	var v1644 int32
	_ = v1644
	var v1645 int32
	_ = v1645
	var v1653 int32
	_ = v1653
	var v1657 int32
	_ = v1657
	var v1668 int32
	_ = v1668
	var v1669 int32
	_ = v1669
	var v1688 int32
	_ = v1688
	var v1690 int32
	_ = v1690
	var v1691 int32
	_ = v1691
	var v1693 int32
	_ = v1693
	var v1700 int32
	_ = v1700
	var v1703 int32
	_ = v1703
	var v1710 int32
	_ = v1710
	var v1713 int32
	_ = v1713
	var v1720 int32
	_ = v1720
	var v1723 int32
	_ = v1723
	var v1730 int32
	_ = v1730
	var v1736 int32
	_ = v1736
	var v1737 int32
	_ = v1737
	var v1741 int32
	_ = v1741
	var v1747 int32
	_ = v1747
	var v1748 int32
	_ = v1748
	var v1756 int32
	_ = v1756
	var v1760 int32
	_ = v1760
	var v1791 int32
	_ = v1791
	var v1802 int32
	_ = v1802
	var v1806 int32
	_ = v1806
	var v1814 int32
	_ = v1814
	var v1822 int32
	_ = v1822
	var v1825 int32
	_ = v1825
	var v1828 int32
	_ = v1828
	var v1830 int32
	_ = v1830
	var v1831 int32
	_ = v1831
	var v1833 int32
	_ = v1833
	var v1835 int32
	_ = v1835
	var v1839 int32
	_ = v1839
	var v1841 int32
	_ = v1841
	var v1842 int32
	_ = v1842
	var v1844 int32
	_ = v1844
	var v1846 int32
	_ = v1846
	var v1850 int32
	_ = v1850
	var v1852 int32
	_ = v1852
	var v1853 int32
	_ = v1853
	var v1855 int32
	_ = v1855
	var v1857 int32
	_ = v1857
	var v1861 int32
	_ = v1861
	var v1863 int32
	_ = v1863
	var v1864 int32
	_ = v1864
	var v1866 int32
	_ = v1866
	var v1868 int32
	_ = v1868
	var v1872 int32
	_ = v1872
	var v1874 int32
	_ = v1874
	var v1875 int32
	_ = v1875
	var v1877 int32
	_ = v1877
	var v1879 int32
	_ = v1879
	var v1885 int32
	_ = v1885
	var v1890 int32
	_ = v1890
	var v1900 int32
	_ = v1900
	v17 = m.G0
	v19 = v17 - int32(8480)
	m.G0 = v19
	v21 = int32(37)
	if l3 == int32(0) {
		v44 = v21
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v51 = v19 - (v44<<(uint(int32(2))%32)+int32(15))&int32(-16)
	m.G0 = v51
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8304, 8))) = int64(0)
	v55, v55__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v19, int32(8288), v55, v55__h)
	v58 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8312, 4))) = v58
	base.Simd_p_v128_store(m, v19, int32(8272), v55, v55__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8304, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8300, 4))) = v19 + int32(8320)
	if l3 == v58 {
		goto L6
	} else {
		goto L7
	}
L2:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	if v24 == int32(0) {
		v44 = v21
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v27 = int32(3)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v32 = v28<<(uint(v27)%32) + int32(24)
	if base.Ui32(v32) < base.Ui32(int32(32)) {
		v44 = v27
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v35 = int32(2)
	v44 = int32(base.Ui32(int32(base.Ui32(v32)>>(uint(v35)%32))&int32(1073741816)+int32(12)) >> (uint(v35) % 32))
	goto L1
L5:
	;
	m.G0 = v19 + int32(8480)
	return v1900
L6:
	;
	v1900 = int32(-170)
	goto L5
L7:
	;
	goto L8
L8:
	;
	if l2 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v1900 = int32(-170)
	goto L5
L10:
	;
	goto L11
L11:
	;
	if l0 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v1900 = int32(-170)
	goto L5
L13:
	;
	goto L14
L14:
	;
	if l4 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v1900 = int32(-170)
	goto L5
L16:
	;
	goto L17
L17:
	;
	if l5 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v1900 = int32(-170)
	goto L5
L19:
	;
	goto L20
L20:
	;
	if base.Ui32(l1-int32(65)) < base.Ui32(int32(-49)) {
		v1900 = int32(-279)
		goto L5
	} else {
		goto L21
	}
L21:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v88&int32(-2) != int32(2) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v1900 = int32(-170)
	goto L5
L23:
	;
	goto L24
L24:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	if base.Ui32(v94-int32(5)) < base.Ui32(int32(-6)) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v1900 = int32(-170)
	goto L5
L26:
	;
	goto L27
L27:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	if v101 == int32(0) {
		v1900 = int32(-170)
		goto L5
	} else {
		goto L28
	}
L28:
	;
	v104 = int32(12)
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	v109 = v105<<(uint(int32(3))%32) + int32(24)
	if base.Ui32(v109) < base.Ui32(int32(32)) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v118 = v104
	goto L31
L30:
	;
	v118 = int32(base.Ui32(v109)>>(uint(int32(2))%32))&int32(1073741816) + v104
	goto L31
L31:
	;
	if v118 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	base.MemoryFill(m, v51, int32(0), v118)
	goto L34
L33:
	;
	goto L34
L34:
	;
	v124 = int32(base.Ui32(v109)>>(uint(int32(4))%32)) | int32(1)
	v126 = int32(-98)
	if v51 == int32(0) {
		v141 = v126
		goto L36
	} else {
		goto L37
	}
L35:
	;
	if v141 != 0 {
		v1900 = v141
		goto L5
	} else {
		goto L39
	}
L36:
	;
	goto L35
L37:
	;
	if base.Ui32(int32(512)) < base.Ui32(v124-int32(1)) {
		v141 = v126
		goto L36
	} else {
		goto L38
	}
L38:
	;
	v133 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 2))) = uint16(v133)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4))) = v133
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 1))) = uint8(v133)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 2, 2))) = uint16(v124)
	v141 = v133
	goto L36
L39:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	v146 = F_wc_ecc_curve_load(m, v142, v19+int32(8272), int32(8))
	mBase = m.M
	if v146 != 0 {
		v1791 = v146
		goto L40
	} else {
		goto L41
	}
L40:
	;
	if v51 != 0 {
		goto L433
	} else {
		goto L434
	}
L41:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8288, 4)))
	if v147 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L42:
	;
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	base.MemoryFill(m, v19, int32(0), int32(8272))
	v599 = v19 + int32(6208)
	v601 = v19 + int32(24)
	v603 = v19 + int32(2084)
	v605 = v19 + int32(4144)
	if v599 != 0 {
		goto L127
	} else {
		goto L128
	}
L43:
	;
	if v406 != 0 {
		v1791 = v406
		goto L40
	} else {
		goto L125
	}
L44:
	;
	v208 = int32(3)
	if base.Ui32(v205) < base.Ui32(l1<<(uint(v208)%32)) {
		goto L65
	} else {
		goto L66
	}
L45:
	;
	v205 = int32(0)
	goto L44
L46:
	;
	goto L47
L47:
	;
	v154 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 2))))
	if v154 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v205 = int32(0)
	goto L44
L49:
	;
	goto L50
L50:
	;
	v167 = v154<<(uint(int32(2))%32) + v147 + int32(4)
	v169 = v154 << (uint(int32(5)) % 32)
	v170 = v154 + int32(1)
	goto L52
L51:
	;
	if base.Ui32(v171) <= base.Ui32(int32(65535)) {
		goto L56
	} else {
		goto L57
	}
L52:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4)))
	if v171 != 0 {
		goto L51
	} else {
		goto L54
	}
L53:
	;
	v205 = int32(0)
	goto L44
L54:
	;
	v177 = v170 - int32(1)
	if int32(2) <= v177 {
		v167 = v167 - int32(4)
		v169 = v169 - int32(32)
		v170 = v177
		goto L52
	} else {
		goto L55
	}
L55:
	;
	goto L53
L56:
	;
	v205 = v169 - base.I32_clz(v171)
	goto L44
L57:
	;
	goto L58
L58:
	;
	if int32(0) <= v171 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v188 = v171
	v189 = v169
	goto L62
L60:
	;
	v199 = v169
	goto L61
L61:
	;
	v205 = v199
	goto L44
L62:
	;
	v191 = int32(1)
	v192 = v189 - v191
	v194 = v188 << (uint(v191) % 32)
	if int32(0) <= v194 {
		v188 = v194
		v189 = v192
		goto L62
	} else {
		goto L64
	}
L63:
	;
	v199 = v192
	goto L61
L64:
	;
	goto L63
L65:
	;
	v213 = int32(base.Ui32(v205+int32(7)) >> (uint(v208) % 32))
	goto L67
L66:
	;
	v213 = l1
	goto L67
L67:
	;
	v220 = m.G0
	v222 = v220 - int32(16)
	v223 = int32(-98)
	if v51 == int32(0) {
		v406 = v223
		goto L69
	} else {
		goto L70
	}
L68:
	;
	if v406 != 0 {
		goto L43
	} else {
		goto L97
	}
L69:
	;
	goto L68
L70:
	;
	if v213 != 0 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v227 = l0
	goto L73
L72:
	;
	v227 = int32(1)
	goto L73
L73:
	;
	if v227 == int32(0) {
		v406 = v223
		goto L69
	} else {
		goto L74
	}
L74:
	;
	v230 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 2, 2))))
	if base.Ui32(v230<<(uint(int32(2))%32)) < base.Ui32(v213) {
		v406 = v223
		goto L69
	} else {
		goto L75
	}
L75:
	;
	v235 = v213 + int32(3)
	v237 = int32(base.Ui32(v235) >> (uint(int32(2)) % 32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 2))) = uint16(v237)
	v240 = v213 - int32(1)
	if base.Ui32(int32(4)) <= base.Ui32(v213) {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v248 = v235
	v252 = v51 + int32(8)
	goto L79
L77:
	;
	v282 = v240
	goto L78
L78:
	;
	v286 = int32(0)
	if v286 <= v282 {
		goto L82
	} else {
		goto L83
	}
L79:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v248-int32(7))), 0, 4)))
	v263 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4))) = int32(base.Ui32((v257^base.I32_rotr(v257, int32(16)))&int32(-16711936))>>(uint(v263)%32)) ^ base.I32_rotr(v257, v263)
	v269 = int32(4)
	v272 = v248 - v269
	if base.Ui32(int32(6)) < base.Ui32(v272) {
		v248 = v272
		v252 = v252 + v269
		goto L79
	} else {
		goto L81
	}
L80:
	;
	v282 = v272 - int32(4)
	goto L78
L81:
	;
	goto L80
L82:
	;
	v290 = v51 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290+v237<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
	switch v282 - int32(1) {
	case 0:
		goto L86
	case 1:
		goto L87
	default:
		goto L85
	}
L83:
	;
	v315 = v237
	goto L84
L84:
	;
	v316 = int32(65535)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 14, 2))) = uint16(v316)
	v319 = v315 & v316
	if v319 == int32(0) {
		v399 = v286
		goto L88
	} else {
		goto L89
	}
L85:
	;
	v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290+v240)), 0, 1))) = uint8(v311)
	v313 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 2))))
	v315 = v313
	goto L84
L86:
	;
	v308 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213+v290-int32(2))), 0, 1))) = uint8(v308)
	goto L85
L87:
	;
	v303 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213+v290-int32(3))), 0, 1))) = uint8(v303)
	goto L86
L88:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 2))) = uint16(v399)
	v406 = int32(0)
	goto L69
L89:
	;
	if v315&int32(1) != 0 {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v324 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 14, 2))))
	v328 = v319 - int32(1)
	v332 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+int32(8)+v328<<(uint(int32(2))%32))), 0, 4))))
	v338 = v324 & base.I32_wrap_i64(int64(base.Ui64(v332-int64(1))>>(uint(int64(32))%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 14, 2))) = uint16(v338)
	v340 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 14, 2))))
	v342 = v328
	v343 = v340 + v315
	goto L92
L91:
	;
	v342 = v319
	v343 = v315
	goto L92
L92:
	;
	if v315&int32(65535) == int32(1) {
		v399 = v343
		goto L88
	} else {
		goto L93
	}
L93:
	;
	v348 = int32(2)
	v356 = v51 + v342<<(uint(v348)%32)
	v358 = v342 + v348
	v360 = v343
	goto L94
L94:
	;
	v362 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 14, 2))))
	v365 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356+int32(4))), 0, 4))))
	v366 = int64(1)
	v368 = int64(32)
	v371 = v362 & base.I32_wrap_i64(int64(base.Ui64(v365-v366)>>(uint(v368)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 14, 2))) = uint16(v371)
	v373 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 14, 2))))
	v374 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 14, 2))))
	v375 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 4))))
	v381 = v374 & base.I32_wrap_i64(int64(base.Ui64(v375-v366)>>(uint(v368)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 14, 2))) = uint16(v381)
	v385 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 14, 2))))
	v387 = v385 + (v373 + v360)
	v388 = int32(2)
	v389 = v358 - v388
	if v388 < v389 {
		v356 = v356 - int32(8)
		v358 = v389
		v360 = v387
		goto L94
	} else {
		goto L96
	}
L95:
	;
	v399 = v387
	goto L88
L96:
	;
	goto L95
L97:
	;
	if base.Ui32(v213<<(uint(int32(3))%32)) <= base.Ui32(v205) {
		goto L43
	} else {
		goto L98
	}
L98:
	;
	v418 = int32(8) - v205&int32(7)
	v419 = int32(0)
	if v51 == v419 {
		goto L100
	} else {
		goto L101
	}
L99:
	;
	goto L42
L100:
	;
	goto L99
L101:
	;
	if v418 < int32(0) {
		goto L100
	} else {
		goto L102
	}
L102:
	;
	v432 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 2))))
	v434 = int32(base.Ui32(v418) >> (uint(int32(5)) % 32))
	v436 = v434 & int32(65535)
	if base.Ui32(v432) <= base.Ui32(v436) {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v438 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 2))) = uint16(v438)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4))) = v438
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 1))) = uint8(v438)
	goto L99
L104:
	;
	goto L105
L105:
	;
	v445 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 2, 2))))
	if base.Ui32(v445) < base.Ui32(v432-v436) {
		goto L100
	} else {
		goto L106
	}
L106:
	;
	v449 = v418 & int32(31)
	if v449 != 0 {
		goto L108
	} else {
		goto L109
	}
L107:
	;
	if v552&int32(65535) == int32(0) {
		goto L122
	} else {
		goto L123
	}
L108:
	;
	if (v434+int32(1))&int32(65535) != v432 {
		goto L111
	} else {
		goto L112
	}
L109:
	;
	goto L110
L110:
	;
	v522 = v432 - v434
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 2))) = uint16(v522)
	v525 = v51 + int32(8)
	if v51 == v51 {
		goto L117
	} else {
		goto L118
	}
L111:
	;
	v456 = int32(-1)
	v458 = int32(8)
	v470 = v51 + v458
	v471 = v51 + v436<<(uint(int32(2))%32) + v458
	v474 = v419
	goto L114
L112:
	;
	v500 = int32(0)
	v504 = v419
	goto L113
L113:
	;
	v508 = int32(2)
	v509 = v504 << (uint(v508) % 32)
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v436<<(uint(v508)%32)+v509)), 8, 4)))
	v516 = int32(base.Ui32(v515) >> (uint(v449) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v509)), 8, 4))) = v516
	v520 = v500 + base.B2i32(v516 != int32(0))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 2))) = uint16(v520)
	v552 = v520
	goto L107
L114:
	;
	v478 = int32(4)
	v479 = v471 + v478
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 0, 4)))
	v481 = int32(1)
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 0, 4))) = v480<<(uint(v481)%32)<<(uint(v418^v456)%32) | int32(base.Ui32(v484)>>(uint(v418)%32))
	v491 = v474 + v481
	v492 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 2))))
	if base.Ui32(v491) < base.Ui32((v492+(v434^v456))&int32(65535)) {
		v470 = v470 + v478
		v471 = v479
		v474 = v491
		goto L114
	} else {
		goto L116
	}
L115:
	;
	v500 = v491
	v504 = v491
	goto L113
L116:
	;
	goto L115
L117:
	;
	v530 = v522 & int32(65535) << (uint(int32(2)) % 32)
	if v530 == int32(0) {
		v552 = v522
		goto L107
	} else {
		goto L120
	}
L118:
	;
	goto L119
L119:
	;
	v540 = v522 & int32(65535) << (uint(int32(2)) % 32)
	if v540 == int32(0) {
		v552 = v522
		goto L107
	} else {
		goto L121
	}
L120:
	;
	base.MemoryCopy(m, v525, v525+v436<<(uint(int32(2))%32), v530)
	v552 = v522
	goto L107
L121:
	;
	base.MemoryCopy(m, v525, v51+v436<<(uint(int32(2))%32)+int32(8), v540)
	v552 = v522
	goto L107
L122:
	;
	v564 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 1))) = uint8(v564)
	goto L99
L123:
	;
	goto L124
L124:
	;
	v567 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 1))) = uint8(v567)
	goto L100
L125:
	;
	goto L42
L126:
	;
	goto L145
L127:
	;
	v608 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v599)), 0, 2))) = uint16(v608)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v599)), 8, 4))) = v608
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v599)), 4, 1))) = uint8(v608)
	v614 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v599)), 2, 2))) = uint16(v614)
	goto L129
L128:
	;
	goto L129
L129:
	;
	if v601 != 0 {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v616 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v601)), 0, 2))) = uint16(v616)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v601)), 8, 4))) = v616
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v601)), 4, 1))) = uint8(v616)
	v622 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v601)), 2, 2))) = uint16(v622)
	goto L132
L131:
	;
	goto L132
L132:
	;
	if v603 != 0 {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	v624 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v603)), 0, 2))) = uint16(v624)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v603)), 8, 4))) = v624
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v603)), 4, 1))) = uint8(v624)
	v630 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v603)), 2, 2))) = uint16(v630)
	goto L135
L134:
	;
	goto L135
L135:
	;
	if v605 != 0 {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	v632 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 0, 2))) = uint16(v632)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 8, 4))) = v632
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 4, 1))) = uint8(v632)
	v638 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 2, 2))) = uint16(v638)
	goto L138
L137:
	;
	goto L138
L138:
	;
	goto L140
L140:
	;
	goto L141
L141:
	;
	goto L143
L143:
	;
	goto L144
L144:
	;
	goto L126
L145:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4))) = v593
	v659 = v19 + int32(8272)
	v660 = m.G0
	v662 = v660 - int32(80)
	m.G0 = v662
	v664 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	if v664 != 0 {
		goto L149
	} else {
		goto L150
	}
L146:
	;
	v708 = int32(-98)
	if v703 == int32(0) {
		v723 = v708
		goto L158
	} else {
		goto L159
	}
L147:
	;
	if v696 != 0 {
		goto L153
	} else {
		goto L154
	}
L148:
	;
	v686 = int32(base.Ui32(v669)>>(uint(int32(2))%32)) & int32(1073741816)
	v693 = v662 - (v686+int32(27))&int32(2147483632)
	m.G0 = v693
	v695 = v693
	v696 = v686 + int32(12)
	goto L147
L149:
	;
	v665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664)), 0, 4)))
	v669 = v665<<(uint(int32(3))%32) + int32(24)
	if base.Ui32(int32(31)) < base.Ui32(v669) {
		goto L148
	} else {
		goto L152
	}
L150:
	;
	goto L151
L151:
	;
	v677 = v662 - int32(160)
	m.G0 = v677
	base.MemoryFill(m, v677, int32(0), int32(148))
	v703 = v677
	v706 = int32(35)
	goto L146
L152:
	;
	v673 = v662 - int32(16)
	m.G0 = v673
	v695 = v673
	v696 = int32(12)
	goto L147
L153:
	;
	base.MemoryFill(m, v695, int32(0), v696)
	goto L155
L154:
	;
	goto L155
L155:
	;
	v703 = v695
	v706 = int32(base.Ui32(v669)>>(uint(int32(4))%32)) | int32(1)
	goto L146
L156:
	;
	if v703 != 0 {
		goto L403
	} else {
		goto L404
	}
L157:
	;
	if v723 != 0 {
		v1669 = v723
		goto L156
	} else {
		goto L161
	}
L158:
	;
	goto L157
L159:
	;
	if base.Ui32(int32(512)) < base.Ui32(v706-int32(1)) {
		v723 = v708
		goto L158
	} else {
		goto L160
	}
L160:
	;
	v715 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 0, 2))) = uint16(v715)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 8, 4))) = v715
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 4, 1))) = uint8(v715)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 2, 2))) = uint16(v706)
	v723 = v715
	goto L158
L161:
	;
	if l2 == int32(0) {
		goto L163
	} else {
		goto L164
	}
L162:
	;
	v1109 = base.AtomicFence(m)
	base.MemoryFill(m, v662, int32(0), int32(74))
	v1114 = v19 + int32(4144)
	v1116 = v19 + int32(2084)
	v1117 = int32(6208)
	v1118 = l3 + v1117
	v1120 = v19 + v1117
	v1122 = v19 + int32(24)
	v1123 = base.AtomicFence(m)
	v1137 = int32(64)
	goto L251
L163:
	;
	v1669 = int32(-173)
	goto L156
L164:
	;
	v733 = int32(64)
	goto L165
L165:
	;
	v743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	v744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v743)), 0, 4)))
	if v744 < int32(0) {
		goto L163
	} else {
		goto L167
	}
L166:
	;
	v1669 = int32(-199)
	goto L156
L167:
	;
	if base.Ui32(int32(66)) < base.Ui32(v744) {
		goto L163
	} else {
		goto L168
	}
L168:
	;
	v749 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659)), 16, 4)))
	if v749 == int32(0) {
		goto L163
	} else {
		goto L169
	}
L169:
	;
	v753 = v744 + int32(8)
	v754 = F_wc_RNG_GenerateBlock(m, l2, v662, v753)
	mBase = m.M
	v757 = m.ExcPending
	if v757 != 0 {
		goto L171
	} else {
		goto L172
	}
L170:
	;
	v1082 = base.AtomicFence(m)
	base.MemoryFill(m, v662, int32(0), int32(74))
	v1086 = base.AtomicFence(m)
	if v1081 != int32(-121) {
		v1669 = v1081
		goto L156
	} else {
		goto L249
	}
L171:
	;
	return int32(0)
L172:
	;
	if v754 != 0 {
		v1081 = v754
		goto L170
	} else {
		goto L173
	}
L173:
	;
	v764 = m.G0
	v766 = v764 - int32(16)
	v767 = int32(-98)
	if v703 == int32(0) {
		v950 = v767
		goto L175
	} else {
		goto L176
	}
L174:
	;
	if v950 != 0 {
		v1081 = v950
		goto L170
	} else {
		goto L203
	}
L175:
	;
	goto L174
L176:
	;
	if v753 != 0 {
		goto L177
	} else {
		goto L178
	}
L177:
	;
	v771 = v662
	goto L179
L178:
	;
	v771 = int32(1)
	goto L179
L179:
	;
	if v771 == int32(0) {
		v950 = v767
		goto L175
	} else {
		goto L180
	}
L180:
	;
	v774 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 2, 2))))
	if base.Ui32(v774<<(uint(int32(2))%32)) < base.Ui32(v753) {
		v950 = v767
		goto L175
	} else {
		goto L181
	}
L181:
	;
	v779 = v744 + int32(11)
	v781 = int32(base.Ui32(v779) >> (uint(int32(2)) % 32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 0, 2))) = uint16(v781)
	v784 = v753 - int32(1)
	if base.Ui32(int32(4)) <= base.Ui32(v753) {
		goto L182
	} else {
		goto L183
	}
L182:
	;
	v792 = v779
	v796 = v703 + int32(8)
	goto L185
L183:
	;
	v826 = v784
	goto L184
L184:
	;
	v830 = int32(0)
	if v830 <= v826 {
		goto L188
	} else {
		goto L189
	}
L185:
	;
	v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v662+v792-int32(7))), 0, 4)))
	v807 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796)), 0, 4))) = int32(base.Ui32((v801^base.I32_rotr(v801, int32(16)))&int32(-16711936))>>(uint(v807)%32)) ^ base.I32_rotr(v801, v807)
	v813 = int32(4)
	v816 = v792 - v813
	if base.Ui32(int32(6)) < base.Ui32(v816) {
		v792 = v816
		v796 = v796 + v813
		goto L185
	} else {
		goto L187
	}
L186:
	;
	v826 = v816 - int32(4)
	goto L184
L187:
	;
	goto L186
L188:
	;
	v834 = v703 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v834+v781<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
	switch v826 - int32(1) {
	case 0:
		goto L192
	case 1:
		goto L193
	default:
		goto L191
	}
L189:
	;
	v859 = v781
	goto L190
L190:
	;
	v860 = int32(65535)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766)), 14, 2))) = uint16(v860)
	v863 = v859 & v860
	if v863 == int32(0) {
		v943 = v830
		goto L194
	} else {
		goto L195
	}
L191:
	;
	v855 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v662)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v834+v784)), 0, 1))) = uint8(v855)
	v857 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 0, 2))))
	v859 = v857
	goto L190
L192:
	;
	v852 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v662)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v753+v834-int32(2))), 0, 1))) = uint8(v852)
	goto L191
L193:
	;
	v847 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v662)), 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v753+v834-int32(3))), 0, 1))) = uint8(v847)
	goto L192
L194:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 0, 2))) = uint16(v943)
	v950 = int32(0)
	goto L175
L195:
	;
	if v859&int32(1) != 0 {
		goto L196
	} else {
		goto L197
	}
L196:
	;
	v868 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766)), 14, 2))))
	v872 = v863 - int32(1)
	v876 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703+int32(8)+v872<<(uint(int32(2))%32))), 0, 4))))
	v882 = v868 & base.I32_wrap_i64(int64(base.Ui64(v876-int64(1))>>(uint(int64(32))%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766)), 14, 2))) = uint16(v882)
	v884 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766)), 14, 2))))
	v886 = v872
	v887 = v884 + v859
	goto L198
L197:
	;
	v886 = v863
	v887 = v859
	goto L198
L198:
	;
	if v859&int32(65535) == int32(1) {
		v943 = v887
		goto L194
	} else {
		goto L199
	}
L199:
	;
	v892 = int32(2)
	v900 = v703 + v886<<(uint(v892)%32)
	v902 = v886 + v892
	v904 = v887
	goto L200
L200:
	;
	v906 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766)), 14, 2))))
	v909 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900+int32(4))), 0, 4))))
	v910 = int64(1)
	v912 = int64(32)
	v915 = v906 & base.I32_wrap_i64(int64(base.Ui64(v909-v910)>>(uint(v912)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766)), 14, 2))) = uint16(v915)
	v917 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766)), 14, 2))))
	v918 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766)), 14, 2))))
	v919 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900)), 0, 4))))
	v925 = v918 & base.I32_wrap_i64(int64(base.Ui64(v919-v910)>>(uint(v912)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766)), 14, 2))) = uint16(v925)
	v929 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766)), 14, 2))))
	v931 = v929 + (v917 + v904)
	v932 = int32(2)
	v933 = v902 - v932
	if v932 < v933 {
		v900 = v900 - int32(8)
		v902 = v933
		v904 = v931
		goto L200
	} else {
		goto L202
	}
L201:
	;
	v943 = v931
	goto L194
L202:
	;
	goto L201
L203:
	;
	if v703 == v749 {
		goto L205
	} else {
		goto L206
	}
L204:
	;
	if v1043 != int32(-1) {
		goto L230
	} else {
		goto L231
	}
L205:
	;
	v1043 = int32(0)
	goto L204
L206:
	;
	goto L207
L207:
	;
	v963 = int32(-1)
	if v703 == int32(0) {
		v1032 = v963
		goto L208
	} else {
		goto L209
	}
L208:
	;
	v1043 = v1032
	goto L204
L209:
	;
	if v749 == int32(0) {
		goto L210
	} else {
		goto L211
	}
L210:
	;
	v1043 = int32(1)
	goto L204
L211:
	;
	goto L212
L212:
	;
	v969 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 4, 1))))
	v970 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v749)), 4, 1))))
	if base.Ui32(v970) < base.Ui32(v969) {
		v1032 = v963
		goto L208
	} else {
		goto L213
	}
L213:
	;
	v972 = int32(1)
	if base.Ui32(v969) < base.Ui32(v970) {
		v1032 = v972
		goto L208
	} else {
		goto L214
	}
L214:
	;
	v974 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 0, 2))))
	v975 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v749)), 0, 2))))
	if base.Ui32(v975) < base.Ui32(v974) {
		v1020 = v972
		goto L215
	} else {
		goto L216
	}
L215:
	;
	if v969 == int32(1) {
		goto L227
	} else {
		goto L228
	}
L216:
	;
	if base.Ui32(v974) < base.Ui32(v975) {
		goto L217
	} else {
		goto L218
	}
L217:
	;
	v1020 = int32(-1)
	goto L215
L218:
	;
	v978 = int32(0)
	if v974 == v978 {
		v1020 = v978
		goto L215
	} else {
		goto L219
	}
L219:
	;
	v986 = v974<<(uint(int32(2))%32) + int32(4)
	v989 = v703 + v986
	v990 = v749 + v986
	v995 = v974 + int32(1)
	goto L220
L220:
	;
	v996 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v989)), 0, 4)))
	v997 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v990)), 0, 4)))
	if base.Ui32(v997) < base.Ui32(v996) {
		goto L222
	} else {
		goto L223
	}
L221:
	;
	v1020 = v978
	goto L215
L222:
	;
	v1020 = int32(1)
	goto L215
L223:
	;
	goto L224
L224:
	;
	if base.Ui32(v996) < base.Ui32(v997) {
		goto L217
	} else {
		goto L225
	}
L225:
	;
	v1001 = int32(4)
	v1006 = v995 - int32(1)
	if int32(2) <= v1006 {
		v989 = v989 - v1001
		v990 = v990 - v1001
		v995 = v1006
		goto L220
	} else {
		goto L226
	}
L226:
	;
	goto L221
L227:
	;
	v1028 = int32(0) - v1020
	goto L229
L228:
	;
	v1028 = v1020
	goto L229
L229:
	;
	v1032 = v1028
	goto L208
L230:
	;
	v1048 = int32(-98)
	if v703 == int32(0) {
		v1073 = v1048
		goto L234
	} else {
		goto L235
	}
L231:
	;
	goto L232
L232:
	;
	v1080 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 0, 2))))
	if v1080 != 0 {
		goto L162
	} else {
		goto L248
	}
L233:
	;
	if v1077 != 0 {
		v1081 = v1077
		goto L170
	} else {
		goto L247
	}
L234:
	;
	v1077 = v1073
	goto L233
L235:
	;
	if v749 == int32(0) {
		v1073 = v1048
		goto L234
	} else {
		goto L236
	}
L236:
	;
	if v703 == int32(0) {
		v1073 = v1048
		goto L234
	} else {
		goto L237
	}
L237:
	;
	v1055 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 0, 2))))
	if v749 == v703 {
		goto L238
	} else {
		goto L239
	}
L238:
	;
	if base.Ui32(int32(512)) < base.Ui32(v1055) {
		v1073 = v1048
		goto L234
	} else {
		goto L246
	}
L239:
	;
	if base.Ui32(int32(512)) < base.Ui32(v1055) {
		goto L238
	} else {
		goto L240
	}
L240:
	;
	v1060 = F_sp_div_2(m, v703, v749, int32(0), v703)
	mBase = m.M
	if v1060 != 0 {
		v1073 = v1060
		goto L234
	} else {
		goto L241
	}
L241:
	;
	v1061 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 0, 2))))
	if v1061 == int32(0) {
		goto L242
	} else {
		goto L243
	}
L242:
	;
	v1077 = int32(0)
	goto L233
L243:
	;
	goto L244
L244:
	;
	v1066 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 4, 1))))
	v1067 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v749)), 4, 1))))
	if v1066 == v1067 {
		v1073 = int32(0)
		goto L234
	} else {
		goto L245
	}
L245:
	;
	v1069 = F_sp_add(m, v703, v749, v703)
	mBase = m.M
	v1077 = v1069
	goto L233
L246:
	;
	v1072 = F__sp_mod(m, v703, v749, v703)
	mBase = m.M
	v1073 = v1072
	goto L234
L247:
	;
	goto L232
L248:
	;
	v1081 = int32(-121)
	goto L170
L249:
	;
	v1090 = v733 - int32(1)
	if v1090 != 0 {
		v733 = v1090
		goto L165
	} else {
		goto L250
	}
L250:
	;
	goto L166
L251:
	;
	v1141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	v1142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1141)), 0, 4)))
	v1143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1141)), 4, 4)))
	v1145 = F__ecc_make_key_ex(m, l2, v1142, v19, v1143, int32(0))
	mBase = m.M
	v1146 = m.ExcPending
	if v1146 != 0 {
		goto L171
	} else {
		goto L253
	}
L252:
	;
	v1669 = int32(-199)
	goto L156
L253:
	;
	if v1145 != 0 {
		v1669 = v1145
		goto L156
	} else {
		goto L254
	}
L254:
	;
	v1147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659)), 16, 4)))
	v1150 = int32(-98)
	if v1122 == int32(0) {
		v1175 = v1150
		goto L256
	} else {
		goto L257
	}
L255:
	;
	if v1179 != 0 {
		v1669 = v1179
		goto L156
	} else {
		goto L269
	}
L256:
	;
	v1179 = v1175
	goto L255
L257:
	;
	if v1147 == int32(0) {
		v1175 = v1150
		goto L256
	} else {
		goto L258
	}
L258:
	;
	if l4 == int32(0) {
		v1175 = v1150
		goto L256
	} else {
		goto L259
	}
L259:
	;
	v1157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1122)), 0, 2))))
	if v1147 == l4 {
		goto L260
	} else {
		goto L261
	}
L260:
	;
	if base.Ui32(int32(512)) < base.Ui32(v1157) {
		v1175 = v1150
		goto L256
	} else {
		goto L268
	}
L261:
	;
	if base.Ui32(int32(512)) < base.Ui32(v1157) {
		goto L260
	} else {
		goto L262
	}
L262:
	;
	v1162 = F_sp_div_2(m, v1122, v1147, int32(0), l4)
	mBase = m.M
	if v1162 != 0 {
		v1175 = v1162
		goto L256
	} else {
		goto L263
	}
L263:
	;
	v1163 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 2))))
	if v1163 == int32(0) {
		goto L264
	} else {
		goto L265
	}
L264:
	;
	v1179 = int32(0)
	goto L255
L265:
	;
	goto L266
L266:
	;
	v1168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 1))))
	v1169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1147)), 4, 1))))
	if v1168 == v1169 {
		v1175 = int32(0)
		goto L256
	} else {
		goto L267
	}
L267:
	;
	v1171 = F_sp_add(m, l4, v1147, l4)
	mBase = m.M
	v1179 = v1171
	goto L255
L268:
	;
	v1174 = F__sp_mod(m, v1122, v1147, l4)
	mBase = m.M
	v1175 = v1174
	goto L256
L269:
	;
	v1180 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 2))))
	if v1180 == int32(0) {
		goto L270
	} else {
		goto L271
	}
L270:
	;
	if v1122 != 0 {
		goto L355
	} else {
		goto L356
	}
L271:
	;
	v1183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659)), 16, 4)))
	v1185 = int32(-98)
	if v1120 == int32(0) {
		v1201 = v1185
		goto L273
	} else {
		goto L274
	}
L272:
	;
	if v1201 != 0 {
		v1669 = v1201
		goto L156
	} else {
		goto L282
	}
L273:
	;
	goto L272
L274:
	;
	if v703 == int32(0) {
		v1201 = v1185
		goto L273
	} else {
		goto L275
	}
L275:
	;
	if v1183 == int32(0) {
		v1201 = v1185
		goto L273
	} else {
		goto L276
	}
L276:
	;
	if v1120 == int32(0) {
		v1201 = v1185
		goto L273
	} else {
		goto L277
	}
L277:
	;
	if v1183 != v1120 {
		goto L278
	} else {
		goto L279
	}
L278:
	;
	v1195 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1120)), 2, 2))))
	v1196 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 0, 2))))
	v1197 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1120)), 0, 2))))
	if base.Ui32(v1195) < base.Ui32(v1196+v1197) {
		v1201 = v1185
		goto L273
	} else {
		goto L281
	}
L279:
	;
	goto L280
L280:
	;
	v1200 = F__sp_mulmod(m, v1120, v703, v1183, v1120)
	mBase = m.M
	v1201 = v1200
	goto L273
L281:
	;
	goto L280
L282:
	;
	v1202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659)), 16, 4)))
	v1203 = F_sp_invmod(m, v1120, v1202, v1120)
	mBase = m.M
	if v1203 != 0 {
		v1669 = v1203
		goto L156
	} else {
		goto L283
	}
L283:
	;
	v1204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659)), 16, 4)))
	v1206 = int32(-98)
	if v1118 == int32(0) {
		v1222 = v1206
		goto L285
	} else {
		goto L286
	}
L284:
	;
	if v1222 != 0 {
		v1669 = v1222
		goto L156
	} else {
		goto L294
	}
L285:
	;
	goto L284
L286:
	;
	if l4 == int32(0) {
		v1222 = v1206
		goto L285
	} else {
		goto L287
	}
L287:
	;
	if v1204 == int32(0) {
		v1222 = v1206
		goto L285
	} else {
		goto L288
	}
L288:
	;
	if l5 == int32(0) {
		v1222 = v1206
		goto L285
	} else {
		goto L289
	}
L289:
	;
	if v1204 != l5 {
		goto L290
	} else {
		goto L291
	}
L290:
	;
	v1216 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 2, 2))))
	v1217 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 2))))
	v1218 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1118)), 0, 2))))
	if base.Ui32(v1216) < base.Ui32(v1217+v1218) {
		v1222 = v1206
		goto L285
	} else {
		goto L293
	}
L291:
	;
	goto L292
L292:
	;
	v1221 = F__sp_mulmod(m, v1118, l4, v1204, l5)
	mBase = m.M
	v1222 = v1221
	goto L285
L293:
	;
	goto L292
L294:
	;
	v1223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659)), 16, 4)))
	v1225 = int32(-98)
	if v1120 == int32(0) {
		v1241 = v1225
		goto L296
	} else {
		goto L297
	}
L295:
	;
	if v1241 != 0 {
		v1669 = v1241
		goto L156
	} else {
		goto L305
	}
L296:
	;
	goto L295
L297:
	;
	if l5 == int32(0) {
		v1241 = v1225
		goto L296
	} else {
		goto L298
	}
L298:
	;
	if v1223 == int32(0) {
		v1241 = v1225
		goto L296
	} else {
		goto L299
	}
L299:
	;
	if l5 == int32(0) {
		v1241 = v1225
		goto L296
	} else {
		goto L300
	}
L300:
	;
	if v1223 != l5 {
		goto L301
	} else {
		goto L302
	}
L301:
	;
	v1235 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 2, 2))))
	v1236 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))))
	v1237 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1120)), 0, 2))))
	if base.Ui32(v1235) < base.Ui32(v1236+v1237) {
		v1241 = v1225
		goto L296
	} else {
		goto L304
	}
L302:
	;
	goto L303
L303:
	;
	v1240 = F__sp_mulmod(m, v1120, l5, v1223, l5)
	mBase = m.M
	v1241 = v1240
	goto L296
L304:
	;
	goto L303
L305:
	;
	v1242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659)), 16, 4)))
	v1244 = int32(-98)
	if v1120 == int32(0) {
		v1260 = v1244
		goto L307
	} else {
		goto L308
	}
L306:
	;
	if v1260 != 0 {
		v1669 = v1260
		goto L156
	} else {
		goto L316
	}
L307:
	;
	goto L306
L308:
	;
	if v51 == int32(0) {
		v1260 = v1244
		goto L307
	} else {
		goto L309
	}
L309:
	;
	if v1242 == int32(0) {
		v1260 = v1244
		goto L307
	} else {
		goto L310
	}
L310:
	;
	if v1120 == int32(0) {
		v1260 = v1244
		goto L307
	} else {
		goto L311
	}
L311:
	;
	if v1242 != v1120 {
		goto L312
	} else {
		goto L313
	}
L312:
	;
	v1254 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1120)), 2, 2))))
	v1255 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 2))))
	v1256 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1120)), 0, 2))))
	if base.Ui32(v1254) < base.Ui32(v1255+v1256) {
		v1260 = v1244
		goto L307
	} else {
		goto L315
	}
L313:
	;
	goto L314
L314:
	;
	v1259 = F__sp_mulmod(m, v1120, v51, v1242, v1120)
	mBase = m.M
	v1260 = v1259
	goto L307
L315:
	;
	goto L314
L316:
	;
	v1261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659)), 16, 4)))
	v1265 = int64(0)
	v1269 = m.G0
	v1271 = v1269 - int32(16)
	v1272 = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1271)), 4, 4))) = v1272
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1271)), 0, 4))) = v1272
	v1276 = int32(-98)
	if v1261 == l5 {
		v1492 = v1276
		goto L318
	} else {
		goto L319
	}
L317:
	;
	if v1492 != 0 {
		v1669 = v1492
		goto L156
	} else {
		goto L341
	}
L318:
	;
	goto L317
L319:
	;
	v1278 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1261)), 0, 2))))
	v1279 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 2, 2))))
	if base.Ui32(v1279) < base.Ui32(v1278) {
		v1492 = v1276
		goto L318
	} else {
		goto L320
	}
L320:
	;
	if v1278 == int32(0) {
		goto L323
	} else {
		goto L324
	}
L321:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))) = uint16(v1476)
	v1492 = int32(0)
	goto L318
L322:
	;
	v1469 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 1))) = uint8(v1469)
	v1472 = int32(65535)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1271)), 14, 2))) = uint16(v1472)
	v1476 = v1469
	goto L321
L323:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1271)), 8, 4))) = int32(-1)
	goto L322
L324:
	;
	goto L325
L325:
	;
	v1292 = int32(8)
	v1293 = int32(0)
	v1295 = v1265
	v1296 = v1265
	goto L326
L326:
	;
	v1298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1271)), 4, 4)))
	v1299 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1120)), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1271)), 4, 4))) = v1298 + base.B2i32(v1299 == v1293)
	v1303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1271)), 0, 4)))
	v1304 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1271)), 0, 4))) = v1303 + base.B2i32(v1304 == v1293)
	v1308 = l5 + v1292
	v1310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1308)), 0, 4)))
	v1311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1271)), 0, 4)))
	v1315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1120+v1292)), 0, 4)))
	v1316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1271)), 4, 4)))
	v1320 = base.I64_extend_i32_u(v1310&v1311) + (v1296 + base.I64_extend_i32_u(v1315&v1316))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1308)), 0, 4))) = uint32(v1320)
	v1322 = int64(32)
	v1323 = int64(base.Ui64(v1320) >> (uint(v1322) % 64))
	v1325 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1261+v1292)), 0, 4))))
	v1331 = (v1295 - v1325 + v1320&int64(4294967295)) >> (uint(v1322) % 64)
	v1335 = v1293 + int32(1)
	v1336 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1261)), 0, 2))))
	if base.Ui32(v1335) < base.Ui32(v1336) {
		v1292 = v1292 + int32(4)
		v1293 = v1335
		v1295 = v1331
		v1296 = v1323
		goto L326
	} else {
		goto L328
	}
L327:
	;
	v1338 = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1271)), 8, 4))) = base.I32_wrap_i64((v1331+v1323)>>(uint(int64(63))%64)) ^ v1338
	if v1336 == int32(0) {
		goto L322
	} else {
		goto L329
	}
L328:
	;
	goto L327
L329:
	;
	v1357 = int32(0)
	v1358 = v1338
	v1359 = int64(0)
	goto L330
L330:
	;
	v1365 = l5 + v1357 + int32(8)
	v1366 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1365)), 0, 4))))
	v1369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1261+int32(8)+v1357)), 0, 4)))
	v1370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1271)), 8, 4)))
	v1373 = v1359 + v1366 - base.I64_extend_i32_u(v1369&v1370)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1365)), 0, 4))) = uint32(v1373)
	v1378 = v1358 + int32(1)
	v1380 = v1357 + int32(4)
	v1381 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1261)), 0, 2))))
	if base.Ui32(v1358+int32(2)) < base.Ui32(v1381) {
		v1357 = v1380
		v1358 = v1378
		v1359 = v1373 >> (uint(int64(32)) % 64)
		goto L330
	} else {
		goto L332
	}
L331:
	;
	v1385 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 1))) = uint8(v1385)
	v1388 = v1358 + int32(2)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))) = uint16(v1388)
	v1390 = int32(65535)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1271)), 14, 2))) = uint16(v1390)
	if v1378&int32(1) != 0 {
		goto L334
	} else {
		goto L335
	}
L332:
	;
	goto L331
L333:
	;
	if v1380 == int32(4) {
		v1476 = v1409
		goto L321
	} else {
		goto L337
	}
L334:
	;
	v1408 = v1388
	v1409 = v1388
	goto L333
L335:
	;
	goto L336
L336:
	;
	v1394 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1271)), 14, 2))))
	v1398 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5+v1380+int32(4))), 0, 4))))
	v1404 = v1394 & base.I32_wrap_i64(int64(base.Ui64(v1398-int64(1))>>(uint(int64(32))%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1271)), 14, 2))) = uint16(v1404)
	v1406 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1271)), 14, 2))))
	v1408 = v1378
	v1409 = v1406 + v1388
	goto L333
L337:
	;
	v1412 = int32(2)
	v1419 = v1409
	v1422 = l5 + v1408<<(uint(v1412)%32)
	v1423 = v1408 + v1412
	goto L338
L338:
	;
	v1428 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1271)), 14, 2))))
	v1431 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1422+int32(4))), 0, 4))))
	v1432 = int64(1)
	v1434 = int64(32)
	v1437 = v1428 & base.I32_wrap_i64(int64(base.Ui64(v1431-v1432)>>(uint(v1434)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1271)), 14, 2))) = uint16(v1437)
	v1439 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1271)), 14, 2))))
	v1440 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1271)), 14, 2))))
	v1441 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1422)), 0, 4))))
	v1447 = v1440 & base.I32_wrap_i64(int64(base.Ui64(v1441-v1432)>>(uint(v1434)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1271)), 14, 2))) = uint16(v1447)
	v1451 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1271)), 14, 2))))
	v1453 = v1451 + (v1439 + v1419)
	v1454 = int32(2)
	v1455 = v1423 - v1454
	if v1454 < v1455 {
		v1419 = v1453
		v1422 = v1422 - int32(8)
		v1423 = v1455
		goto L338
	} else {
		goto L340
	}
L339:
	;
	v1476 = v1453
	goto L321
L340:
	;
	goto L339
L341:
	;
	v1498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659)), 16, 4)))
	v1500 = int32(-98)
	if l5 == int32(0) {
		v1516 = v1500
		goto L343
	} else {
		goto L344
	}
L342:
	;
	if v1516 != 0 {
		v1669 = v1516
		goto L156
	} else {
		goto L352
	}
L343:
	;
	goto L342
L344:
	;
	if v703 == int32(0) {
		v1516 = v1500
		goto L343
	} else {
		goto L345
	}
L345:
	;
	if v1498 == int32(0) {
		v1516 = v1500
		goto L343
	} else {
		goto L346
	}
L346:
	;
	if l5 == int32(0) {
		v1516 = v1500
		goto L343
	} else {
		goto L347
	}
L347:
	;
	if v1498 != l5 {
		goto L348
	} else {
		goto L349
	}
L348:
	;
	v1510 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 2, 2))))
	v1511 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 0, 2))))
	v1512 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))))
	if base.Ui32(v1510) < base.Ui32(v1511+v1512) {
		v1516 = v1500
		goto L343
	} else {
		goto L351
	}
L349:
	;
	goto L350
L350:
	;
	v1515 = F__sp_mulmod(m, l5, v703, v1498, l5)
	mBase = m.M
	v1516 = v1515
	goto L343
L351:
	;
	goto L350
L352:
	;
	v1517 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))))
	if v1517 == int32(0) {
		goto L270
	} else {
		goto L353
	}
L353:
	;
	v1669 = int32(0)
	goto L156
L354:
	;
	if v1116 != 0 {
		goto L362
	} else {
		goto L363
	}
L355:
	;
	v1523 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1122)), 0, 2))))
	if v1523 == int32(0) {
		goto L358
	} else {
		goto L359
	}
L356:
	;
	goto L357
L357:
	;
	goto L354
L358:
	;
	v1535 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1122)), 0, 2))) = uint16(v1535)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1122)), 8, 4))) = v1535
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1122)), 4, 1))) = uint8(v1535)
	goto L357
L359:
	;
	v1527 = v1523 << (uint(int32(2)) % 32)
	if v1527 == int32(0) {
		goto L358
	} else {
		goto L360
	}
L360:
	;
	base.MemoryFill(m, v19+int32(32), int32(0), v1527)
	goto L358
L361:
	;
	if v1114 != 0 {
		goto L369
	} else {
		goto L370
	}
L362:
	;
	v1543 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1116)), 0, 2))))
	if v1543 == int32(0) {
		goto L365
	} else {
		goto L366
	}
L363:
	;
	goto L364
L364:
	;
	goto L361
L365:
	;
	v1555 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1116)), 0, 2))) = uint16(v1555)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1116)), 8, 4))) = v1555
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1116)), 4, 1))) = uint8(v1555)
	goto L364
L366:
	;
	v1547 = v1543 << (uint(int32(2)) % 32)
	if v1547 == int32(0) {
		goto L365
	} else {
		goto L367
	}
L367:
	;
	base.MemoryFill(m, v19+int32(2092), int32(0), v1547)
	goto L365
L368:
	;
	if v1120 != 0 {
		goto L376
	} else {
		goto L377
	}
L369:
	;
	v1563 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1114)), 0, 2))))
	if v1563 == int32(0) {
		goto L372
	} else {
		goto L373
	}
L370:
	;
	goto L371
L371:
	;
	goto L368
L372:
	;
	v1575 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1114)), 0, 2))) = uint16(v1575)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1114)), 8, 4))) = v1575
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1114)), 4, 1))) = uint8(v1575)
	goto L371
L373:
	;
	v1567 = v1563 << (uint(int32(2)) % 32)
	if v1567 == int32(0) {
		goto L372
	} else {
		goto L374
	}
L374:
	;
	base.MemoryFill(m, v19+int32(4152), int32(0), v1567)
	goto L372
L375:
	;
	v1668 = v1137 - int32(1)
	if v1668 != 0 {
		v1137 = v1668
		goto L251
	} else {
		goto L401
	}
L376:
	;
	v1585 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1120)), 2, 2))))
	v1587 = v1585 << (uint(int32(2)) % 32)
	v1588 = base.AtomicFence(m)
	v1590 = v19 + int32(6216)
	if v1590&int32(3) == int32(0) {
		v1633 = v1587
		v1634 = v1590
		goto L380
	} else {
		goto L381
	}
L377:
	;
	goto L378
L378:
	;
	goto L375
L379:
	;
	v1657 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1120)), 0, 2))) = uint16(v1657)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1120)), 8, 4))) = v1657
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1120)), 4, 1))) = uint8(v1657)
	goto L378
L380:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v1633) {
		goto L392
	} else {
		goto L393
	}
L381:
	;
	if v1585 == int32(0) {
		goto L379
	} else {
		goto L382
	}
L382:
	;
	v1597 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1120)), 8, 1))) = uint8(v1597)
	v1600 = v19 + int32(6217)
	if v1600&int32(3) == v1597 {
		goto L383
	} else {
		goto L384
	}
L383:
	;
	v1633 = v1587 - int32(1)
	v1634 = v1600
	goto L380
L384:
	;
	goto L385
L385:
	;
	v1607 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1120)), 9, 1))) = uint8(v1607)
	v1610 = v19 + int32(6218)
	if v1610&int32(3) == v1607 {
		goto L386
	} else {
		goto L387
	}
L386:
	;
	v1633 = v1587 - int32(2)
	v1634 = v1610
	goto L380
L387:
	;
	goto L388
L388:
	;
	v1617 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1120)), 10, 1))) = uint8(v1617)
	v1620 = v19 + int32(6219)
	if v1620&int32(3) == v1617 {
		goto L389
	} else {
		goto L390
	}
L389:
	;
	v1633 = v1587 - int32(3)
	v1634 = v1620
	goto L380
L390:
	;
	goto L391
L391:
	;
	v1627 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1120)), 11, 1))) = uint8(v1627)
	v1633 = v1587 - int32(4)
	v1634 = v19 + int32(6220)
	goto L380
L392:
	;
	v1638 = v1633 & int32(-4)
	if v1638 != 0 {
		goto L395
	} else {
		goto L396
	}
L393:
	;
	v1644 = v1633
	v1645 = v1634
	goto L394
L394:
	;
	if v1644 == int32(0) {
		goto L398
	} else {
		goto L399
	}
L395:
	;
	base.MemoryFill(m, v1634, int32(0), v1638)
	goto L397
L396:
	;
	goto L397
L397:
	;
	v1644 = v1633 & int32(3)
	v1645 = v1634 + v1638
	goto L394
L398:
	;
	v1653 = base.AtomicFence(m)
	goto L379
L399:
	;
	if v1644 == int32(0) {
		goto L398
	} else {
		goto L400
	}
L400:
	;
	base.MemoryFill(m, v1645, int32(0), v1644)
	goto L398
L401:
	;
	goto L252
L402:
	;
	m.G0 = v662 + int32(80)
	if v19 != 0 {
		goto L429
	} else {
		goto L430
	}
L403:
	;
	v1688 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 2, 2))))
	v1690 = v1688 << (uint(int32(2)) % 32)
	v1691 = base.AtomicFence(m)
	v1693 = v703 + int32(8)
	if v1693&int32(3) == int32(0) {
		v1736 = v1690
		v1737 = v1693
		goto L407
	} else {
		goto L408
	}
L404:
	;
	goto L405
L405:
	;
	goto L402
L406:
	;
	v1760 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 0, 2))) = uint16(v1760)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 8, 4))) = v1760
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 4, 1))) = uint8(v1760)
	goto L405
L407:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v1736) {
		goto L419
	} else {
		goto L420
	}
L408:
	;
	if v1688 == int32(0) {
		goto L406
	} else {
		goto L409
	}
L409:
	;
	v1700 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 8, 1))) = uint8(v1700)
	v1703 = v703 + int32(9)
	if v1703&int32(3) == v1700 {
		goto L410
	} else {
		goto L411
	}
L410:
	;
	v1736 = v1690 - int32(1)
	v1737 = v1703
	goto L407
L411:
	;
	goto L412
L412:
	;
	v1710 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 9, 1))) = uint8(v1710)
	v1713 = v703 + int32(10)
	if v1713&int32(3) == v1710 {
		goto L413
	} else {
		goto L414
	}
L413:
	;
	v1736 = v1690 - int32(2)
	v1737 = v1713
	goto L407
L414:
	;
	goto L415
L415:
	;
	v1720 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 10, 1))) = uint8(v1720)
	v1723 = v703 + int32(11)
	if v1723&int32(3) == v1720 {
		goto L416
	} else {
		goto L417
	}
L416:
	;
	v1736 = v1690 - int32(3)
	v1737 = v1723
	goto L407
L417:
	;
	goto L418
L418:
	;
	v1730 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 11, 1))) = uint8(v1730)
	v1736 = v1690 - int32(4)
	v1737 = v703 + int32(12)
	goto L407
L419:
	;
	v1741 = v1736 & int32(-4)
	if v1741 != 0 {
		goto L422
	} else {
		goto L423
	}
L420:
	;
	v1747 = v1736
	v1748 = v1737
	goto L421
L421:
	;
	if v1747 == int32(0) {
		goto L425
	} else {
		goto L426
	}
L422:
	;
	base.MemoryFill(m, v1737, int32(0), v1741)
	goto L424
L423:
	;
	goto L424
L424:
	;
	v1747 = v1736 & int32(3)
	v1748 = v1737 + v1741
	goto L421
L425:
	;
	v1756 = base.AtomicFence(m)
	goto L406
L426:
	;
	if v1747 == int32(0) {
		goto L425
	} else {
		goto L427
	}
L427:
	;
	base.MemoryFill(m, v1748, int32(0), v1747)
	goto L425
L428:
	;
	v1791 = v1669
	goto L40
L429:
	;
	F_sp_clear(m, v19+int32(24))
	mBase = m.M
	F_sp_clear(m, v19+int32(2084))
	mBase = m.M
	F_sp_clear(m, v19+int32(4144))
	mBase = m.M
	F_sp_forcezero(m, v19+int32(6208))
	mBase = m.M
	goto L431
L430:
	;
	goto L431
L431:
	;
	goto L428
L432:
	;
	v1822 = v19 + int32(8272)
	if v1822 != 0 {
		goto L440
	} else {
		goto L441
	}
L433:
	;
	v1802 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 2))))
	if v1802 == int32(0) {
		goto L436
	} else {
		goto L437
	}
L434:
	;
	goto L435
L435:
	;
	goto L432
L436:
	;
	v1814 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 2))) = uint16(v1814)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4))) = v1814
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 1))) = uint8(v1814)
	goto L435
L437:
	;
	v1806 = v1802 << (uint(int32(2)) % 32)
	if v1806 == int32(0) {
		goto L436
	} else {
		goto L438
	}
L438:
	;
	base.MemoryFill(m, v51+int32(8), int32(0), v1806)
	goto L436
L439:
	;
	v1900 = v1791
	goto L5
L440:
	;
	v1825 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1822)), 40, 1))))
	if v1825&int32(1) != 0 {
		goto L443
	} else {
		goto L444
	}
L441:
	;
	goto L442
L442:
	;
	goto L439
L443:
	;
	v1828 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1822)), 4, 4)))
	if v1828 != 0 {
		goto L446
	} else {
		goto L447
	}
L444:
	;
	v1835 = v1825
	goto L445
L445:
	;
	if v1835&int32(2) != 0 {
		goto L449
	} else {
		goto L450
	}
L446:
	;
	F_sp_clear(m, v1828)
	mBase = m.M
	v1830 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1822)), 40, 1))))
	v1831 = v1830
	goto L448
L447:
	;
	v1831 = v1825
	goto L448
L448:
	;
	v1833 = v1831 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1822)), 40, 1))) = uint8(v1833)
	v1835 = v1833
	goto L445
L449:
	;
	v1839 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1822)), 8, 4)))
	if v1839 != 0 {
		goto L452
	} else {
		goto L453
	}
L450:
	;
	v1846 = v1835
	goto L451
L451:
	;
	if v1846&int32(4) != 0 {
		goto L455
	} else {
		goto L456
	}
L452:
	;
	F_sp_clear(m, v1839)
	mBase = m.M
	v1841 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1822)), 40, 1))))
	v1842 = v1841
	goto L454
L453:
	;
	v1842 = v1835
	goto L454
L454:
	;
	v1844 = v1842 & int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1822)), 40, 1))) = uint8(v1844)
	v1846 = v1844
	goto L451
L455:
	;
	v1850 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1822)), 12, 4)))
	if v1850 != 0 {
		goto L458
	} else {
		goto L459
	}
L456:
	;
	v1857 = v1846
	goto L457
L457:
	;
	if v1857&int32(8) != 0 {
		goto L461
	} else {
		goto L462
	}
L458:
	;
	F_sp_clear(m, v1850)
	mBase = m.M
	v1852 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1822)), 40, 1))))
	v1853 = v1852
	goto L460
L459:
	;
	v1853 = v1846
	goto L460
L460:
	;
	v1855 = v1853 & int32(251)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1822)), 40, 1))) = uint8(v1855)
	v1857 = v1855
	goto L457
L461:
	;
	v1861 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1822)), 16, 4)))
	if v1861 != 0 {
		goto L464
	} else {
		goto L465
	}
L462:
	;
	v1868 = v1857
	goto L463
L463:
	;
	if v1868&int32(16) != 0 {
		goto L467
	} else {
		goto L468
	}
L464:
	;
	F_sp_clear(m, v1861)
	mBase = m.M
	v1863 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1822)), 40, 1))))
	v1864 = v1863
	goto L466
L465:
	;
	v1864 = v1857
	goto L466
L466:
	;
	v1866 = v1864 & int32(247)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1822)), 40, 1))) = uint8(v1866)
	v1868 = v1866
	goto L463
L467:
	;
	v1872 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1822)), 20, 4)))
	if v1872 != 0 {
		goto L470
	} else {
		goto L471
	}
L468:
	;
	v1879 = v1868
	goto L469
L469:
	;
	if v1879&int32(32) == int32(0) {
		goto L473
	} else {
		goto L474
	}
L470:
	;
	F_sp_clear(m, v1872)
	mBase = m.M
	v1874 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1822)), 40, 1))))
	v1875 = v1874
	goto L472
L471:
	;
	v1875 = v1868
	goto L472
L472:
	;
	v1877 = v1875 & int32(239)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1822)), 40, 1))) = uint8(v1877)
	v1879 = v1877
	goto L469
L473:
	;
	v1890 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1822)), 40, 1))) = uint8(v1890)
	goto L442
L474:
	;
	v1885 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1822)), 24, 4)))
	if v1885 == int32(0) {
		goto L473
	} else {
		goto L475
	}
L475:
	;
	F_sp_clear(m, v1885)
	mBase = m.M
	goto L473
}
