package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL13compute_vcolsP14st_myisam_infoPhi(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v16 = F___pthread_mutex_lock(m, v13+int32(764))
	mBase = m.M
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 116, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 4)))
	F__ZN5TABLE11move_fieldsEPP5FieldPKhS4_(m, v18, l1, v19)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if l2 == int32(-1) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 116, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 4)))
	F__ZN5TABLE11move_fieldsEPP5FieldPKhS4_(m, v105, v106, l1)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L1
	} else {
		goto L22
	}
L4:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	v29 = F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode(m, v17, v27, int32(0))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L1
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 112, 4)))
	v39 = v36 + l2*int32(120)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 24, 4)))
	if v40 != 0 {
		goto L12
	} else {
		goto L13
	}
L7:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	v33 = F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode(m, v17, v31, int32(3))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L1
	} else {
		goto L8
	}
L8:
	;
	if v33 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v35 = int32(1)
	goto L11
L10:
	;
	v35 = v29
	goto L11
L11:
	;
	v104 = v35
	goto L3
L12:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 72, 4)))
	v47 = v41
	goto L15
L13:
	;
	goto L14
L14:
	;
	v104 = int32(0)
	goto L3
L15:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 116, 4)))
	v60 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+int32(22))), 0, 2))))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v60<<(uint(int32(2))%32)-int32(4))), 0, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 124, 4)))
	if v67 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	goto L14
L17:
	;
	v77 = v47 + int32(28)
	if base.Ui32(v77) < base.Ui32(v41+v40*int32(28)) {
		v47 = v77
		goto L15
	} else {
		goto L21
	}
L18:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 4)))
	if v70 == int32(1) {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v74 = F__ZN5TABLE20update_virtual_fieldEP5Fieldb(m, v17, v66, int32(0))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L1
	} else {
		goto L20
	}
L20:
	;
	goto L17
L21:
	;
	goto L16
