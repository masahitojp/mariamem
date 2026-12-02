package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z15check_host_nameP25st_mysql_const_lex_string(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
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
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v51 int32
	_ = v51
	var v60 int32
	_ = v60
	v2 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(32)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v10) <= base.Ui32(int32(255)) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v7 + int32(32)
	return v60
L2:
	;
	v60 = int32(1)
	goto L1
L3:
	;
	v32 = v10
	v34 = v9
	goto L11
L4:
	;
	if v10 == int32(0) {
		v60 = v2
		goto L1
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	v15 = m.G1
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(372))), 0, 4)))
	goto L8
L7:
	;
	goto L3
L8:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2516, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1876, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = int32(255)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v9
	F_my_error(m, int32(1470), int32(0), v7)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	return int32(0)
L10:
	;
	goto L2
L11:
	;
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))))
	if v36 != int32(64) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))) = int32(64)
	F_my_printf_error(m, int32(1105), int32(8894470), int32(0), v7+int32(16))
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L9
	} else {
		goto L17
	}
L13:
	;
	v39 = int32(1)
	v42 = v32 - v39
	if v42 != 0 {
		v32 = v42
		v34 = v34 + v39
		goto L11
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	goto L12
L16:
	;
	v60 = v2
	goto L1
L17:
	;
	goto L2
}
func F__Z15comp_ge_creatorb(m *base.Module, l0 int32) int32 {
	var v4 int32
	_ = v4
	if l0 != 0 {
		v4 = int32(18544968)
	} else {
		v4 = int32(18544972)
	}
	return v4
}
func F__Z15comp_gt_creatorb(m *base.Module, l0 int32) int32 {
	var v4 int32
	_ = v4
	if l0 != 0 {
		v4 = int32(18544976)
	} else {
		v4 = int32(18544964)
	}
	return v4
}
func F__Z15comp_ne_creatorb(m *base.Module, l0 int32) int32 {
	var v4 int32
	_ = v4
	if l0 != 0 {
		v4 = int32(18544956)
	} else {
		v4 = int32(18544960)
	}
	return v4
}
func F__Z15fsp_binlog_openPKc13pfs_os_file_tymjPh(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v66 int64
	_ = v66
	v12 = m.G0
	v14 = v12 - int32(32)
	m.G0 = v14
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737088, 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737092, 0, 4)))
	if l4 != int32(-1) {
		v43 = l3
		v46 = v19 << (uint(int32(1)) % 32)
		if base.Ui32(v43) < base.Ui32(v46) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v46
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v43
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8))) = l2
			F__Z17sql_print_warningPKcz(m, int32(8484117), v14)
			mBase = m.M
			v53 = m.ExcPending
			if v53 != 0 {
				return int32(0)
			} else {
				v54 = F__Z18os_file_close_funci(m, l1)
				mBase = m.M
				v55 = m.ExcPending
				if v55 != 0 {
					return int32(0)
				} else {
					m.G0 = v14 + int32(32)
					return base.B2i32(base.Ui32(v43) < base.Ui32(v46))
				}
			}
		} else {
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587424, 0, 4)))
			F__ZN20fsp_binlog_page_fifo17create_tablespaceEyjjPh(m, v57, l2, int32(base.Ui32(v43)>>(uint(v17)%32)), l4, l5)
			mBase = m.M
			v60 = m.ExcPending
			if v60 != 0 {
				return int32(0)
			} else {
				v61 = F__Z18os_file_close_funci(m, l1)
				mBase = m.M
				v62 = m.ExcPending
				if v62 != 0 {
					return int32(0)
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587344, 0, 8))) = l2
					v66 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587352, 0, 8)))
					if base.B2i32(v66 != int64(-1))&base.B2i32(base.Ui64(l2) <= base.Ui64(v66)) != 0 {
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587352, 0, 8))) = l2
					}
					m.G0 = v14 + int32(32)
					return base.B2i32(base.Ui32(v43) < base.Ui32(v46))
				}
			}
		}
	} else {
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612232, 0, 4)))
		v24 = v23 << (uint(v17) % 32)
		if base.Ui32(v24) <= base.Ui32(l3) {
			v43 = l3
			v46 = v19 << (uint(int32(1)) % 32)
			if base.Ui32(v43) < base.Ui32(v46) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v46
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v43
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8))) = l2
				F__Z17sql_print_warningPKcz(m, int32(8484117), v14)
				mBase = m.M
				v53 = m.ExcPending
				if v53 != 0 {
					return int32(0)
				} else {
					v54 = F__Z18os_file_close_funci(m, l1)
					mBase = m.M
					v55 = m.ExcPending
					if v55 != 0 {
						return int32(0)
					} else {
						m.G0 = v14 + int32(32)
						return base.B2i32(base.Ui32(v43) < base.Ui32(v46))
					}
				}
			} else {
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587424, 0, 4)))
				F__ZN20fsp_binlog_page_fifo17create_tablespaceEyjjPh(m, v57, l2, int32(base.Ui32(v43)>>(uint(v17)%32)), l4, l5)
				mBase = m.M
				v60 = m.ExcPending
				if v60 != 0 {
					return int32(0)
				} else {
					v61 = F__Z18os_file_close_funci(m, l1)
					mBase = m.M
					v62 = m.ExcPending
					if v62 != 0 {
						return int32(0)
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587344, 0, 8))) = l2
						v66 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587352, 0, 8)))
						if base.B2i32(v66 != int64(-1))&base.B2i32(base.Ui64(l2) <= base.Ui64(v66)) != 0 {
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587352, 0, 8))) = l2
						}
						m.G0 = v14 + int32(32)
						return base.B2i32(base.Ui32(v43) < base.Ui32(v46))
					}
				}
			}
		} else {
			v28 = F__Z16os_file_set_sizePKciyb(m, l0, l1, base.I64_extend_i32_u(v24), int32(0))
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return int32(0)
			} else {
				if v28 != 0 {
					v43 = v24
					v46 = v19 << (uint(int32(1)) % 32)
					if base.Ui32(v43) < base.Ui32(v46) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v46
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v43
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8))) = l2
						F__Z17sql_print_warningPKcz(m, int32(8484117), v14)
						mBase = m.M
						v53 = m.ExcPending
						if v53 != 0 {
							return int32(0)
						} else {
							v54 = F__Z18os_file_close_funci(m, l1)
							mBase = m.M
							v55 = m.ExcPending
							if v55 != 0 {
								return int32(0)
							} else {
								m.G0 = v14 + int32(32)
								return base.B2i32(base.Ui32(v43) < base.Ui32(v46))
							}
						}
					} else {
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587424, 0, 4)))
						F__ZN20fsp_binlog_page_fifo17create_tablespaceEyjjPh(m, v57, l2, int32(base.Ui32(v43)>>(uint(v17)%32)), l4, l5)
						mBase = m.M
						v60 = m.ExcPending
						if v60 != 0 {
							return int32(0)
						} else {
							v61 = F__Z18os_file_close_funci(m, l1)
							mBase = m.M
							v62 = m.ExcPending
							if v62 != 0 {
								return int32(0)
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587344, 0, 8))) = l2
								v66 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587352, 0, 8)))
								if base.B2i32(v66 != int64(-1))&base.B2i32(base.Ui64(l2) <= base.Ui64(v66)) != 0 {
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587352, 0, 8))) = l2
								}
								m.G0 = v14 + int32(32)
								return base.B2i32(base.Ui32(v43) < base.Ui32(v46))
							}
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = l0
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = l3
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = v24
					v35 = m.G1
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4))) = v36
					F__Z17sql_print_warningPKcz(m, int32(8882468), v14+int32(16))
					mBase = m.M
					v42 = m.ExcPending
					if v42 != 0 {
						return int32(0)
					} else {
						v43 = l3
						v46 = v19 << (uint(int32(1)) % 32)
						if base.Ui32(v43) < base.Ui32(v46) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v46
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v43
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8))) = l2
							F__Z17sql_print_warningPKcz(m, int32(8484117), v14)
							mBase = m.M
							v53 = m.ExcPending
							if v53 != 0 {
								return int32(0)
							} else {
								v54 = F__Z18os_file_close_funci(m, l1)
								mBase = m.M
								v55 = m.ExcPending
								if v55 != 0 {
									return int32(0)
								} else {
									m.G0 = v14 + int32(32)
									return base.B2i32(base.Ui32(v43) < base.Ui32(v46))
								}
							}
						} else {
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587424, 0, 4)))
							F__ZN20fsp_binlog_page_fifo17create_tablespaceEyjjPh(m, v57, l2, int32(base.Ui32(v43)>>(uint(v17)%32)), l4, l5)
							mBase = m.M
							v60 = m.ExcPending
							if v60 != 0 {
								return int32(0)
							} else {
								v61 = F__Z18os_file_close_funci(m, l1)
								mBase = m.M
								v62 = m.ExcPending
								if v62 != 0 {
									return int32(0)
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587344, 0, 8))) = l2
									v66 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587352, 0, 8)))
									if base.B2i32(v66 != int64(-1))&base.B2i32(base.Ui64(l2) <= base.Ui64(v66)) != 0 {
									} else {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587352, 0, 8))) = l2
									}
									m.G0 = v14 + int32(32)
									return base.B2i32(base.Ui32(v43) < base.Ui32(v46))
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__Z15gcalc_add_coordPjiPKjS1_(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v28 int32
	_ = v28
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
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v143 int32
	_ = v143
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v229 int32
	_ = v229
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	v4 = int32(0)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v4 <= v12^v13 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v19 = int32(16)
	v28 = l1 + v19
	v30 = l2 + v19
	v31 = l0 + v19
	v32 = v4
	v33 = int32(4)
	v34 = int32(5)
	goto L4
L2:
	;
	goto L3
L3:
	;
	v94 = int32(2147483647)
	v95 = v13 & v94
	v97 = v12 & v94
	if v95 == v97 {
		goto L18
	} else {
		goto L19
	}
L4:
	;
	v36 = int32(4)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+v36)), 0, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+v36)), 0, 4)))
	v45 = v40 + (v43 + v32)
	v49 = base.B2i32(base.Ui32(int32(999999999)) < base.Ui32(v45))
	if base.Ui32(int32(999999999)) < base.Ui32(v45) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v73 = v69 << (uint(int32(2)) % 32)
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v73)), 0, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v73)), 0, 4)))
	v80 = v76 + (v78 + v59)
	v84 = base.B2i32(base.Ui32(int32(999999999)) < base.Ui32(v80))
	if base.Ui32(int32(999999999)) < base.Ui32(v80) {
		goto L13
	} else {
		goto L14
	}
L6:
	;
	v50 = v45 - int32(1000000000)
	goto L8
L7:
	;
	v50 = v45
	goto L8
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+v36)), 0, 4))) = v50
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v55 = v52 + (v53 + v49)
	v59 = base.B2i32(base.Ui32(int32(999999999)) < base.Ui32(v55))
	if base.Ui32(int32(999999999)) < base.Ui32(v55) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v60 = v55 - int32(1000000000)
	goto L11
L10:
	;
	v60 = v55
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = v60
	v62 = int32(8)
	v68 = int32(2)
	v69 = v34 - v68
	v71 = v33 - v68
	if v71 != 0 {
		v28 = v28 - v62
		v30 = v30 - v62
		v31 = v31 - v62
		v32 = v59
		v33 = v71
		v34 = v69
		goto L4
	} else {
		goto L12
	}
L12:
	;
	goto L5
L13:
	;
	v85 = v80 - int32(1000000000)
	goto L15
L14:
	;
	v85 = v80
	goto L15
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v73)), 0, 4))) = v85
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v87 + v84 + v89&int32(2147483647)
	return
L16:
	;
	v229 = int32(16)
	v238 = l2 + v229
	v239 = int32(0)
	v240 = l1 + v229
	v241 = l0 + v229
	v242 = int32(5)
	v244 = int32(4)
	goto L41