L22:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v112 = F___pthread_mutex_unlock(m, v109+int32(764))
	mBase = m.M
	return v104
}
func F__ZL13do_cut_stringPK10Copy_field(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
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
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 444, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) int32)(m, v4)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		if v9 != 0 {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			base.MemoryCopy(m, v10, v11, v9)
		} else {
		}
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 104, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 84, 4)))
		v21 = m.T0[v20].(func(*base.Module, int32, int32, int32, int32) int32)(m, v7, v13+v14, v13+v16, int32(2))
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			if base.Ui32(v21) < base.Ui32(v23-v24) {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
				F__ZNK5Field11set_warningEN21Sql_state_errno_level18enum_warning_levelEjim(m, v27, int32(1265), int32(0))
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return
				} else {
					return
				}
			} else {
				return
			}
		}
	}
}
func F__ZL13fts_add_tokenP9fts_doc_t12fts_string_tm(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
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
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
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
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int64
	_ = v98
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v111 int32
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
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v130 int32
	_ = v130
	v11 = m.G0
	v13 = v11 - int32(48)
	m.G0 = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 44, 4))) = l2
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570332, 0, 4)))
	if base.Ui32(v16) < base.Ui32(v18) {
		m.G0 = v13 + int32(48)
		return
	} else {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570328, 0, 4)))
		if base.Ui32(v21) < base.Ui32(v16) {
			m.G0 = v13 + int32(48)
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4))) = v16
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 104, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 112, 4)))
			v30 = m.T0[v29].(func(*base.Module, int32) int32)(m, v27)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return
			} else {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4)))
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(24))), 0, 4)))
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(36))), 0, 4)))
				v39 = v26 * v30
				v43 = v39&int32(-8) + int32(8)
				v44 = v38 + v43
				if base.Ui32(v35) < base.Ui32(v44) {
					v49 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v25, v39+int32(1))
					mBase = m.M
					v50 = m.ExcPending
					if v50 != 0 {
						return
					} else {
						if v49 == int32(0) {
							v67 = int32(0)
						} else {
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(36))), 0, 4)))
							v57 = v49
							v58 = v55 + v43
							v59 = v55
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(36))), 0, 4))) = v58
							v67 = v57 + v59
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = v67
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 1))))
						if v71&int32(16) != 0 {
							if v26 == int32(0) {
								v81 = v26
							} else {
								base.MemoryCopy(m, v67, v69, v26)
								v81 = v26
							}
							v83 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+v67)), 0, 1))) = uint8(v83)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4))) = v81
							v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							v91 = F__Z10rbt_searchPK8ib_rbt_tP14ib_rbt_bound_tPKv(m, v86, v13+int32(24), v13+int32(32))
							mBase = m.M
							v92 = m.ExcPending
							if v92 != 0 {
								return
							} else {
								if v91 == int32(0) {
									v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4)))
									v114 = v95
									v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 28, 4)))
									v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 12, 4)))
									if base.Ui32(v117) <= base.Ui32(v116) {
										F__Z16ib_vector_resizeP11ib_vector_t(m, v115)
										mBase = m.M
										v120 = m.ExcPending
										if v120 != 0 {
											return
										} else {
											v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
											v122 = v121
											v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 16, 4)))
											if v123 != 0 {
												v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
												base.MemoryCopy(m, v124+v122*v123, v13+int32(44), v123)
											} else {
											}
											v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4))) = v130 + int32(1)
											m.G0 = v13 + int32(48)
											return
										}
									} else {
										v122 = v116
										v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 16, 4)))
										if v123 != 0 {
											v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
											base.MemoryCopy(m, v124+v122*v123, v13+int32(44), v123)
										} else {
										}
										v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4))) = v130 + int32(1)
										m.G0 = v13 + int32(48)
										return
									}
								} else {
									v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v96
									v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8))) = v98
									v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
									v103 = F__Z16ib_vector_createP10ib_alloc_tmm(m, v100, int32(4), int32(32))
									mBase = m.M
									v104 = m.ExcPending
									if v104 != 0 {
										return
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = v103
										v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
										v111 = F__Z12rbt_add_nodeP8ib_rbt_tP14ib_rbt_bound_tPKv(m, v106, v13+int32(24), v13+int32(8))
										mBase = m.M
										v112 = m.ExcPending
										if v112 != 0 {
											return
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = v111
											v114 = v111
											v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 28, 4)))
											v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
											v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 12, 4)))
											if base.Ui32(v117) <= base.Ui32(v116) {
												F__Z16ib_vector_resizeP11ib_vector_t(m, v115)
												mBase = m.M
												v120 = m.ExcPending
												if v120 != 0 {
													return
												} else {
													v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
													v122 = v121
													v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 16, 4)))
													if v123 != 0 {
														v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
														base.MemoryCopy(m, v124+v122*v123, v13+int32(44), v123)
													} else {
													}
													v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4))) = v130 + int32(1)
													m.G0 = v13 + int32(48)
													return
												}
											} else {
												v122 = v116
												v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 16, 4)))
												if v123 != 0 {
													v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
													base.MemoryCopy(m, v124+v122*v123, v13+int32(44), v123)
												} else {
												}
												v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4))) = v130 + int32(1)
												m.G0 = v13 + int32(48)
												return
											}
										}
									}
								}
							}
						} else {
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 104, 4)))
							v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 36, 4)))
							v79 = m.T0[v78].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v70, v69, v26, v67, v39)
							mBase = m.M
							v80 = m.ExcPending
							if v80 != 0 {
								return
							} else {
								v81 = v79
								v83 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+v67)), 0, 1))) = uint8(v83)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4))) = v81
								v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
								v91 = F__Z10rbt_searchPK8ib_rbt_tP14ib_rbt_bound_tPKv(m, v86, v13+int32(24), v13+int32(32))
								mBase = m.M
								v92 = m.ExcPending
								if v92 != 0 {
									return
								} else {
									if v91 == int32(0) {
										v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4)))
										v114 = v95
										v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 28, 4)))
										v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
										v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 12, 4)))
										if base.Ui32(v117) <= base.Ui32(v116) {
											F__Z16ib_vector_resizeP11ib_vector_t(m, v115)
											mBase = m.M
											v120 = m.ExcPending
											if v120 != 0 {
												return
											} else {
												v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
												v122 = v121
												v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 16, 4)))
												if v123 != 0 {
													v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
													base.MemoryCopy(m, v124+v122*v123, v13+int32(44), v123)
												} else {
												}
												v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4))) = v130 + int32(1)
												m.G0 = v13 + int32(48)
												return
											}
										} else {
											v122 = v116
											v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 16, 4)))
											if v123 != 0 {
												v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
												base.MemoryCopy(m, v124+v122*v123, v13+int32(44), v123)
											} else {
											}
											v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4))) = v130 + int32(1)
											m.G0 = v13 + int32(48)
											return
										}
									} else {
										v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v96
										v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8))) = v98
										v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
										v103 = F__Z16ib_vector_createP10ib_alloc_tmm(m, v100, int32(4), int32(32))
										mBase = m.M
										v104 = m.ExcPending
										if v104 != 0 {
											return
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = v103
											v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
											v111 = F__Z12rbt_add_nodeP8ib_rbt_tP14ib_rbt_bound_tPKv(m, v106, v13+int32(24), v13+int32(8))
											mBase = m.M
											v112 = m.ExcPending
											if v112 != 0 {
												return
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = v111
												v114 = v111
												v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 28, 4)))
												v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
												v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 12, 4)))
												if base.Ui32(v117) <= base.Ui32(v116) {
													F__Z16ib_vector_resizeP11ib_vector_t(m, v115)
													mBase = m.M
													v120 = m.ExcPending
													if v120 != 0 {
														return
													} else {
														v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
														v122 = v121
														v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 16, 4)))
														if v123 != 0 {
															v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
															base.MemoryCopy(m, v124+v122*v123, v13+int32(44), v123)
														} else {
														}
														v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4))) = v130 + int32(1)
														m.G0 = v13 + int32(48)
														return
													}
												} else {
													v122 = v116
													v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 16, 4)))
													if v123 != 0 {
														v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
														base.MemoryCopy(m, v124+v122*v123, v13+int32(44), v123)
													} else {
													}
													v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4))) = v130 + int32(1)
													m.G0 = v13 + int32(48)
													return
												}
											}
										}
									}
								}
							}
						}
					}
				} else {
					v57 = v32
					v58 = v44
					v59 = v38
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(36))), 0, 4))) = v58
					v67 = v57 + v59
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = v67
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 1))))
					if v71&int32(16) != 0 {
						if v26 == int32(0) {
							v81 = v26
						} else {
							base.MemoryCopy(m, v67, v69, v26)
							v81 = v26
						}
						v83 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+v67)), 0, 1))) = uint8(v83)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4))) = v81
						v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						v91 = F__Z10rbt_searchPK8ib_rbt_tP14ib_rbt_bound_tPKv(m, v86, v13+int32(24), v13+int32(32))
						mBase = m.M
						v92 = m.ExcPending
						if v92 != 0 {
							return
						} else {
							if v91 == int32(0) {
								v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4)))
								v114 = v95
								v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 28, 4)))
								v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 12, 4)))
								if base.Ui32(v117) <= base.Ui32(v116) {
									F__Z16ib_vector_resizeP11ib_vector_t(m, v115)
									mBase = m.M
									v120 = m.ExcPending
									if v120 != 0 {
										return
									} else {
										v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
										v122 = v121
										v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 16, 4)))
										if v123 != 0 {
											v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
											base.MemoryCopy(m, v124+v122*v123, v13+int32(44), v123)
										} else {
										}
										v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4))) = v130 + int32(1)
										m.G0 = v13 + int32(48)
										return
									}
								} else {
									v122 = v116
									v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 16, 4)))
									if v123 != 0 {
										v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
										base.MemoryCopy(m, v124+v122*v123, v13+int32(44), v123)
									} else {
									}
									v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4))) = v130 + int32(1)
									m.G0 = v13 + int32(48)
									return
								}
							} else {
								v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v96
								v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8))) = v98
								v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
								v103 = F__Z16ib_vector_createP10ib_alloc_tmm(m, v100, int32(4), int32(32))
								mBase = m.M
								v104 = m.ExcPending
								if v104 != 0 {
									return
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = v103
									v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
									v111 = F__Z12rbt_add_nodeP8ib_rbt_tP14ib_rbt_bound_tPKv(m, v106, v13+int32(24), v13+int32(8))
									mBase = m.M
									v112 = m.ExcPending
									if v112 != 0 {
										return
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = v111
										v114 = v111
										v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 28, 4)))
										v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
										v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 12, 4)))
										if base.Ui32(v117) <= base.Ui32(v116) {
											F__Z16ib_vector_resizeP11ib_vector_t(m, v115)
											mBase = m.M
											v120 = m.ExcPending
											if v120 != 0 {
												return
											} else {
												v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
												v122 = v121
												v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 16, 4)))
												if v123 != 0 {
													v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
													base.MemoryCopy(m, v124+v122*v123, v13+int32(44), v123)
												} else {
												}
												v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4))) = v130 + int32(1)
												m.G0 = v13 + int32(48)
												return
											}
										} else {
											v122 = v116
											v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 16, 4)))
											if v123 != 0 {
												v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
												base.MemoryCopy(m, v124+v122*v123, v13+int32(44), v123)
											} else {
											}
											v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4))) = v130 + int32(1)
											m.G0 = v13 + int32(48)
											return
										}
									}
								}
							}
						}
					} else {
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 104, 4)))
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 36, 4)))
						v79 = m.T0[v78].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v70, v69, v26, v67, v39)
						mBase = m.M
						v80 = m.ExcPending
						if v80 != 0 {
							return
						} else {
							v81 = v79
							v83 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+v67)), 0, 1))) = uint8(v83)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4))) = v81
							v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							v91 = F__Z10rbt_searchPK8ib_rbt_tP14ib_rbt_bound_tPKv(m, v86, v13+int32(24), v13+int32(32))
							mBase = m.M
							v92 = m.ExcPending
							if v92 != 0 {
								return
							} else {
								if v91 == int32(0) {
									v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4)))
									v114 = v95
									v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 28, 4)))
									v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 12, 4)))
									if base.Ui32(v117) <= base.Ui32(v116) {
										F__Z16ib_vector_resizeP11ib_vector_t(m, v115)
										mBase = m.M
										v120 = m.ExcPending
										if v120 != 0 {
											return
										} else {
											v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
											v122 = v121
											v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 16, 4)))
											if v123 != 0 {
												v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
												base.MemoryCopy(m, v124+v122*v123, v13+int32(44), v123)
											} else {
											}
											v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4))) = v130 + int32(1)
											m.G0 = v13 + int32(48)
											return
										}
									} else {
										v122 = v116
										v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 16, 4)))
										if v123 != 0 {
											v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
											base.MemoryCopy(m, v124+v122*v123, v13+int32(44), v123)
										} else {
										}
										v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4))) = v130 + int32(1)
										m.G0 = v13 + int32(48)
										return
									}
								} else {
									v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v96
									v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8))) = v98
									v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
									v103 = F__Z16ib_vector_createP10ib_alloc_tmm(m, v100, int32(4), int32(32))
									mBase = m.M
									v104 = m.ExcPending
									if v104 != 0 {
										return
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = v103
										v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
										v111 = F__Z12rbt_add_nodeP8ib_rbt_tP14ib_rbt_bound_tPKv(m, v106, v13+int32(24), v13+int32(8))
										mBase = m.M
										v112 = m.ExcPending
										if v112 != 0 {
											return
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = v111
											v114 = v111
											v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 28, 4)))
											v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
											v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 12, 4)))
											if base.Ui32(v117) <= base.Ui32(v116) {
												F__Z16ib_vector_resizeP11ib_vector_t(m, v115)
												mBase = m.M
												v120 = m.ExcPending
												if v120 != 0 {
													return
												} else {
													v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
													v122 = v121
													v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 16, 4)))
													if v123 != 0 {
														v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
														base.MemoryCopy(m, v124+v122*v123, v13+int32(44), v123)
													} else {
													}
													v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4))) = v130 + int32(1)
													m.G0 = v13 + int32(48)
													return
												}
											} else {
												v122 = v116
												v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 16, 4)))
												if v123 != 0 {
													v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
													base.MemoryCopy(m, v124+v122*v123, v13+int32(44), v123)
												} else {
												}
												v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4))) = v130 + int32(1)
												m.G0 = v13 + int32(48)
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
func F__ZL13greedy_searchP4JOINyjj(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v64 int64
	_ = v64
	var v65 int64
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int64
	_ = v74
	var v75 int64
	_ = v75
	var v78 int64
	_ = v78
	var v79 int32
	_ = v79
	var v80 int64
	_ = v80
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v102 int32
	_ = v102
	var v103 int64
	_ = v103
	var v104 int64
	_ = v104
	var v109 int64
	_ = v109
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v132 int32
	_ = v132
	var v140 int64
	_ = v140
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v154 float64
	_ = v154
	var v157 int32
	_ = v157
	var v159 float64
	_ = v159
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int64
	_ = v179
	var v181 int32
	_ = v181
	var v182, v182__h uint64
	_, _ = v182, v182__h
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v187 int64
	_ = v187
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v192 float64
	_ = v192
	var v193 int32
	_ = v193
	var v194, v194__h uint64
	_, _ = v194, v194__h
	var v195 int32
	_ = v195
	var v196, v196__h uint64
	_, _ = v196, v196__h
	var v197 int32
	_ = v197
	var v198 float64
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v202 int64
	_ = v202
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v207, v207__h uint64
	_, _ = v207, v207__h
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v211, v211__h uint64
	_, _ = v211, v211__h
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v215 int64
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219, v219__h uint64
	_, _ = v219, v219__h
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v224, v224__h uint64
	_, _ = v224, v224__h
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228, v228__h uint64
	_, _ = v228, v228__h
	var v229 int32
	_ = v229
	var v230 int64
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234, v234__h uint64
	_, _ = v234, v234__h
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v242 int32
	_ = v242
	var v245, v245__h uint64
	_, _ = v245, v245__h
	var v248 int64
	_ = v248
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v265 int64
	_ = v265
	var v267 int64
	_ = v267
	var v269 int32
	_ = v269
	var v272, v272__h uint64
	_, _ = v272, v272__h
	var v276, v276__h uint64
	_, _ = v276, v276__h
	var v279 int32
	_ = v279
	var v290, v290__h uint64
	_, _ = v290, v290__h
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v303 int64
	_ = v303
	var v306, v306__h uint64
	_, _ = v306, v306__h
	var v309 int32
	_ = v309
	var v310 int64
	_ = v310
	var v311 int64
	_ = v311
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v326 int32
	_ = v326
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v372 int64
	_ = v372
	var v373 int64
	_ = v373
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v382 int64
	_ = v382
	var v383 int64
	_ = v383
	var v390 int32
	_ = v390
	var v427 int32
	_ = v427
	var v430 int32
	_ = v430
	var v433 int64
	_ = v433
	var v434 int64
	_ = v434
	var v435 int64
	_ = v435
	var v437 int64
	_ = v437
	var v438 int32
	_ = v438
	var v439 int64
	_ = v439
	var v455 int32
	_ = v455
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v545 int32
	_ = v545
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v552 float64
	_ = v552
	var v553 float64
	_ = v553
	var v554 int32
	_ = v554
	var v555 int64
	_ = v555
	var v560 int64
	_ = v560
	var v562 int32
	_ = v562
	var v564 float64
	_ = v564
	var v568 float64
	_ = v568
	var v570 float64
	_ = v570
	var v574 float64
	_ = v574
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v580 int32
	_ = v580
	var v586 int32
	_ = v586
	var v594 int32
	_ = v594
	v22, v22__h = 0x0, 0x0
	v37 = m.G0
	v39 = v37 - int32(160)
	m.G0 = v39
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	base.Simd_p_v128_store(m, l0, int32(272), v22, v22__h)
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 788, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
	if v51 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4)))
	if v102 != 0 {
		goto L20
	} else {
		goto L21
	}