L17:
	;
	v143 = int32(16)
	v152 = l1 + v143
	v153 = int32(0)
	v154 = l2 + v143
	v155 = l0 + v143
	v156 = int32(5)
	v158 = int32(4)
	goto L29
L18:
	;
	v99 = int32(4)
	v107 = l1 + v99
	v109 = l2 + v99
	v110 = int32(5)
	goto L21
L19:
	;
	goto L20
L20:
	;
	if base.Ui32(v97) < base.Ui32(v95) {
		goto L16
	} else {
		goto L28
	}
L21:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
	if v115 != v116 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	base.MemoryFill(m, l0, int32(0), int32(24))
	return
L23:
	;
	if base.Ui32(v115) <= base.Ui32(v116) {
		goto L17
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	v119 = int32(4)
	v124 = v110 - int32(1)
	if v124 != 0 {
		v107 = v107 + v119
		v109 = v109 + v119
		v110 = v124
		goto L21
	} else {
		goto L27
	}
L26:
	;
	goto L16
L27:
	;
	goto L22
L28:
	;
	goto L17
L29:
	;
	v160 = int32(4)
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+v160)), 0, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152+v160)), 0, 4)))
	v168 = v167 + v153
	v169 = v164 - v168
	v172 = base.B2i32(base.Ui32(v164) < base.Ui32(v168))
	if base.Ui32(v164) < base.Ui32(v168) {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v195 = v191 << (uint(int32(2)) % 32)
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v195)), 0, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v195)), 0, 4)))
	v201 = v200 + v181
	v202 = v198 - v201
	v205 = base.B2i32(base.Ui32(v198) < base.Ui32(v201))
	if base.Ui32(v198) < base.Ui32(v201) {
		goto L38
	} else {
		goto L39
	}
L31:
	;
	v173 = v169 + int32(1000000000)
	goto L33
L32:
	;
	v173 = v169
	goto L33
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155+v160)), 0, 4))) = v173
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
	v177 = v176 + v172
	v178 = v175 - v177
	v181 = base.B2i32(base.Ui32(v175) < base.Ui32(v177))
	if base.Ui32(v175) < base.Ui32(v177) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v182 = v178 + int32(1000000000)
	goto L36
L35:
	;
	v182 = v178
	goto L36
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = v182
	v184 = int32(8)
	v190 = int32(2)
	v191 = v156 - v190
	v193 = v158 - v190
	if v193 != 0 {
		v152 = v152 - v184
		v153 = v181
		v154 = v154 - v184
		v155 = v155 - v184
		v156 = v191
		v158 = v193
		goto L29
	} else {
		goto L37
	}
L37:
	;
	goto L30
L38:
	;
	v206 = v202 + int32(1000000000)
	goto L40
L39:
	;
	v206 = v202
	goto L40
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v195)), 0, 4))) = v206
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v208 - v205 - v210&int32(2147483647)
	return
L41:
	;
	v246 = int32(4)
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240+v246)), 0, 4)))
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238+v246)), 0, 4)))
	v254 = v253 + v239
	v255 = v250 - v254
	v258 = base.B2i32(base.Ui32(v250) < base.Ui32(v254))
	if base.Ui32(v250) < base.Ui32(v254) {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	v281 = v277 << (uint(int32(2)) % 32)
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v281)), 0, 4)))
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v281)), 0, 4)))
	v287 = v286 + v267
	v288 = v284 - v287
	v291 = base.B2i32(base.Ui32(v284) < base.Ui32(v287))
	if base.Ui32(v284) < base.Ui32(v287) {
		goto L50
	} else {
		goto L51
	}
L43:
	;
	v259 = v255 + int32(1000000000)
	goto L45
L44:
	;
	v259 = v255
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v246)), 0, 4))) = v259
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 4)))
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
	v263 = v262 + v258
	v264 = v261 - v263
	v267 = base.B2i32(base.Ui32(v261) < base.Ui32(v263))
	if base.Ui32(v261) < base.Ui32(v263) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v268 = v264 + int32(1000000000)
	goto L48
L47:
	;
	v268 = v264
	goto L48
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 4))) = v268
	v270 = int32(8)
	v276 = int32(2)
	v277 = v242 - v276
	v279 = v244 - v276
	if v279 != 0 {
		v238 = v238 - v270
		v239 = v267
		v240 = v240 - v270
		v241 = v241 - v270
		v242 = v277
		v244 = v279
		goto L41
	} else {
		goto L49
	}
L49:
	;
	goto L42
L50:
	;
	v292 = v288 + int32(1000000000)
	goto L52