L2:
	;
	goto L1
L3:
	;
	goto L4
L4:
	;
	v56 = v51
	v59 = v50
	goto L5
L5:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 600, 4)))
	if v61 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L6:
	;
	goto L1
L7:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4)))
	if v94 != 0 {
		v56 = v94
		v59 = v93
		goto L5
	} else {
		goto L19
	}
L8:
	;
	goto L7
L9:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 148, 4)))
	v80 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 440, 8)))
	if v80&(v78^int64(-1)) == int64(0) {
		goto L7
	} else {
		goto L18
	}
L10:
	;
	v64 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
	v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8)))
	v78 = v64 | v65
	goto L9
L11:
	;
	goto L12
L12:
	;
	v67 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 36, 4))) = v67
	v69 = F__ZL17reset_nj_countersP4JOINP4ListI10TABLE_LISTE(m, l0, v61)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 40, 4))) = v69
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 600, 4)))
	if v72 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v73 = v69
	goto L15
L14:
	;
	v73 = v67
	goto L15
L15:
	;
	if v73 != 0 {
		goto L8
	} else {
		goto L16
	}
L16:
	;
	if v72 != 0 {
		goto L7
	} else {
		goto L17
	}
L17:
	;
	v74 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
	v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8)))
	v78 = v74 | v75
	goto L9
L18:
	;
	goto L8
L19:
	;
	goto L6
L20:
	;
	v103 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 72, 8)))
	v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
	v109 = v103 & (v104 ^ int64(-1)) & l1
	goto L22
L21:
	;
	v109 = l1
	goto L22
L22:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 8))) = int64(9218868437227405311)
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4))) = v112
	v118 = F__ZL32best_extension_by_limited_searchP4JOINyjddjjPy(m, l0, l1, v41, float64(1), float64(0), l2, l3, v39+int32(152))
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	return int32(0)
L24:
	;
	v123 = int32(base.Ui32(v118) >> (uint(int32(31)) % 32))
	if v118 < int32(0) {
		v594 = v123
		goto L25
	} else {
		goto L26
	}
L25:
	;
	m.G0 = v39 + int32(160)
	return v594
L26:
	;
	v132 = base.I32_popcnt(base.I32_wrap_i64(int64(base.Ui64(v109)>>(uint(int64(32))%64)))) + base.I32_popcnt(base.I32_wrap_i64(v109))
	if base.Ui32(v132) <= base.Ui32(l2) {
		v594 = v123
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v140 = l1
	v149 = v41
	v153 = v41<<(uint(int32(2))%32) + int32(4)
	v154 = float64(1)
	v157 = v132
	v159 = float64(0)
	goto L28
L28:
	;
	v176 = v149 * int32(296)
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	v178 = v176 + v177
	v179 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 4, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 120, 8))) = v179
	v181 = int32(12)
	v183 = int32(128)
	base.Simd_p_fx583(m, v178, v39)
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 144, 4))) = v185
	v187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 84, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 104, 8))) = v187
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 92, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 112, 4))) = v189
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 96, 4)))
	v192 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 48, 8)))
	v193 = int32(32)
	v194, v194__h = base.Simd_p_v128_load_rng(m, v178, v193, int32(32), int32(40))
	v195 = int32(56)
	v196, v196__h = base.Simd_p_v128_load_nc(m, v178, v195)
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 80, 4)))
	v198 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 72, 8)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 96, 4))) = v200
	v202 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 100, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 88, 8))) = v202
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 148, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 80, 4))) = v204
	v206 = int32(116)
	v208 = int32(48)
	v210 = int32(132)
	v212 = int32(64)
	base.Simd_p_fx584(m, v178, v39)
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 156, 4)))
	v215 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 160, 8)))
	v216 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 168, 2))))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 180, 4)))
	v218 = int32(184)
	v219, v219__h = base.Simd_p_v128_load(m, v178, v218)
	v220 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 200, 1))))
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 212, 4)))
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 112, 4)))
	v223 = int32(248)
	v224, v224__h = base.Simd_p_v128_load(m, v178, v223)
	v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 232, 1))))
	v226 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 244, 1))))
	v227 = int32(264)
	v228, v228__h = base.Simd_p_v128_load(m, v178, v227)
	v229 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 288, 2))))
	v230 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 280, 8)))
	v231 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 245, 2))))
	v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 247, 1))))
	v233 = int32(216)
	v234, v234__h = base.Simd_p_v128_load(m, v178, v233)
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v236 = v235 + v176
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 4))) = v199
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 72, 8))) = v198
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 80, 4))) = v197
	base.Simd_p_v128_store(m, v236, v195, v196, v196__h)
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 144, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 28, 4))) = v242
	base.Simd_p_fx585(m, v39, v236)
	v248 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 120, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 4, 8))) = v248
	base.Simd_p_v128_store(m, v236, v193, v194, v194__h)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 48, 8))) = v192
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 96, 4))) = v191
	base.Simd_p_v128_store(m, v39, v193, v234, v234__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 30, 1))) = uint8(v232)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 28, 2))) = uint16(v231)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 8))) = v230
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 24, 2))) = uint16(v229)
	v260 = int32(0)
	base.Simd_p_v128_store(m, v39, v260, v228, v228__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 112, 4))) = v222
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 112, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 92, 4))) = v263
	v265 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 104, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 84, 8))) = v265
	v267 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 88, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 100, 8))) = v267
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 108, 4))) = v269
	base.Simd_p_fx586(m, v39, v236)
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 148, 4))) = v279
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 212, 4))) = v221
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 200, 1))) = uint8(v220)
	base.Simd_p_v128_store(m, v236, v218, v219, v219__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 180, 4))) = v217
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 168, 2))) = uint16(v216)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 160, 8))) = v215
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 156, 4))) = v214
	base.Simd_p_fx587(m, v39, v236)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 244, 1))) = uint8(v226)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 232, 1))) = uint8(v225)
	v295 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 30, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 247, 1))) = uint8(v295)
	v297 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 28, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 245, 2))) = uint16(v297)
	base.Simd_p_v128_store(m, v236, v223, v224, v224__h)
	v301 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 24, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 288, 2))) = uint16(v301)
	v303 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 280, 8))) = v303
	base.Simd_p_fx588(m, v39, v236)
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 664, 4)))
	v310 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 272, 8)))
	v311 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 728, 8)))
	if v310&(v311^int64(-1)) != int64(0) {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v594 = v580
	goto L25
L30:
	;
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4)))
	if v427 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L31:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 4)))
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 144, 4)))
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 604, 4)))
	if v319 == int32(0) {
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v326 = v319
	goto L33
L33:
	;
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 260, 4)))
	if v326 == v358 {
		goto L30
	} else {
		goto L35
	}