L51:
	;
	v292 = v288
	goto L52
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v281)), 0, 4))) = v292
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v294 - v291 - v296&int32(2147483647)
	return
}
func F__Z15my_error_innodb7dberr_tPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v148 int32
	_ = v148
	var v157 int32
	_ = v157
	var v164 int32
	_ = v164
	v5 = m.G0
	v7 = v5 - int32(144)
	m.G0 = v7
	if l0 <= int32(31) {
		switch l0 - int32(10) {
		case 0:
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 4))) = l1
			F_my_error(m, int32(1020), int32(0), v7+int32(32))
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				return
			} else {
				m.G0 = v7 + int32(144)
				return
			}
		default:
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(8797228)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = l0
			F_my_error(m, int32(1030), int32(0), v7)
			mBase = m.M
			v157 = m.ExcPending
			if v157 != 0 {
				return
			} else {
				m.G0 = v7 + int32(144)
				return
			}
		case 2:
			v40 = int32(0)
			F_my_error(m, int32(1317), v40, v40)
			mBase = m.M
			v43 = m.ExcPending
			if v43 != 0 {
				return
			} else {
				m.G0 = v7 + int32(144)
				return
			}
		case 3:
			v45 = int32(0)
			F_my_error(m, int32(1041), v45, v45)
			mBase = m.M
			v48 = m.ExcPending
			if v48 != 0 {
				return
			} else {
				m.G0 = v7 + int32(144)
				return
			}
		case 4:
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 48, 4))) = l1
			F_my_error(m, int32(1114), int32(0), v7+int32(48))
			mBase = m.M
			v55 = m.ExcPending
			if v55 != 0 {
				return
			} else {
				m.G0 = v7 + int32(144)
				return
			}
		case 6:
			v23 = int32(0)
			F_my_error(m, int32(1213), v23, v23)
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return
			} else {
				m.G0 = v7 + int32(144)
				return
			}
		case 8:
			v18 = int32(0)
			F_my_error(m, int32(1412), v18, v18)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return
			} else {
				m.G0 = v7 + int32(144)
				return
			}
		}
	} else {
		switch l0 - int32(32) {
		case 0:
			v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
			v114 = l2 & int32(1)
			if v114 != 0 {
				v115 = int32(-132)
			} else {
				v115 = int32(-137)
			}
			v118 = int32(base.Ui32(v110+v115) >> (uint(int32(1)) % 32))
			if base.Ui32(v118) < base.Ui32(v114+int32(16383)) {
				v124 = v118
			} else {
				v124 = v114 | int32(16382)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 112, 4))) = v124
			F_my_error(m, int32(1118), int32(0), v7+int32(112))
			mBase = m.M
			v131 = m.ExcPending
			if v131 != 0 {
				return
			} else {
				m.G0 = v7 + int32(144)
				return
			}
		case 1:
			v35 = int32(0)
			F_my_error(m, int32(1205), v35, v35)
			mBase = m.M
			v38 = m.ExcPending
			if v38 != 0 {
				return
			} else {
				m.G0 = v7 + int32(144)
				return
			}
		case 2, 3, 4, 6, 8, 9, 11, 13, 15, 16, 17, 18, 20:
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(8797228)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = l0
			F_my_error(m, int32(1030), int32(0), v7)
			mBase = m.M
			v157 = m.ExcPending
			if v157 != 0 {
				return
			} else {
				m.G0 = v7 + int32(144)
				return
			}
		case 5:
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 80, 4))) = l1
			F_my_error(m, int32(1034), int32(0), v7+int32(80))
			mBase = m.M
			v94 = m.ExcPending
			if v94 != 0 {
				return
			} else {
				m.G0 = v7 + int32(144)
				return
			}
		case 7:
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 128, 4))) = l1
			F_my_error(m, int32(1813), int32(0), v7+int32(128))
			mBase = m.M
			v148 = m.ExcPending
			if v148 != 0 {
				return
			} else {
				m.G0 = v7 + int32(144)
				return
			}
		case 10:
			v79 = int32(0)
			F_my_error(m, int32(1206), v79, v79)
			mBase = m.M
			v82 = m.ExcPending
			if v82 != 0 {
				return
			} else {
				m.G0 = v7 + int32(144)
				return
			}
		case 12:
			v74 = int32(0)
			F_my_error(m, int32(1637), v74, v74)
			mBase = m.M
			v77 = m.ExcPending
			if v77 != 0 {
				return
			} else {
				m.G0 = v7 + int32(144)
				return
			}
		case 14:
			v133 = int32(0)
			F_my_error(m, int32(1138), v133, v133)
			mBase = m.M
			v136 = m.ExcPending
			if v136 != 0 {
				return
			} else {
				m.G0 = v7 + int32(144)
				return
			}
		case 19:
			if l2&int32(32) != 0 {
				v65 = int32(3072)
			} else {
				v65 = int32(767)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 64, 4))) = v65
			F_my_error(m, int32(1709), int32(0), v7-int32(-64))
			mBase = m.M
			v72 = m.ExcPending
			if v72 != 0 {
				return
			} else {
				m.G0 = v7 + int32(144)
				return
			}
		case 21:
			v84 = int32(0)
			F_my_error(m, int32(1713), v84, v84)
			mBase = m.M
			v87 = m.ExcPending
			if v87 != 0 {
				return
			} else {
				m.G0 = v7 + int32(144)
				return
			}
		default:
			switch l0 - int32(59) {
			case 0:
				v57 = int32(0)
				F_my_error(m, int32(1878), v57, v57)
				mBase = m.M
				v60 = m.ExcPending
				if v60 != 0 {
					return
				} else {
					m.G0 = v7 + int32(144)
					return
				}
			case 1:
				v138 = int32(0)
				F_my_error(m, int32(1416), v138, v138)
				mBase = m.M
				v141 = m.ExcPending
				if v141 != 0 {
					return
				} else {
					m.G0 = v7 + int32(144)
					return
				}
			case 2, 3:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(8797228)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = l0
				F_my_error(m, int32(1030), int32(0), v7)
				mBase = m.M
				v157 = m.ExcPending
				if v157 != 0 {
					return
				} else {
					m.G0 = v7 + int32(144)
					return
				}
			case 4:
				v96 = F__Z9ut_strerr7dberr_t(m, int32(63))
				mBase = m.M
				v97 = m.ExcPending
				if v97 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 104, 4))) = int32(8797228)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 100, 4))) = v96
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 96, 4))) = int32(63)
					F_my_error(m, int32(1296), int32(0), v7+int32(96))
					mBase = m.M
					v108 = m.ExcPending
					if v108 != 0 {
						return
					} else {
						m.G0 = v7 + int32(144)
						return
					}
				}
			default:
				if l0 == int32(1500) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))) = l1
					F_my_error(m, int32(1032), int32(0), v7+int32(16))
					mBase = m.M
					v164 = m.ExcPending
					if v164 != 0 {
						return
					} else {
						m.G0 = v7 + int32(144)
						return
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(8797228)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = l0
					F_my_error(m, int32(1030), int32(0), v7)
					mBase = m.M
					v157 = m.ExcPending
					if v157 != 0 {
						return
					} else {
						m.G0 = v7 + int32(144)
						return
					}
				}
			}
		}
	}
}
func F__Z15myisammrg_panicP10handlerton17ha_panic_function(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	v3 = int32(0)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748316, 0, 4)))
	if v8 == v3 {
		v63 = v3
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v70
L2:
	;
	v70 = v63
	goto L1
L3:
	;
	if l1 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	if l1 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L5:
	;
	v13 = v8
	v14 = v3
	goto L8
L6:
	;
	goto L7
L7:
	;
	v34 = v8
	goto L17
L8:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	v20 = F_myrg_close(m, v19)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748316, 0, 4)))
	v42 = v29
	v46 = base.B2i32(v31 != int32(0))
	goto L4
L10:
	;
	return int32(0)
L11:
	;
	if v20 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v24 = m.G1
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(368))), 0, 4)))
	goto L15
L13:
	;
	v29 = v14
	goto L14
L14:
	;
	if v18 != 0 {
		v13 = v18
		v14 = v29
		goto L8
	} else {
		goto L16
	}
L15:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	v29 = v28
	goto L14
L16:
	;
	goto L9
L17:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
	if v39 != 0 {
		v34 = v39
		goto L17
	} else {
		goto L19
	}
L18:
	;
	v42 = v3
	v46 = int32(1)
	goto L4
L19:
	;
	goto L18
L20:
	;
	if v42 == int32(0) {
		v63 = v3
		goto L2
	} else {
		goto L24
	}
L21:
	;
	if v46 == int32(0) {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v51 = F_mi_panic(m, l1)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L10
	} else {
		goto L23
	}
L23:
	;
	v70 = v51
	goto L1
L24:
	;
	v55 = m.G1
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+int32(368))), 0, 4)))
	goto L25
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4))) = v42
	v63 = v42
	goto L2
}
func F__Z15optimize_keyuseP4JOINP16st_dynamic_array(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v24 int64
	_ = v24
	var v28 int64
	_ = v28
	var v29 int64
	_ = v29
	var v32 int64
	_ = v32
	var v34 int64
	_ = v34
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v55 int64
	_ = v55
	var v56 int32
	_ = v56
	var v57 int64
	_ = v57
	var v60 int64
	_ = v60
	var v69 int32
	_ = v69
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v9 != 0 {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v15 = v10
		for {
			v23 = v15 + int32(32)
			v24 = int64(-1)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 8))) = v24
			v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(8))), 0, 8)))
			v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
			v32 = v28 & (v29 ^ v24)
			v34 = v32 & int64(-4611686018427387905)
			if v34 == int64(0) {
			} else {
				if base.I32_popcnt(base.I32_wrap_i64(int64(base.Ui64(v34)>>(uint(int64(32))%64))))+base.I32_popcnt(base.I32_wrap_i64(v32)) != int32(1) {
				} else {
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+base.I32_wrap_i64(base.I64_ctz(v34))<<(uint(int32(2))%32))), 0, 4)))
					if v52 == int32(0) {
					} else {
						v55 = int64(100)
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4)))
						v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 192, 8)))
						if base.Ui64(v57) <= base.Ui64(v55) {
							v60 = v55
						} else {
							v60 = v57
						}
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 8))) = v60
					}
				}
			}
			if v28 == int64(4611686018427387904) {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 8))) = int64(1)
			} else {
			}
			v69 = v15 + int32(56)
			if base.Ui32(v69) < base.Ui32(v10+v9*int32(56)) {
				v15 = v69
				continue
			} else {
				break
			}
			break
		}
	} else {
	}
	return
}
func F__Z15print_admin_msgP3THDjbPKcR6StringPK25st_mysql_const_lex_stringS2_z(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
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
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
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
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v151 int32
	_ = v151
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	v12 = m.G0
	v14 = v12 - int32(448)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1212, 4)))
	v18 = F_my_malloc(m, l1, int32(0))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int32(0)
	} else {
		if v18 == int32(0) {
			v167 = int32(1)
			m.G0 = v14 + int32(448)
			return v167
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 444, 4))) = l7
			v27 = F_my_vsnprintf(m, v18, l1, l6, l7)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return int32(0)
			} else {
				v30 = l1 - int32(1)
				if base.Ui32(v30) <= base.Ui32(v27) {
					v161 = int32(1)
					F_my_free(m, v18)
					mBase = m.M
					v163 = m.ExcPending
					if v163 != 0 {
						return int32(0)
					} else {
						v167 = v161
						m.G0 = v14 + int32(448)
						return v167
					}
				} else {
					v33 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+v18)), 0, 1))) = uint8(v33)
					v36 = l4 + int32(4)
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
					if v38 != 0 {
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4)))
						if base.Ui32(v37) < base.Ui32(v39) {
							v46 = v38
							v48 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v46)), 0, 1))) = uint8(v48)
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
							v52 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4))) = v52
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4))) = v51
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4))) = int32(8861934)
							v59 = v14 + int32(48)
							v64 = m.G0
							v66 = v64 - int32(16)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 12, 4))) = v14 + int32(32)
							if l3 != 0 {
								v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 12, 4)))
								v69 = v59
								v70 = l3
								v71 = v68
								for {
									v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))) = uint8(v74)
									if v74 != 0 {
										v76 = int32(1)
										v69 = v69 + v76
										v70 = v70 + v76
										continue
									} else {
									}
									v81 = v71 + int32(4)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 12, 4))) = v81
									v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
									if v83 != 0 {
										v70 = v83
										v71 = v81
										continue
									} else {
										break
									}
									break
								}
								v84 = v69
							} else {
								v84 = v59
							}
							v89 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 1))) = uint8(v89)
							v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
							v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 56, 4)))
							m.T0[v92].(func(*base.Module, int32))(m, v16)
							mBase = m.M
							v94 = m.ExcPending
							if v94 != 0 {
								return int32(0)
							} else {
								v96 = v14 + int32(48)
								v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
								v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4)))
								v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 2488, 4)))
								v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
								v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 84, 4)))
								v106 = m.T0[v105].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v16, v96, v84-v96, v101, v103)
								mBase = m.M
								v107 = m.ExcPending
								if v107 != 0 {
									return int32(0)
								} else {
									v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
									v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
									v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
									v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4)))
									v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 2488, 4)))
									v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
									v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 84, 4)))
									v116 = m.T0[v115].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v16, v108, v109, v111, v113)
									mBase = m.M
									v117 = m.ExcPending
									if v117 != 0 {
										return int32(0)
									} else {
										v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16784384, 0, 4)))
										if l2 != 0 {
											v121 = v119
										} else {
											v121 = int32(8603522)
										}
										v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16784388, 0, 4)))
										if l2 != 0 {
											v125 = v123
										} else {
											v125 = int32(7)
										}
										v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
										v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4)))
										v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 2488, 4)))
										v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
										v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 84, 4)))
										v132 = m.T0[v131].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v16, v121, v125, v127, v129)
										mBase = m.M
										v133 = m.ExcPending
										if v133 != 0 {
											return int32(0)
										} else {
											v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
											v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4)))
											v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 2488, 4)))
											v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
											v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 84, 4)))
											v140 = m.T0[v139].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v16, v18, v27, v135, v137)
											mBase = m.M
											v141 = m.ExcPending
											if v141 != 0 {
												return int32(0)
											} else {
												v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
												v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 40, 4)))
												v144 = m.T0[v143].(func(*base.Module, int32) int32)(m, v16)
												mBase = m.M
												v145 = m.ExcPending
												if v145 != 0 {
													return int32(0)
												} else {
													if v144 == int32(0) {
														v161 = v52
														F_my_free(m, v18)
														mBase = m.M
														v163 = m.ExcPending
														if v163 != 0 {
															return int32(0)
														} else {
															v167 = v161
															m.G0 = v14 + int32(448)
															return v167
														}
													} else {
														if l2 != 0 {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v18
															F__Z15sql_print_errorPKcz(m, int32(8516815), v14)
															mBase = m.M
															v151 = m.ExcPending
															if v151 != 0 {
																return int32(0)
															} else {
																v161 = int32(1)
																F_my_free(m, v18)
																mBase = m.M
																v163 = m.ExcPending
																if v163 != 0 {
																	return int32(0)
																} else {
																	v167 = v161
																	m.G0 = v14 + int32(448)
																	return v167
																}
															}
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v18
															F__Z17sql_print_warningPKcz(m, int32(8516815), v14+int32(16))
															mBase = m.M
															v157 = m.ExcPending
															if v157 != 0 {
																return int32(0)
															} else {
																v161 = int32(1)
																F_my_free(m, v18)
																mBase = m.M
																v163 = m.ExcPending
																if v163 != 0 {
																	return int32(0)
																} else {
																	v167 = v161
																	m.G0 = v14 + int32(448)
																	return v167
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
						} else {
							v43 = F__ZN13Binary_string11realloc_rawEm(m, v36, v37+int32(1))
							mBase = m.M
							v44 = m.ExcPending
							if v44 != 0 {
								return int32(0)
							} else {
								if v43 != 0 {
								} else {
									v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
									v46 = v45
									v48 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v46)), 0, 1))) = uint8(v48)
								}
								v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
								v52 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4))) = v52
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4))) = v51
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4))) = int32(8861934)
								v59 = v14 + int32(48)
								v64 = m.G0
								v66 = v64 - int32(16)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 12, 4))) = v14 + int32(32)
								if l3 != 0 {
									v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 12, 4)))
									v69 = v59
									v70 = l3
									v71 = v68
									for {
										v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))) = uint8(v74)
										if v74 != 0 {
											v76 = int32(1)
											v69 = v69 + v76
											v70 = v70 + v76
											continue
										} else {
										}
										v81 = v71 + int32(4)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 12, 4))) = v81
										v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
										if v83 != 0 {
											v70 = v83
											v71 = v81
											continue
										} else {
											break
										}
										break
									}
									v84 = v69
								} else {
									v84 = v59
								}
								v89 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 1))) = uint8(v89)
								v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
								v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 56, 4)))
								m.T0[v92].(func(*base.Module, int32))(m, v16)
								mBase = m.M
								v94 = m.ExcPending
								if v94 != 0 {
									return int32(0)
								} else {
									v96 = v14 + int32(48)
									v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
									v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4)))
									v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 2488, 4)))
									v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
									v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 84, 4)))
									v106 = m.T0[v105].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v16, v96, v84-v96, v101, v103)
									mBase = m.M
									v107 = m.ExcPending
									if v107 != 0 {
										return int32(0)
									} else {
										v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
										v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
										v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
										v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4)))
										v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 2488, 4)))
										v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
										v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 84, 4)))
										v116 = m.T0[v115].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v16, v108, v109, v111, v113)
										mBase = m.M
										v117 = m.ExcPending
										if v117 != 0 {
											return int32(0)
										} else {
											v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16784384, 0, 4)))
											if l2 != 0 {
												v121 = v119
											} else {
												v121 = int32(8603522)
											}
											v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16784388, 0, 4)))
											if l2 != 0 {
												v125 = v123
											} else {
												v125 = int32(7)
											}
											v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
											v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4)))
											v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 2488, 4)))
											v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
											v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 84, 4)))
											v132 = m.T0[v131].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v16, v121, v125, v127, v129)
											mBase = m.M
											v133 = m.ExcPending
											if v133 != 0 {
												return int32(0)
											} else {
												v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
												v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4)))
												v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 2488, 4)))
												v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
												v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 84, 4)))
												v140 = m.T0[v139].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v16, v18, v27, v135, v137)
												mBase = m.M
												v141 = m.ExcPending
												if v141 != 0 {
													return int32(0)
												} else {
													v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
													v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 40, 4)))
													v144 = m.T0[v143].(func(*base.Module, int32) int32)(m, v16)
													mBase = m.M
													v145 = m.ExcPending
													if v145 != 0 {
														return int32(0)
													} else {
														if v144 == int32(0) {
															v161 = v52
															F_my_free(m, v18)
															mBase = m.M
															v163 = m.ExcPending
															if v163 != 0 {
																return int32(0)
															} else {
																v167 = v161
																m.G0 = v14 + int32(448)
																return v167
															}
														} else {
															if l2 != 0 {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v18
																F__Z15sql_print_errorPKcz(m, int32(8516815), v14)
																mBase = m.M
																v151 = m.ExcPending
																if v151 != 0 {
																	return int32(0)
																} else {
																	v161 = int32(1)
																	F_my_free(m, v18)
																	mBase = m.M
																	v163 = m.ExcPending
																	if v163 != 0 {
																		return int32(0)
																	} else {
																		v167 = v161
																		m.G0 = v14 + int32(448)
																		return v167
																	}
																}
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v18
																F__Z17sql_print_warningPKcz(m, int32(8516815), v14+int32(16))
																mBase = m.M
																v157 = m.ExcPending
																if v157 != 0 {
																	return int32(0)
																} else {
																	v161 = int32(1)
																	F_my_free(m, v18)
																	mBase = m.M
																	v163 = m.ExcPending
																	if v163 != 0 {
																		return int32(0)
																	} else {
																		v167 = v161
																		m.G0 = v14 + int32(448)
																		return v167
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
					} else {
						v43 = F__ZN13Binary_string11realloc_rawEm(m, v36, v37+int32(1))
						mBase = m.M
						v44 = m.ExcPending
						if v44 != 0 {
							return int32(0)
						} else {
							if v43 != 0 {
							} else {
								v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
								v46 = v45
								v48 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v46)), 0, 1))) = uint8(v48)
							}
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
							v52 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4))) = v52
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4))) = v51
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4))) = int32(8861934)
							v59 = v14 + int32(48)
							v64 = m.G0
							v66 = v64 - int32(16)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 12, 4))) = v14 + int32(32)
							if l3 != 0 {
								v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 12, 4)))
								v69 = v59
								v70 = l3
								v71 = v68
								for {
									v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))) = uint8(v74)
									if v74 != 0 {
										v76 = int32(1)
										v69 = v69 + v76
										v70 = v70 + v76
										continue
									} else {
									}
									v81 = v71 + int32(4)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 12, 4))) = v81
									v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
									if v83 != 0 {
										v70 = v83
										v71 = v81
										continue
									} else {
										break
									}
									break
								}
								v84 = v69
							} else {
								v84 = v59
							}
							v89 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 1))) = uint8(v89)
							v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
							v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 56, 4)))
							m.T0[v92].(func(*base.Module, int32))(m, v16)
							mBase = m.M
							v94 = m.ExcPending
							if v94 != 0 {
								return int32(0)
							} else {
								v96 = v14 + int32(48)
								v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
								v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4)))
								v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 2488, 4)))
								v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
								v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 84, 4)))
								v106 = m.T0[v105].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v16, v96, v84-v96, v101, v103)
								mBase = m.M
								v107 = m.ExcPending
								if v107 != 0 {
									return int32(0)
								} else {
									v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
									v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
									v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
									v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4)))
									v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 2488, 4)))
									v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
									v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 84, 4)))
									v116 = m.T0[v115].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v16, v108, v109, v111, v113)
									mBase = m.M
									v117 = m.ExcPending
									if v117 != 0 {
										return int32(0)
									} else {
										v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16784384, 0, 4)))
										if l2 != 0 {
											v121 = v119
										} else {
											v121 = int32(8603522)
										}
										v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16784388, 0, 4)))
										if l2 != 0 {
											v125 = v123
										} else {
											v125 = int32(7)
										}
										v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
										v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4)))
										v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 2488, 4)))
										v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
										v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 84, 4)))
										v132 = m.T0[v131].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v16, v121, v125, v127, v129)
										mBase = m.M
										v133 = m.ExcPending
										if v133 != 0 {
											return int32(0)
										} else {
											v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
											v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4)))
											v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 2488, 4)))
											v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
											v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 84, 4)))
											v140 = m.T0[v139].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v16, v18, v27, v135, v137)
											mBase = m.M
											v141 = m.ExcPending
											if v141 != 0 {
												return int32(0)
											} else {
												v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
												v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 40, 4)))
												v144 = m.T0[v143].(func(*base.Module, int32) int32)(m, v16)
												mBase = m.M
												v145 = m.ExcPending
												if v145 != 0 {
													return int32(0)
												} else {
													if v144 == int32(0) {
														v161 = v52
														F_my_free(m, v18)
														mBase = m.M
														v163 = m.ExcPending
														if v163 != 0 {
															return int32(0)
														} else {
															v167 = v161
															m.G0 = v14 + int32(448)
															return v167
														}
													} else {
														if l2 != 0 {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v18
															F__Z15sql_print_errorPKcz(m, int32(8516815), v14)
															mBase = m.M
															v151 = m.ExcPending
															if v151 != 0 {
																return int32(0)
															} else {
																v161 = int32(1)
																F_my_free(m, v18)
																mBase = m.M
																v163 = m.ExcPending
																if v163 != 0 {
																	return int32(0)
																} else {
																	v167 = v161
																	m.G0 = v14 + int32(448)
																	return v167
																}
															}
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v18
															F__Z17sql_print_warningPKcz(m, int32(8516815), v14+int32(16))
															mBase = m.M
															v157 = m.ExcPending
															if v157 != 0 {
																return int32(0)
															} else {
																v161 = int32(1)
																F_my_free(m, v18)
																mBase = m.M
																v163 = m.ExcPending
																if v163 != 0 {
																	return int32(0)
																} else {
																	v167 = v161
																	m.G0 = v14 + int32(448)
																	return v167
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
				}
			}
		}
	}
}
func F__Z15sel_node_createP16mem_block_info_t(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v38 int32
	_ = v38
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(24))), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(36))), 0, 4)))
	v13 = v11 + int32(128)
	if base.Ui32(v8) < base.Ui32(v13) {
		v17 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l0, int32(124))
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			if v17 == int32(0) {
				v38 = int32(0)
			} else {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(36))), 0, 4)))
				v28 = v17
				v29 = v25 + int32(128)
				v30 = v25
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(36))), 0, 4))) = v29
				v38 = v28 + v30
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 72, 4))) = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 36, 4))) = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))) = int32(6)
			return v38
		}
	} else {
		v28 = v5
		v29 = v13
		v30 = v11
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(36))), 0, 4))) = v29
		v38 = v28 + v30
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 72, 4))) = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 36, 4))) = int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))) = int32(6)
		return v38
	}
}
func F__Z15upd_node_createP16mem_block_info_t(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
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
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(24))), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(36))), 0, 4)))
	v13 = v11 + int32(152)
	if base.Ui32(v8) < base.Ui32(v13) {
		v16 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l0, int32(152))
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(36))), 0, 4)))
			v25 = v16
			v26 = v22 + int32(152)
			v27 = v22
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(36))), 0, 4))) = v26
			v31 = v25 + v27
			v32 = int32(4)
			v34 = int32(0)
			base.MemoryFill(m, v31+v32, v34, int32(148))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 104, 4))) = int32(2)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = v32
			v44 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v34, int32(128), v34)
			mBase = m.M
			v45 = m.ExcPending
			if v45 != 0 {
				return int32(0)
			} else {
				if v44 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 20, 4))) = int32(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 8))) = int64(16)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4))) = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 4))) = v44
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4))) = v44
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 148, 4))) = int32(1579975)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 136, 4))) = v44
				return v31
			}
		}
	} else {
		v25 = v5
		v26 = v13
		v27 = v11
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(36))), 0, 4))) = v26
		v31 = v25 + v27
		v32 = int32(4)
		v34 = int32(0)
		base.MemoryFill(m, v31+v32, v34, int32(148))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 104, 4))) = int32(2)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = v32
		v44 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v34, int32(128), v34)
		mBase = m.M
		v45 = m.ExcPending
		if v45 != 0 {
			return int32(0)
		} else {
			if v44 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 20, 4))) = int32(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 8))) = int64(16)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4))) = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 4))) = v44
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4))) = v44
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 148, 4))) = int32(1579975)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 136, 4))) = v44
			return v31
		}
	}
}
func F__Z15ut_list_prependI12ut_list_baseI10buf_page_tMS1_12ut_list_nodeIS1_EEEvRT_PNS6_9elem_typeE(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v5 = l1 + v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = int32(0)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4))) = v8
	if v8 != 0 {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+v10)), 0, 4))) = l1
	} else {
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l1
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v14 == int32(0) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l1
	} else {
	}
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v18 + int32(1)
	return
}