L34:
	;
	goto L30
L35:
	;
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 68, 4)))
	if v360 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 600, 4)))
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 36, 4)))
	v365 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 36, 4))) = v364 + v365
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 600, 4)))
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 36, 4)))
	if v369 == v365 {
		goto L39
	} else {
		goto L40
	}
L37:
	;
	goto L38
L38:
	;
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 604, 4)))
	if v390 != 0 {
		v326 = v390
		goto L33
	} else {
		goto L43
	}
L39:
	;
	v372 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 272, 8)))
	v373 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 272, 8))) = v372 | v373
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 600, 4)))
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 36, 4)))
	v378 = v376
	v379 = v377
	goto L41
L40:
	;
	v378 = v368
	v379 = v369
	goto L41
L41:
	;
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 40, 4)))
	if v379 != v380 {
		goto L30
	} else {
		goto L42
	}
L42:
	;
	v382 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 272, 8)))
	v383 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 272, 8))) = v382 & (v383 ^ int64(-1))
	goto L38
L43:
	;
	goto L34
L44:
	;
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 668, 4)))
	if v430 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L45:
	;
	goto L46
L46:
	;
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v458 = v455 + v149<<(uint(int32(2))%32)
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 0, 4)))
	if v459 == int32(0) {
		v514 = v149
		v515 = v459
		goto L50
	} else {
		goto L51
	}
L47:
	;
	goto L46
L48:
	;
	v433 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 8)))
	v434 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 72, 8)))
	v435 = v433 | v434
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 8))) = v435
	v437 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 72, 8)))
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 4)))
	v439 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 440, 8)))
	if v437&(v140&(v439^int64(-1))) != int64(0) {
		goto L47
	} else {
		goto L49
	}
L49:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 8))) = v435 & (v437 ^ int64(-1))
	goto L47
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 0, 4))) = v515
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545+v514<<(uint(int32(2))%32))), 0, 4))) = v459
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v551 = v550 + v176
	v552 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 16, 8)))
	v553 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 48, 8)))
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 4)))
	v555 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 440, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 8))) = int64(9218868437227405311)
	v560 = v140 & (v555 ^ int64(-1))
	v562 = v149 + int32(1)
	v564 = float64(1.7976931348623153e+308)
	if base.F64_gt(base.F64_div(v564, v552), v154) != 0 {
		goto L57
	} else {
		goto L58
	}
L51:
	;
	if v199 == v459 {
		v514 = v149
		v515 = v459
		goto L50
	} else {
		goto L52
	}
L52:
	;
	v468 = v455 + v153
	v470 = v149
	goto L53
L53:
	;
	v501 = v470 + int32(1)
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 0, 4)))
	if v502 == int32(0) {
		v514 = v501
		v515 = v502
		goto L50
	} else {
		goto L55
	}
L54:
	;
	v514 = v501
	v515 = v502
	goto L50
L55:
	;
	if v502 != v199 {
		v468 = v468 + int32(4)
		v470 = v501
		goto L53
	} else {
		goto L56
	}
L56:
	;
	goto L54
L57:
	;
	v568 = base.F64_mul(v154, v552)
	goto L59
L58:
	;
	v568 = v564
	goto L59
L59:
	;
	v570 = float64(1.7976931348623153e+308)
	if base.F64_gt(base.F64_sub(v570, v553), v159) != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v574 = base.F64_add(v159, v553)
	goto L62
L61:
	;
	v574 = v570
	goto L62
L62:
	;
	v577 = F__ZL32best_extension_by_limited_searchP4JOINyjddjjPy(m, l0, v560, v562, v568, v574, l2, l3, v39+int32(152))
	mBase = m.M
	v578 = m.ExcPending
	if v578 != 0 {
		goto L23
	} else {
		goto L63
	}
L63:
	;
	v580 = int32(base.Ui32(v577) >> (uint(int32(31)) % 32))
	if v577 < int32(0) {
		v594 = v580
		goto L25
	} else {
		goto L64
	}
L64:
	;
	v586 = v157 - int32(1)
	if base.Ui32(l2) < base.Ui32(v586) {
		v140 = v560
		v149 = v562
		v153 = v153 + int32(4)
		v154 = v568
		v157 = v586
		v159 = v574
		goto L28
	} else {
		goto L65
	}
L65:
	;
	goto L29
}
