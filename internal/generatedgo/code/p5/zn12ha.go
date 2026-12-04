package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN12ha_myisammrg10update_rowEPKhS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4)))
	if v5 == int32(0) {
		v8 = m.G1
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(368))), 0, 4)))
		v12 = int32(133)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v12
		v20 = v12
		return v20
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
		v16 = F_mi_update(m, v15, l1, l2)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			v20 = v16
			return v20
		}
	}
}
func F__ZN12ha_myisammrg16records_in_rangeEjPK12st_key_rangeS2_P13st_page_range(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int64 {
	mBase := m.M
	_ = mBase
	var v6 int64
	_ = v6
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int64
	_ = v28
	var v33 int32
	_ = v33
	var v34 int64
	_ = v34
	var v37 int32
	_ = v37
	var v45 int64
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v55 int64
	_ = v55
	v6 = int64(0)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	if v16 == v17 {
		v55 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v14 + int32(16)
	return v55
L2:
	;
	if v16+int32(16) == v17 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v22 = l4
	goto L5
L4:
	;
	v22 = v14
	goto L5
L5:
	;
	v23 = v16
	v28 = v6
	goto L6
L6:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v34 = F_mi_records_in_range(m, v33, l1, l2, l3, v22)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v55 = v45
	goto L1
L8:
	;
	return int64(0)
L9:
	;
	if v34 == int64(-1) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v55 = int64(-1)
	goto L1
L11:
	;
	goto L12
L12:
	;
	if base.Ui64(v34^int64(-1)) < base.Ui64(v28) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v55 = int64(-2)
	goto L1
L14:
	;
	goto L15
L15:
	;
	v45 = v28 + v34
	v47 = v23 + int32(16)
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	if v47 != v48 {
		v23 = v47
		v28 = v45
		goto L6
	} else {
		goto L16
	}
L16:
	;
	goto L7
}
func F__ZN12ha_myisammrg19inplace_alter_tableEP5TABLEP18Alter_inplace_info(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	v5 = m.G0
	v7 = v5 - int32(1024)
	m.G0 = v7
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 368, 4)))
	v17 = F_fn_format(m, v7+int32(512), v13, int32(8953159), int32(8747659), int32(260))
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return int32(0)
	} else {
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v24 = F__ZN12ha_myisammrg10create_mrgEPKcP14HA_CREATE_INFO(m, l0, v7+int32(512), v23)
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return int32(0)
		} else {
			if v24 != 0 {
				v29 = F_my_delete(m, v7+int32(512), int32(0))
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					return int32(0)
				} else {
					v57 = int32(1)
					m.G0 = v7 + int32(1024)
					return v57
				}
			} else {
				v35 = F_fn_format(m, v7, v13, int32(8953159), int32(8766466), int32(260))
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return int32(0)
				} else {
					v37 = int32(0)
					v41 = F_my_rename(m, v7+int32(512), v7, v37)
					mBase = m.M
					v42 = m.ExcPending
					if v42 != 0 {
						return int32(0)
					} else {
						if v41 == int32(0) {
							v57 = v37
							m.G0 = v7 + int32(1024)
							return v57
						} else {
							v45 = m.G1
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(368))), 0, 4)))
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
							v53 = F_my_delete(m, v7+int32(512), int32(0))
							mBase = m.M
							v54 = m.ExcPending
							if v54 != 0 {
								return int32(0)
							} else {
								v57 = base.B2i32(v49 != int32(0))
								m.G0 = v7 + int32(1024)
								return v57
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN12ha_partition10index_prevEPh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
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
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 3520, 4)))
	v11 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 3520, 4))) = v10 - v11
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1456, 4)))
	if v14 != v11 {
		v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1471, 1))))
		if v17 == int32(1) {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1460, 4)))
			if v21 == int32(-1) {
				v113 = int32(137)
				return v113
			} else {
				v25 = l0 + int32(1352)
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1352, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
				v29 = v27 + int32(6)
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+v21<<(uint(int32(2))%32))), 0, 4)))
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1068, 4)))
				if v35 == int32(0) {
					v38 = F__ZN7handler13ha_index_prevEPh(m, v34, v29)
					mBase = m.M
					v41 = m.ExcPending
					if v41 != 0 {
						return int32(0)
					} else {
						v51 = v38
						if v51 == int32(0) {
							F__downheap(m, v25, int32(1))
							mBase = m.M
							v65 = m.ExcPending
							if v65 != 0 {
								return int32(0)
							} else {
								v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1352, 4)))
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 4)))
								v68 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 2))))
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1464, 4)))
								if v69 != 0 {
									base.MemoryCopy(m, l1, v67+int32(6), v69)
								} else {
								}
								v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
								v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 608, 4)))
								if v75 != 0 {
									v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
									F__ZN12ha_partition10swap_blobsEPhPP20Ordered_blob_storageb(m, l0, l1, v76, int32(1))
									mBase = m.M
									v79 = m.ExcPending
									if v79 != 0 {
										return int32(0)
									} else {
										v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										v81 = v80
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1460, 4))) = v68
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4))) = v68
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 472, 4))) = int32(0)
										v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
										v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+v68<<(uint(int32(2))%32))), 0, 4)))
										v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
										v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 464, 4)))
										m.T0[v92].(func(*base.Module, int32))(m, v90)
										mBase = m.M
										v94 = m.ExcPending
										if v94 != 0 {
											return int32(0)
										} else {
											v113 = int32(0)
											return v113
										}
									}
								} else {
									v81 = v73
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1460, 4))) = v68
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4))) = v68
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 472, 4))) = int32(0)
									v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
									v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+v68<<(uint(int32(2))%32))), 0, 4)))
									v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
									v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 464, 4)))
									m.T0[v92].(func(*base.Module, int32))(m, v90)
									mBase = m.M
									v94 = m.ExcPending
									if v94 != 0 {
										return int32(0)
									} else {
										v113 = int32(0)
										return v113
									}
								}
							}
						} else {
							if v51 != int32(137) {
								v106 = v51
								v113 = v106
								return v113
							} else {
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1360, 4)))
								if v58 != 0 {
									v97 = F_queue_remove(m, v25, int32(1))
									mBase = m.M
									v98 = m.ExcPending
									if v98 != 0 {
										return int32(0)
									} else {
										v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1360, 4)))
										if v100 == int32(0) {
											v106 = int32(137)
											v113 = v106
											return v113
										} else {
											F__ZN12ha_partition17return_top_recordEPh(m, l0, l1)
											mBase = m.M
											v104 = m.ExcPending
											if v104 != 0 {
												return int32(0)
											} else {
												v106 = int32(0)
												v113 = v106
												return v113
											}
										}
									}
								} else {
									v113 = int32(137)
									return v113
								}
							}
						}
					}
				} else {
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1464, 4)))
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 36, 4)))
					v45 = F__ZN7handler13ha_index_prevEPh(m, v34, v44)
					mBase = m.M
					v46 = m.ExcPending
					if v46 != 0 {
						return int32(0)
					} else {
						if v45 != 0 {
							v51 = v45
							if v51 == int32(0) {
								F__downheap(m, v25, int32(1))
								mBase = m.M
								v65 = m.ExcPending
								if v65 != 0 {
									return int32(0)
								} else {
									v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1352, 4)))
									v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 4)))
									v68 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 2))))
									v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1464, 4)))
									if v69 != 0 {
										base.MemoryCopy(m, l1, v67+int32(6), v69)
									} else {
									}
									v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
									v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 608, 4)))
									if v75 != 0 {
										v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
										F__ZN12ha_partition10swap_blobsEPhPP20Ordered_blob_storageb(m, l0, l1, v76, int32(1))
										mBase = m.M
										v79 = m.ExcPending
										if v79 != 0 {
											return int32(0)
										} else {
											v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											v81 = v80
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1460, 4))) = v68
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4))) = v68
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 472, 4))) = int32(0)
											v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
											v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+v68<<(uint(int32(2))%32))), 0, 4)))
											v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
											v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 464, 4)))
											m.T0[v92].(func(*base.Module, int32))(m, v90)
											mBase = m.M
											v94 = m.ExcPending
											if v94 != 0 {
												return int32(0)
											} else {
												v113 = int32(0)
												return v113
											}
										}
									} else {
										v81 = v73
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1460, 4))) = v68
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4))) = v68
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 472, 4))) = int32(0)
										v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
										v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+v68<<(uint(int32(2))%32))), 0, 4)))
										v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
										v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 464, 4)))
										m.T0[v92].(func(*base.Module, int32))(m, v90)
										mBase = m.M
										v94 = m.ExcPending
										if v94 != 0 {
											return int32(0)
										} else {
											v113 = int32(0)
											return v113
										}
									}
								}
							} else {
								if v51 != int32(137) {
									v106 = v51
									v113 = v106
									return v113
								} else {
									v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1360, 4)))
									if v58 != 0 {
										v97 = F_queue_remove(m, v25, int32(1))
										mBase = m.M
										v98 = m.ExcPending
										if v98 != 0 {
											return int32(0)
										} else {
											v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1360, 4)))
											if v100 == int32(0) {
												v106 = int32(137)
												v113 = v106
												return v113
											} else {
												F__ZN12ha_partition17return_top_recordEPh(m, l0, l1)
												mBase = m.M
												v104 = m.ExcPending
												if v104 != 0 {
													return int32(0)
												} else {
													v106 = int32(0)
													v113 = v106
													return v113
												}
											}
										}
									} else {
										v113 = int32(137)
										return v113
									}
								}
							}
						} else {
							if v42 == int32(0) {
							} else {
								v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 36, 4)))
								base.MemoryCopy(m, v29, v49, v42)
							}
							F__downheap(m, v25, int32(1))
							mBase = m.M
							v65 = m.ExcPending
							if v65 != 0 {
								return int32(0)
							} else {
								v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1352, 4)))
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 4)))
								v68 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 2))))
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1464, 4)))
								if v69 != 0 {
									base.MemoryCopy(m, l1, v67+int32(6), v69)
								} else {
								}
								v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
								v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 608, 4)))
								if v75 != 0 {
									v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
									F__ZN12ha_partition10swap_blobsEPhPP20Ordered_blob_storageb(m, l0, l1, v76, int32(1))
									mBase = m.M
									v79 = m.ExcPending
									if v79 != 0 {
										return int32(0)
									} else {
										v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										v81 = v80
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1460, 4))) = v68
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4))) = v68
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 472, 4))) = int32(0)
										v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
										v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+v68<<(uint(int32(2))%32))), 0, 4)))
										v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
										v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 464, 4)))
										m.T0[v92].(func(*base.Module, int32))(m, v90)
										mBase = m.M
										v94 = m.ExcPending
										if v94 != 0 {
											return int32(0)
										} else {
											v113 = int32(0)
											return v113
										}
									}
								} else {
									v81 = v73
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1460, 4))) = v68
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4))) = v68
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 472, 4))) = int32(0)
									v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
									v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+v68<<(uint(int32(2))%32))), 0, 4)))
									v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
									v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 464, 4)))
									m.T0[v92].(func(*base.Module, int32))(m, v90)
									mBase = m.M
									v94 = m.ExcPending
									if v94 != 0 {
										return int32(0)
									} else {
										v113 = int32(0)
										return v113
									}
								}
							}
						}
					}
				}
			}
		} else {
			v115 = int32(137)
			v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4)))
			if v116 == int32(-1) {
				v166 = v115
				v170 = v166
				v174 = v170
				return v174
			} else {
				v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1420, 4)))
				v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1452, 1))))
				if v120 != 0 {
					v121 = v116
				} else {
					v121 = v119
				}
				v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
				if base.Ui32(v122) <= base.Ui32(v121) {
					v166 = v115
					v170 = v166
					v174 = v170
					return v174
				} else {
					v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
					v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124+v121<<(uint(int32(2))%32))), 0, 4)))
					v129 = F__ZN7handler13ha_index_prevEPh(m, v128, l1)
					mBase = m.M
					v130 = m.ExcPending
					if v130 != 0 {
						return int32(0)
					} else {
						if v129 != 0 {
							if v129 != int32(137) {
								v166 = v129
								v170 = v166
								v174 = v170
								return v174
							} else {
								v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1452, 1))))
								if v142 == int32(1) {
									v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4)))
									v147 = v145 + int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4))) = v147
									v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1420, 4)))
									v155 = v149
									v156 = v147
								} else {
									v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1420, 4)))
									v152 = v150 - int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1420, 4))) = v152
									v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4)))
									v155 = v152
									v156 = v154
								}
								if base.Ui32(v155) < base.Ui32(v156) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4))) = int32(-1)
									v166 = int32(137)
									v170 = v166
									v174 = v170
									return v174
								} else {
									v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
									if base.Ui32(v158) <= base.Ui32(v155) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4))) = int32(-1)
										v166 = int32(137)
										v170 = v166
										v174 = v170
										return v174
									} else {
										v161 = F__ZN12ha_partition36handle_unordered_scan_next_partitionEPhb(m, l0, l1, int32(1))
										mBase = m.M
										v162 = m.ExcPending
										if v162 != 0 {
											return int32(0)
										} else {
											v170 = v161
											v174 = v170
											return v174
										}
									}
								}
							}
						} else {
							v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1448, 4)))
							if v133 != 0 {
								v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1432, 4)))
								v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
								v137 = F__Z15key_cmp_if_sameP5TABLEPKhjj(m, v134, v135, v136, v133)
								mBase = m.M
								v138 = m.ExcPending
								if v138 != 0 {
									return int32(0)
								} else {
									if v137 != 0 {
										v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1452, 1))))
										if v142 == int32(1) {
											v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4)))
											v147 = v145 + int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4))) = v147
											v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1420, 4)))
											v155 = v149
											v156 = v147
										} else {
											v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1420, 4)))
											v152 = v150 - int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1420, 4))) = v152
											v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4)))
											v155 = v152
											v156 = v154
										}
										if base.Ui32(v155) < base.Ui32(v156) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4))) = int32(-1)
											v166 = int32(137)
											v170 = v166
											v174 = v170
											return v174
										} else {
											v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
											if base.Ui32(v158) <= base.Ui32(v155) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4))) = int32(-1)
												v166 = int32(137)
												v170 = v166
												v174 = v170
												return v174
											} else {
												v161 = F__ZN12ha_partition36handle_unordered_scan_next_partitionEPhb(m, l0, l1, int32(1))
												mBase = m.M
												v162 = m.ExcPending
												if v162 != 0 {
													return int32(0)
												} else {
													v170 = v161
													v174 = v170
													return v174
												}
											}
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4))) = v121
										v170 = int32(0)
										v174 = v170
										return v174
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4))) = v121
								v170 = int32(0)
								v174 = v170
								return v174
							}
						}
					}
				}
			}
		}
	} else {
		v174 = int32(131)
		return v174
	}
}
func F__ZN12ha_partition10index_typeEj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int64
	_ = v18
	var v27 int32
	_ = v27
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v6 = v4 + int32(168)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
	if base.Ui32(v10) <= base.Ui32(v11) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if v38 == int32(-1) {
		goto L11
	} else {
		goto L12
	}
L2:
	;
	v14 = int32(0)
	v15 = v10
	goto L5
L3:
	;
	goto L4
L4:
	;
	v38 = int32(-1)
	goto L1
L5:
	;
	v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8)))
	if v18 != int64(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	v38 = base.I32_wrap_i64(base.I64_ctz(v18)) + v14
	goto L1
L8:
	;
	goto L9
L9:
	;
	v27 = v15 + int32(8)
	if base.Ui32(v27) <= base.Ui32(v11) {
		v14 = v14 - int32(-64)
		v15 = v27
		goto L5
	} else {
		goto L10
	}
L10:
	;
	goto L6
L11:
	;
	v41 = F__ZN7handler10index_typeEj(m, l0, l1)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+v38<<(uint(int32(2))%32))), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 116, 4)))
	v53 = m.T0[v52].(func(*base.Module, int32, int32) int32)(m, v50, l1)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L14
	} else {
		goto L16
	}
L14:
	;
	return int32(0)
L15:
	;
	return v41
L16:
	;
	return v53
}
func F__ZN12ha_partition12preload_keysEP3THDP15st_ha_check_opt(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F__ZN12ha_partition21handle_opt_partitionsEP3THDP15st_ha_check_optj(m, l0, l1, l2, int32(6))
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZN12ha_partition13key_scan_timeEjy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int64
	_ = v30
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v50 int64
	_ = v50
	var v52 int64
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int64
	_ = v67
	var v76 int32
	_ = v76
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v95, v95__h uint64
	_, _ = v95, v95__h
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109, v109__h uint64
	_, _ = v109, v109__h
	var v110, v110__h uint64
	_, _ = v110, v110__h
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v129 int64
	_ = v129
	var v133 int64
	_ = v133
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v147 int32
	_ = v147
	var v148 int64
	_ = v148
	var v173 int32
	_ = v173
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v199 float64
	_ = v199
	v5 = int32(0)
	v6, v6__h = 0x0, 0x0
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	base.Simd_p_v128_store(m, l0, v5, v6, v6__h)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1316, 4)))
	v19 = v17 + int32(168)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	if base.Ui32(v23) <= base.Ui32(v24) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if v43 != 0 {
		goto L8
	} else {
		goto L9
	}
L2:
	;
	v27 = v5
	v28 = v23
	goto L5
L3:
	;
	v43 = v5
	goto L4
L4:
	;
	goto L1
L5:
	;
	v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 8)))
	v38 = base.I32_popcnt(base.I32_wrap_i64(v30)) + v27 + base.I32_popcnt(base.I32_wrap_i64(int64(base.Ui64(v30)>>(uint(int64(32))%64))))
	v40 = v28 + int32(8)
	if base.Ui32(v40) <= base.Ui32(v24) {
		v27 = v38
		v28 = v40
		goto L5
	} else {
		goto L7
	}
L6:
	;
	v43 = v38
	goto L4
L7:
	;
	goto L6
L8:
	;
	v50 = base.I64_extend_i32_u(v43)
	v52 = base.I64_div_u_s(l3-base.I64_extend_i32_u(base.B2i32(l3 != int64(0)))+v50, v50)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1316, 4)))
	v55 = v53 + int32(168)
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4)))
	if base.Ui32(v59) <= base.Ui32(v60) {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	goto L10
L10:
	;
	m.G0 = v12 + int32(16)
	return
L11:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1404, 4)))
	if base.Ui32(v87) < base.Ui32(v88) {
		goto L21
	} else {
		goto L22
	}
L12:
	;
	v63 = int32(0)
	v64 = v59
	goto L15
L13:
	;
	goto L14
L14:
	;
	v87 = int32(-1)
	goto L11
L15:
	;
	v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 8)))
	if v67 != int64(0) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	goto L14
L17:
	;
	v87 = base.I32_wrap_i64(base.I64_ctz(v67)) + v63
	goto L11
L18:
	;
	goto L19
L19:
	;
	v76 = v64 + int32(8)
	if base.Ui32(v76) <= base.Ui32(v60) {
		v63 = v63 - int32(-64)
		v64 = v76
		goto L15
	} else {
		goto L20
	}
L20:
	;
	goto L16
L21:
	;
	v94 = v87
	v95, v95__h = v6, v6__h
	goto L24
L22:
	;
	v199 = float64(0)
	goto L23
L23:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v199
	goto L10
L24:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1296, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+v94<<(uint(int32(2))%32))), 0, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 88, 4)))
	m.T0[v105].(func(*base.Module, int32, int32, int32, int64))(m, v12, v103, l2, v52)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = base.Simd_p_f64x2_extract_lane(v110, v110__h, int32(1))
	v199 = base.Simd_p_f64x2_extract_lane(v110, v110__h, int32(0))
	goto L23
L26:
	;
	return
L27:
	;
	v110, v110__h = base.Simd_p_fx653(m, v12, v95, v95__h)
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1316, 4)))
	v113 = v111 + int32(168)
	v118 = int32(-1)
	v120 = v94 + int32(1)
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 16, 4)))
	if base.Ui32(v121) <= base.Ui32(v120) {
		v173 = v118
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1404, 4)))
	if base.Ui32(v182) < base.Ui32(v183) {
		v94 = v182
		v95, v95__h = v110, v110__h
		goto L24
	} else {
		goto L41
	}
L29:
	;
	v182 = v173
	goto L28
L30:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
	v128 = v123 + int32(base.Ui32(v120)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v129 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 8)))
	v133 = v129 & (int64(-1) << (uint(base.I64_extend_i32_u(v120)) % 64))
	if v133 == int64(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 4, 4)))
	v139 = v128 + int32(8)
	v140 = v120
	goto L34
L32:
	;
	goto L33
L33:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v133)>>(uint(base.I64_extend_i32_u(v120&int32(63)))%64)))&int32(1) != 0 {
		goto L38
	} else {
		goto L39
	}
L34:
	;
	if base.Ui32(v136) < base.Ui32(v139) {
		v173 = v118
		goto L29
	} else {
		goto L36
	}
L35:
	;
	v182 = base.I32_wrap_i64(base.I64_ctz(v148)) | v147&int32(-64)
	goto L28
L36:
	;
	v147 = v140 - int32(-64)
	v148 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 8)))
	if v148 == int64(0) {
		v139 = v139 + int32(8)
		v140 = v147
		goto L34
	} else {
		goto L37
	}
L37:
	;
	goto L35
L38:
	;
	v182 = v120
	goto L28
L39:
	;
	goto L40
L40:
	;
	v173 = base.I32_wrap_i64(base.I64_ctz(v133)) | v120&int32(-64)
	goto L29
L41:
	;
	goto L25
}
func F__ZN12ha_partition15end_bulk_updateEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int64
	_ = v5
	var v11, v11__h uint64
	_, _ = v11, v11__h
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
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v43, v43__h uint64
	_, _ = v43, v43__h
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int64
	_ = v55
	var v56 int64
	_ = v56
	var v57 int64
	_ = v57
	var v58 int64
	_ = v58
	var v59 int64
	_ = v59
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v72 int64
	_ = v72
	var v78 int32
	_ = v78
	var v79 int64
	_ = v79
	var v80 int64
	_ = v80
	var v82 int64
	_ = v82
	var v83 int64
	_ = v83
	var v85 int64
	_ = v85
	var v86 int64
	_ = v86
	var v88 int64
	_ = v88
	var v89 int64
	_ = v89
	var v91 int64
	_ = v91
	var v92 int64
	_ = v92
	var v95 int64
	_ = v95
	var v96 int64
	_ = v96
	var v97 int64
	_ = v97
	var v98 int64
	_ = v98
	var v99 int64
	_ = v99
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	v5 = int64(0)
	v11, v11__h = 0x0, 0x0
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v19 = v17
	v20 = v14 + int32(4)
	v21 = int32(0)
	goto L1
L1:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 136, 4)))
	v33 = m.T0[v32].(func(*base.Module, int32) int32)(m, v19)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1056, 8))) = int64(0)
	v43, v43__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(1040), v43, v43__h)
	base.Simd_p_v128_store(m, l0, int32(1024), v11, v11__h)
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1656, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v52 = int32(0)
	v55 = v5
	v56 = v5
	v57 = v5
	v58 = v5
	v59 = v5
	goto L9
L3:
	;
	return int32(0)
L4:
	;
	if v33 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v37 = v33
	goto L7
L6:
	;
	v37 = v21
	goto L7
L7:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	if v38 != 0 {
		v19 = v38
		v20 = v20 + int32(4)
		v21 = v37
		goto L1
	} else {
		goto L8
	}
L8:
	;
	goto L2
L9:
	;
	v64 = v52 + v49
	v66 = v52 >> (uint(int32(2)) % 32)
	v72 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+int32(base.Ui32(v66)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v72)>>(uint(base.I64_extend_i32_u(v66))%64))&int64(1)) != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	return v37
L11:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	v79 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 1024, 8)))
	v80 = v79 + v59
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 8))) = v80
	v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 1032, 8)))
	v83 = v82 + v58
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 8))) = v83
	v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 1040, 8)))
	v86 = v85 + v57
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1040, 8))) = v86
	v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 1048, 8)))
	v89 = v88 + v56
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048, 8))) = v89
	v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 1056, 8)))
	v92 = v91 + v55
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1056, 8))) = v92
	v95 = v92
	v96 = v89
	v97 = v86
	v98 = v83
	v99 = v80
	goto L13
L12:
	;
	v95 = v55
	v96 = v56
	v97 = v57
	v98 = v58
	v99 = v59
	goto L13
L13:
	;
	v100 = int32(4)
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+v100)), 0, 4)))
	if v104 != 0 {
		v52 = v52 + v100
		v55 = v95
		v56 = v96
		v57 = v97
		v58 = v98
		v59 = v99
		goto L9
	} else {
		goto L14
	}
L14:
	;
	goto L10
}
func F__ZN12ha_partition15index_next_sameEPhPKhj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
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
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 32, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 3516, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 3516, 4))) = v7 - int32(1)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1456, 4)))
	if v12 != int32(3) {
		v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1471, 1))))
		if v15 == int32(0) {
			v19 = F__ZN12ha_partition21handle_unordered_nextEPhb(m, l0, l1, int32(1))
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return int32(0)
			} else {
				return v19
			}
		} else {
			v25 = F__ZN12ha_partition19handle_ordered_nextEPhb(m, l0, l1, int32(1))
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return int32(0)
			} else {
				v27 = v25
				return v27
			}
		}
	} else {
		v27 = int32(131)
		return v27
	}
}
func F__ZN12ha_partition17rename_partitionsEPKc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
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
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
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
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v193 int32
	_ = v193
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v318 int32
	_ = v318
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v356 int32
	_ = v356
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v367 int32
	_ = v367
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v381 int32
	_ = v381
	var v385 int32
	_ = v385
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	v3 = int32(0)
	v21 = m.G0
	v23 = v21 - int32(1056)
	m.G0 = v23
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 332, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 24, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 36, 4)))
	if v28 == v3 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v198 = int32(1)
	if base.Ui32(v27) <= base.Ui32(v198) {
		goto L47
	} else {
		goto L48
	}
L2:
	;
	v31 = int32(1)
	if base.Ui32(v26) <= base.Ui32(v31) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v35 = int32(1)
	if base.Ui32(v26) <= base.Ui32(v35) {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	v34 = v31
	goto L7
L6:
	;
	v34 = v26
	goto L7
L7:
	;
	v178 = v3
	v182 = v3
	v193 = v34
	goto L1
L8:
	;
	v38 = v35
	goto L10
L9:
	;
	v38 = v26
	goto L10
L10:
	;
	v43 = v3
	v47 = v3
	v48 = v25 + int32(28)
	v53 = v3
	goto L11
L11:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1470, 1))))
	if v63 == int32(1) {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	F__Z12ddl_log_syncv(m)
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L19
	} else {
		goto L46
	}
L13:
	;
	v172 = v53 + int32(1)
	if v172 != v28 {
		v43 = v153
		v47 = v157
		v48 = v61
		v53 = v172
		goto L11
	} else {
		goto L45
	}
L14:
	;
	v75 = v43
	v76 = v47 << (uint(int32(2)) % 32)
	v84 = v62 + int32(4)
	v88 = v38
	goto L17
L15:
	;
	goto L16
L16:
	;
	v125 = int32(1)
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1308, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+v47<<(uint(int32(2))%32))), 0, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 56, 4)))
	v136 = F__Z21create_partition_namePcmPKcS1_jb(m, v23, int32(513), l1, v133, int32(0), v125)
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L19
	} else {
		goto L33
	}
L17:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1308, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+v76)), 0, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 4, 4)))
	v102 = F__Z24create_subpartition_namePcmPKcRK19Lex_ident_partitionS4_j(m, v23, int32(513), l1, v62+int32(56), v98+int32(56), int32(0))
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v153 = v120
	v157 = v47 + v38
	goto L13
L19:
	;
	return int32(0)
L20:
	;
	if v102 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v108 = v75
	goto L23
L22:
	;
	v108 = v102
	goto L23
L23:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 620, 4)))
	v111 = m.T0[v110].(func(*base.Module, int32, int32) int32)(m, v95, v23)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L19
	} else {
		goto L25
	}
L24:
	;
	v124 = v88 - int32(1)
	if v124 != 0 {
		v75 = v120
		v76 = v76 + int32(4)
		v84 = v97
		v88 = v124
		goto L17
	} else {
		goto L31
	}
L25:
	;
	if v111 != 0 {
		v120 = v111
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 64, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
	v115 = F__Z23ddl_log_increment_phasej(m, v114)
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L19
	} else {
		goto L27
	}
L27:
	;
	if v115 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v120 = int32(1)
	goto L24
L29:
	;
	goto L30
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 64, 4))) = int32(0)
	v120 = v108
	goto L24
L31:
	;
	goto L18
L32:
	;
	v153 = v149
	v157 = v47 + v125
	goto L13
L33:
	;
	if v136 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v149 = v136
	goto L32
L35:
	;
	goto L36
L36:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 620, 4)))
	v140 = m.T0[v139].(func(*base.Module, int32, int32) int32)(m, v131, v23)
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L19
	} else {
		goto L37
	}
L37:
	;
	if v140 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v149 = v140
	goto L32
L39:
	;
	goto L40
L40:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 64, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
	v144 = F__Z23ddl_log_increment_phasej(m, v143)
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L19
	} else {
		goto L41
	}
L41:
	;
	if v144 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v149 = int32(1)
	goto L32
L43:
	;
	goto L44
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 64, 4))) = int32(0)
	v149 = v43
	goto L32
L45:
	;
	goto L12
L46:
	;
	v178 = v153
	v182 = v157
	v193 = v38
	goto L1
L47:
	;
	v201 = v198
	goto L49
L48:
	;
	v201 = v27
	goto L49
L49:
	;
	v204 = int32(0)
	v208 = v178
	v212 = v182
	v215 = v204
	v218 = v204
	v225 = v25 + int32(16)
	goto L50
L50:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4)))
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4)))
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 84, 4)))
	switch v228 - int32(2) {
	case 0, 5:
		goto L53
	default:
		goto L54
	}
L51:
	;
	F__Z12ddl_log_syncv(m)
	mBase = m.M
	v404 = m.ExcPending
	if v404 != 0 {
		goto L19
	} else {
		goto L113
	}
L52:
	;
	v401 = v215 + int32(1)
	if v401 != v201 {
		v208 = v381
		v212 = v385
		v215 = v401
		v218 = v26<<(uint(int32(2))%32) + v218
		v225 = v226
		goto L50
	} else {
		goto L112
	}
L53:
	;
	v235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1470, 1))))
	if v235 == int32(1) {
		goto L57
	} else {
		goto L58
	}
L54:
	;
	if v28 == int32(0) {
		v381 = v208
		v385 = v212
		goto L52
	} else {
		goto L55
	}
L55:
	;
	if v228 != int32(8) {
		v381 = v208
		v385 = v212
		goto L52
	} else {
		goto L56
	}
L56:
	;
	goto L53
L57:
	;
	v239 = v227 + int32(56)
	v244 = v208
	v248 = v212
	v250 = v218
	v255 = v193
	v257 = v227 + int32(4)
	goto L60
L58:
	;
	goto L59
L59:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 56, 4)))
	v327 = F__Z21create_partition_namePcmPKcS1_jb(m, v23, int32(513), l1, v324, int32(0), int32(1))
	mBase = m.M
	v328 = m.ExcPending
	if v328 != 0 {
		goto L19
	} else {
		goto L88
	}
L60:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 0, 4)))
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 4, 4)))
	v266 = v264 + int32(56)
	v268 = F__Z24create_subpartition_namePcmPKcRK19Lex_ident_partitionS4_j(m, v23, int32(513), l1, v239, v266, int32(0))
	mBase = m.M
	v269 = m.ExcPending
	if v269 != 0 {
		goto L19
	} else {
		goto L62
	}
L61:
	;
	v381 = v318
	v385 = v296
	goto L52
L62:
	;
	if v268 != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v270 = v268
	goto L65
L64:
	;
	v270 = v244
	goto L65
L65:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 84, 4)))
	if v271 != int32(7) {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4)))
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297+v250)), 0, 4)))
	v304 = F__Z24create_subpartition_namePcmPKcRK19Lex_ident_partitionS4_j(m, v23+int32(528), int32(513), l1, v239, v266, int32(1))
	mBase = m.M
	v305 = m.ExcPending
	if v305 != 0 {
		goto L19
	} else {
		goto L76
	}
L67:
	;
	v295 = v270
	v296 = v248
	goto L66
L68:
	;
	goto L69
L69:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1308, 4)))
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274+v248<<(uint(int32(2))%32))), 0, 4)))
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 4)))
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 620, 4)))
	v281 = m.T0[v280].(func(*base.Module, int32, int32) int32)(m, v278, v23)
	mBase = m.M
	v282 = m.ExcPending
	if v282 != 0 {
		goto L19
	} else {
		goto L71
	}
L70:
	;
	F__Z12ddl_log_syncv(m)
	mBase = m.M
	v294 = m.ExcPending
	if v294 != 0 {
		goto L19
	} else {
		goto L75
	}
L71:
	;
	if v281 != 0 {
		v290 = v281
		goto L70
	} else {
		goto L72
	}
L72:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 64, 4)))
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4)))
	v285 = F__Z23ddl_log_increment_phasej(m, v284)
	mBase = m.M
	v286 = m.ExcPending
	if v286 != 0 {
		goto L19
	} else {
		goto L73
	}
L73:
	;
	if v285 == int32(0) {
		v290 = v270
		goto L70
	} else {
		goto L74
	}
L74:
	;
	v290 = int32(1)
	goto L70
L75:
	;
	v295 = v290
	v296 = v248 + int32(1)
	goto L66
L76:
	;
	if v304 != 0 {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v306 = v304
	goto L79
L78:
	;
	v306 = v295
	goto L79
L79:
	;
	v309 = F__ZN7handler15ha_rename_tableEPKcS1_(m, v299, v23+int32(528), v23)
	mBase = m.M
	v310 = m.ExcPending
	if v310 != 0 {
		goto L19
	} else {
		goto L81
	}
L80:
	;
	v322 = v255 - int32(1)
	if v322 != 0 {
		v244 = v318
		v248 = v296
		v250 = v250 + int32(4)
		v255 = v322
		v257 = v263
		goto L60
	} else {
		goto L87
	}
L81:
	;
	if v309 != 0 {
		v318 = v309
		goto L80
	} else {
		goto L82
	}
L82:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 64, 4)))
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 4)))
	v313 = F__Z23ddl_log_increment_phasej(m, v312)
	mBase = m.M
	v314 = m.ExcPending
	if v314 != 0 {
		goto L19
	} else {
		goto L83
	}
L83:
	;
	if v313 != 0 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v318 = int32(1)
	goto L80
L85:
	;
	goto L86
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 64, 4))) = int32(0)
	v318 = v306
	goto L80
L87:
	;
	goto L61
L88:
	;
	if v327 != 0 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v381 = v327
	v385 = v212
	goto L52
L90:
	;
	goto L91
L91:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 56, 4)))
	v333 = int32(1)
	v335 = F__Z21create_partition_namePcmPKcS1_jb(m, v23+int32(528), int32(513), l1, v332, v333, v333)
	mBase = m.M
	v336 = m.ExcPending
	if v336 != 0 {
		goto L19
	} else {
		goto L92
	}
L92:
	;
	if v335 != 0 {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v381 = v335
	v385 = v212
	goto L52
L94:
	;
	goto L95
L95:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 84, 4)))
	if v337 != int32(7) {
		goto L97
	} else {
		goto L98
	}
L96:
	;
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4)))
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363+v215<<(uint(int32(2))%32))), 0, 4)))
	v370 = F__ZN7handler15ha_rename_tableEPKcS1_(m, v367, v23+int32(528), v23)
	mBase = m.M
	v371 = m.ExcPending
	if v371 != 0 {
		goto L19
	} else {
		goto L106
	}
L97:
	;
	v361 = v208
	v362 = v212
	goto L96
L98:
	;
	goto L99
L99:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1308, 4)))
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340+v212<<(uint(int32(2))%32))), 0, 4)))
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 4)))
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 620, 4)))
	v347 = m.T0[v346].(func(*base.Module, int32, int32) int32)(m, v344, v23)
	mBase = m.M
	v348 = m.ExcPending
	if v348 != 0 {
		goto L19
	} else {
		goto L101
	}
L100:
	;
	F__Z12ddl_log_syncv(m)
	mBase = m.M
	v360 = m.ExcPending
	if v360 != 0 {
		goto L19
	} else {
		goto L105
	}
L101:
	;
	if v347 != 0 {
		v356 = v347
		goto L100
	} else {
		goto L102
	}
L102:
	;
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 64, 4)))
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 4)))
	v351 = F__Z23ddl_log_increment_phasej(m, v350)
	mBase = m.M
	v352 = m.ExcPending
	if v352 != 0 {
		goto L19
	} else {
		goto L103
	}
L103:
	;
	if v351 == int32(0) {
		v356 = v208
		goto L100
	} else {
		goto L104
	}
L104:
	;
	v356 = int32(1)
	goto L100
L105:
	;
	v361 = v356
	v362 = v212 + int32(1)
	goto L96
L106:
	;
	if v370 != 0 {
		v381 = v370
		v385 = v362
		goto L52
	} else {
		goto L107
	}
L107:
	;
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 64, 4)))
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 0, 4)))
	v374 = F__Z23ddl_log_increment_phasej(m, v373)
	mBase = m.M
	v375 = m.ExcPending
	if v375 != 0 {
		goto L19
	} else {
		goto L108
	}
L108:
	;
	if v374 != 0 {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v381 = int32(1)
	v385 = v362
	goto L52
L110:
	;
	goto L111
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 64, 4))) = int32(0)
	v381 = v361
	v385 = v362
	goto L52
L112:
	;
	goto L51
L113:
	;
	m.G0 = v23 + int32(1056)
	return v381
}
func F__ZN12ha_partition18get_auto_incrementEyyyPyS0_(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v9 int64
	_ = v9
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v36 int64
	_ = v36
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int64
	_ = v47
	var v55 int32
	_ = v55
	var v57 int64
	_ = v57
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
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
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int64
	_ = v86
	var v95 int32
	_ = v95
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v147 int64
	_ = v147
	var v151 int64
	_ = v151
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v165 int32
	_ = v165
	var v166 int64
	_ = v166
	var v191 int32
	_ = v191
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v264 int64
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
	var v282 int32
	_ = v282
	v9 = int64(0)
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = v9
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 696, 4)))
	if v21 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v15 + int32(16)
	return
L2:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8))) = int64(0)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v28 = v27
	v34 = v24 + int32(4)
	v36 = v9
	goto L5
L3:
	;
	goto L4
L4:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v64 != 0 {
		goto L19
	} else {
		goto L20
	}
L5:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 376, 4)))
	m.T0[v44].(func(*base.Module, int32, int64, int64, int64, int32, int32))(m, v28, l1, l2, int64(1), v15, v15+int32(8))
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = v57
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = int64(1)
	goto L1
L7:
	;
	return
L8:
	;
	v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8)))
	if v47 == int64(-1) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = int64(-1)
	F__Z15sql_print_errorPKcz(m, int32(8616957), int32(0))
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L7
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	if base.Ui64(v47) < base.Ui64(v36) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L1
L13:
	;
	v57 = v36
	goto L15
L14:
	;
	v57 = v47
	goto L15
L15:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	if v58 != 0 {
		v28 = v58
		v34 = v34 + int32(4)
		v36 = v57
		goto L5
	} else {
		goto L16
	}
L16:
	;
	goto L6
L17:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1576, 4)))
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 1))))
	if v70 == int32(1) {
		goto L24
	} else {
		goto L25
	}
L18:
	;
	goto L17
L19:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 32, 4)))
	if v65 != 0 {
		v68 = v65
		goto L18
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v67 = F__current_thd(m)
	mBase = m.M
	v68 = v67
	goto L18
L22:
	;
	goto L21
L23:
	;
	v233 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1501, 1))))
	if v233 != 0 {
		goto L59
	} else {
		goto L60
	}
L24:
	;
	v74 = l0 + int32(1552)
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4)))
	if base.Ui32(v78) <= base.Ui32(v79) {
		goto L28
	} else {
		goto L29
	}
L25:
	;
	goto L26
L26:
	;
	v219 = F__ZN12ha_partition4infoEj(m, l0, int32(64))
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L7
	} else {
		goto L58
	}
L27:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v107) <= base.Ui32(v106) {
		goto L23
	} else {
		goto L37
	}
L28:
	;
	v82 = int32(0)
	v83 = v78
	goto L31
L29:
	;
	goto L30
L30:
	;
	v106 = int32(-1)
	goto L27
L31:
	;
	v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 8)))
	if v86 != int64(0) {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	goto L30
L33:
	;
	v106 = base.I32_wrap_i64(base.I64_ctz(v86)) + v82
	goto L27
L34:
	;
	goto L35
L35:
	;
	v95 = v83 + int32(8)
	if base.Ui32(v95) <= base.Ui32(v79) {
		v82 = v82 - int32(-64)
		v83 = v95
		goto L31
	} else {
		goto L36
	}
L36:
	;
	goto L32
L37:
	;
	v115 = v106
	goto L38
L38:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+v115<<(uint(int32(2))%32))), 0, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 368, 4)))
	v128 = m.T0[v127].(func(*base.Module, int32) int32)(m, v125)
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L7
	} else {
		goto L40
	}
L39:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1576, 4)))
	v204 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 4, 1))) = uint8(v204)
	goto L26
L40:
	;
	if v128 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v136 = int32(-1)
	v138 = v115 + int32(1)
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 16, 4)))
	if base.Ui32(v139) <= base.Ui32(v138) {
		v191 = v136
		goto L45
	} else {
		goto L46
	}
L42:
	;
	goto L43
L43:
	;
	goto L39
L44:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v200) < base.Ui32(v201) {
		v115 = v200
		goto L38
	} else {
		goto L57
	}
L45:
	;
	v200 = v191
	goto L44
L46:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	v146 = v141 + int32(base.Ui32(v138)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v147 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 8)))
	v151 = v147 & (int64(-1) << (uint(base.I64_extend_i32_u(v138)) % 64))
	if v151 == int64(0) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4)))
	v157 = v146 + int32(8)
	v158 = v138
	goto L50
L48:
	;
	goto L49
L49:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v151)>>(uint(base.I64_extend_i32_u(v138&int32(63)))%64)))&int32(1) != 0 {
		goto L54
	} else {
		goto L55
	}
L50:
	;
	if base.Ui32(v154) < base.Ui32(v157) {
		v191 = v136
		goto L45
	} else {
		goto L52
	}
L51:
	;
	v200 = base.I32_wrap_i64(base.I64_ctz(v166)) | v165&int32(-64)
	goto L44
L52:
	;
	v165 = v158 - int32(-64)
	v166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 8)))
	if v166 == int64(0) {
		v157 = v157 + int32(8)
		v158 = v165
		goto L50
	} else {
		goto L53
	}
L53:
	;
	goto L51
L54:
	;
	v200 = v138
	goto L44
L55:
	;
	goto L56
L56:
	;
	v191 = base.I32_wrap_i64(base.I64_ctz(v151)) | v138&int32(-64)
	goto L45
L57:
	;
	goto L23
L58:
	;
	goto L23
L59:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1576, 4)))
	v264 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = v264
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1576, 4)))
	v267 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 40, 8))) = v267 + l2*l3
	v271 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1500, 1))))
	if v271 != int32(1) {
		goto L69
	} else {
		goto L70
	}
L60:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 552, 4)))
	if v235 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1576, 4)))
	v241 = F___pthread_mutex_lock(m, v238+int32(8))
	mBase = m.M
	v242 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1500, 1))) = uint8(v242)
	v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1501, 1))))
	if v244 != 0 {
		goto L59
	} else {
		goto L64
	}
L62:
	;
	goto L63
L63:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 48, 4)))
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 4, 4)))
	if v246 == int32(5) {
		goto L59
	} else {
		goto L65
	}
L64:
	;
	goto L63
L65:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467628, 0, 4)))
	if v250 == int32(1) {
		goto L59
	} else {
		goto L66
	}
L66:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 9620, 4)))
	if v253 == int32(2) {
		goto L59
	} else {
		goto L67
	}
L67:
	;
	v256 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 1906, 1))))
	if v256&int32(4) == int32(0) {
		goto L59
	} else {
		goto L68
	}
L68:
	;
	v261 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1501, 1))) = uint8(v261)
	goto L59
L69:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = l3
	goto L1
L70:
	;
	v274 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1501, 1))))
	if v274&int32(1) != 0 {
		goto L69
	} else {
		goto L71
	}
L71:
	;
	v277 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1500, 1))) = uint8(v277)
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1576, 4)))
	v282 = F___pthread_mutex_unlock(m, v279+int32(8))
	mBase = m.M
	goto L69
}
func F__ZN12ha_partition18setup_engine_arrayEP11st_mem_rootP10handlerton(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v127 int32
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
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v180 int32
	_ = v180
	var v198 int32
	_ = v198
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 4)))
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 1))))
	v15 = l0 + int32(1256)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	v19 = F_alloc_root(m, v15, v16<<(uint(int32(2))%32))
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1292, 4))) = v19
	if v19 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(1)
L4:
	;
	goto L5
L5:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if v28 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	F_free_root(m, v15, int32(1))
	mBase = m.M
	v222 = m.ExcPending
	if v222 != 0 {
		goto L1
	} else {
		goto L47
	}
L7:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	v102 = v98<<(uint(int32(2))%32) + int32(4)
	v103 = F_alloc_root(m, l1, v102)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L1
	} else {
		goto L22
	}
L8:
	;
	v32 = v13 & int32(255)
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 1))))
	if v32 == v33 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	F__Z18plugin_unlock_listP3THDPP13st_plugin_intm(m, v54, v83)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L1
	} else {
		goto L20
	}
L10:
	;
	v40 = int32(0)
	v42 = int32(13)
	goto L13
L11:
	;
	v74 = v19
	v77 = v28
	goto L12
L12:
	;
	F__Z18plugin_unlock_listP3THDPP13st_plugin_intm(m, v74, v77)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L1
	} else {
		goto L19
	}
L13:
	;
	v49 = F__Z14ha_lock_engineP3THDPK10handlerton(m, int32(0), l2)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L1
	} else {
		goto L15
	}
L14:
	;
	v74 = v54
	v77 = v59
	goto L12
L15:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1292, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v40)), 0, 4))) = v49
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1292, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+v40)), 0, 4)))
	if v56 == int32(0) {
		goto L9
	} else {
		goto L16
	}
L16:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v59) <= base.Ui32(v42-int32(12)) {
		goto L7
	} else {
		goto L17
	}
L17:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v12)), 0, 1))))
	if v68 == v32 {
		v40 = v40 + int32(4)
		v42 = v42 + int32(1)
		goto L13
	} else {
		goto L18
	}
L18:
	;
	goto L14
L19:
	;
	goto L6
L20:
	;
	goto L6
L21:
	;
	if v198 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4))) = v103
	if v103 == int32(0) {
		v198 = int32(1)
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1300, 4))) = v109
	if v102 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	base.MemoryFill(m, v103, int32(0), v102)
	goto L26
L25:
	;
	goto L26
L26:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if v113 != 0 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v198 = v180
	goto L21
L28:
	;
	v118 = int32(0)
	v121 = int32(0)
	goto L31
L29:
	;
	goto L30
L30:
	;
	v156 = int32(0)
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1292, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 36, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397896, 0, 4)))
	if v159 == v161 {
		goto L36
	} else {
		goto L37
	}
L31:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1292, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+v118)), 0, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 36, 4)))
	v132 = F__Z15get_new_handlerP11TABLE_SHAREP11st_mem_rootP10handlerton(m, v127, l1, v131)
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L1
	} else {
		goto L33
	}
L32:
	;
	goto L30
L33:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134+v118)), 0, 4))) = v132
	if v132 == int32(0) {
		v180 = int32(1)
		goto L27
	} else {
		goto L34
	}
L34:
	;
	v142 = v121 + int32(1)
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v142) < base.Ui32(v143) {
		v118 = v118 + int32(4)
		v121 = v142
		goto L31
	} else {
		goto L35
	}
L35:
	;
	goto L32
L36:
	;
	v163 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1484, 1))) = uint8(v163)
	v198 = int32(0)
	goto L21
L37:
	;
	goto L38
L38:
	;
	if v159 == int32(0) {
		v180 = v156
		goto L27
	} else {
		goto L39
	}
L39:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 84, 4)))
	switch v168 - int32(10) {
	case 0:
		goto L40
	default:
		v180 = v156
		goto L27
	case 2:
		goto L41
	}
L40:
	;
	v174 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1486, 1))) = uint8(v174)
	v180 = v156
	goto L27
L41:
	;
	v171 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1485, 1))) = uint8(v171)
	v198 = int32(0)
	goto L21
L42:
	;
	return int32(0)
L43:
	;
	goto L44
L44:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1292, 4)))
	if v203 == int32(0) {
		goto L6
	} else {
		goto L45
	}
L45:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	F__Z18plugin_unlock_listP3THDPP13st_plugin_intm(m, v203, v206)
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L1
	} else {
		goto L46
	}
L46:
	;
	goto L6
L47:
	;
	v223 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1292, 4))) = v223
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 4))) = v223
	return int32(1)
}
func F__ZN12ha_partition19create_handler_fileEPKc(m *base.Module, l0 int32, l1 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v108 int32
	_ = v108
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v167 int32
	_ = v167
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v282 int32
	_ = v282
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v294 int32
	_ = v294
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v306 int32
	_ = v306
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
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
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v367 int32
	_ = v367
	var v372 int32
	_ = v372
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v391 int32
	_ = v391
	var v396 int32
	_ = v396
	var v402 int32
	_ = v402
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v427 int32
	_ = v427
	var v431 int32
	_ = v431
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v444 int32
	_ = v444
	var v446 int32
	_ = v446
	var v451 int32
	_ = v451
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v459 int32
	_ = v459
	var v463 int32
	_ = v463
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v480 int32
	_ = v480
	var v482 int32
	_ = v482
	var v498 int32
	_ = v498
	var v526 int32
	_ = v526
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v536, v536__h uint64
	_, _ = v536, v536__h
	var v550, v550__h uint64
	_, _ = v550, v550__h
	var v551, v551__h uint64
	_, _ = v551, v551__h
	var v555 int32
	_ = v555
	var v558, v558__h uint64
	_, _ = v558, v558__h
	var v563 int32
	_ = v563
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v579 int32
	_ = v579
	var v595 int32
	_ = v595
	var v596 int32
	_ = v596
	var v600 int32
	_ = v600
	var v604 int32
	_ = v604
	var v629 int32
	_ = v629
	var v630 int32
	_ = v630
	var v631 int32
	_ = v631
	var v637 int32
	_ = v637
	var v638 int32
	_ = v638
	var v642 int32
	_ = v642
	var v643 int32
	_ = v643
	var v645 int32
	_ = v645
	var v646 int32
	_ = v646
	var v652 int32
	_ = v652
	var v653 int32
	_ = v653
	var v657 int32
	_ = v657
	var v659 int32
	_ = v659
	var v665 int32
	_ = v665
	v3 = int32(0)
	v23 = m.G0
	v25 = v23 - int32(1552)
	m.G0 = v25
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v29 = v27 + int32(16)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 4)))
	if v30 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v25 + int32(1552)
	return v665
L2:
	;
	v41 = v3
	v42 = v3
	v43 = v3
	v44 = v29
	goto L5
L3:
	;
	v179 = v3
	v180 = v3
	goto L4
L4:
	;
	v191 = int32(3)
	v193 = int32(2)
	v196 = v180 + v191
	v199 = int32(base.Ui32(v179+v191)>>(uint(v193)%32)) + int32(base.Ui32(v196)>>(uint(v193)%32))
	v201 = v199 + int32(4)
	v203 = v201 << (uint(v193) % 32)
	v205 = F_my_malloc(m, v203, int32(32))
	mBase = m.M
	v206 = m.ExcPending
	if v206 != 0 {
		goto L10
	} else {
		goto L27
	}
L5:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 84, 4)))
	if base.Ui32(int32(6)) < base.Ui32(v55) {
		v154 = v41
		v155 = v42
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v179 = v154
	v180 = v155
	goto L4
L7:
	;
	v167 = v43 + int32(1)
	if v167 != v30 {
		v41 = v154
		v42 = v155
		v43 = v167
		v44 = v53
		goto L5
	} else {
		goto L26
	}
L8:
	;
	if int32(1)<<(uint(v55)%32)&int32(73) == int32(0) {
		v154 = v41
		v155 = v42
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v64 = int32(1)
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 56, 4)))
	v67 = F__Z23error_if_mysql50_prefixPKcj(m, v65, int32(1567))
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	return int32(0)
L11:
	;
	if v67 != 0 {
		v665 = v64
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 56, 4)))
	v74 = F__Z21tablename_to_filenamePKcPcm(m, v71, v25+int32(528))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L10
	} else {
		goto L13
	}
L13:
	;
	if v74 == int32(0) {
		v665 = v64
		goto L1
	} else {
		goto L14
	}
L14:
	;
	v80 = F_strlen(m, v25+int32(528))
	mBase = m.M
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1470, 1))))
	if v81 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v84 = int32(1)
	v154 = v80 + v41 + v84
	v155 = v42 + v84
	goto L7
L16:
	;
	goto L17
L17:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 332, 4)))
	if v90 == int32(0) {
		v154 = v41
		v155 = v42
		goto L7
	} else {
		goto L18
	}
L18:
	;
	v100 = v54 + int32(4)
	v101 = int32(0)
	v108 = v41
	goto L19
L19:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 4, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 56, 4)))
	v124 = F__Z23error_if_mysql50_prefixPKcj(m, v122, int32(1567))
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L10
	} else {
		goto L21
	}
L20:
	;
	v154 = v137
	v155 = v139 + v42
	goto L7
L21:
	;
	if v124 != 0 {
		v665 = v64
		goto L1
	} else {
		goto L22
	}
L22:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 56, 4)))
	v129 = F__Z21tablename_to_filenamePKcPcm(m, v126, v25+int32(16))
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L10
	} else {
		goto L23
	}
L23:
	;
	if v129 == int32(0) {
		v665 = v64
		goto L1
	} else {
		goto L24
	}
L24:
	;
	v135 = F_strlen(m, v25+int32(16))
	mBase = m.M
	v137 = v135 + (v80 + int32(5) + v108)
	v139 = v101 + int32(1)
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 332, 4)))
	if base.Ui32(v139) < base.Ui32(v141) {
		v100 = v120
		v101 = v139
		v108 = v137
		goto L19
	} else {
		goto L25
	}
L25:
	;
	goto L20
L26:
	;
	goto L6
L27:
	;
	if v205 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v665 = int32(1)
	goto L1
L29:
	;
	goto L30
L30:
	;
	v211 = v205 + int32(12)
	v214 = v211 + v196&int32(-4)
	if v30 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v222 = v211
	v224 = v214 + int32(4)
	v232 = v29
	v235 = v3
	goto L34
L32:
	;
	goto L33
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 8, 4))) = v180
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4))) = v201
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4))) = v179
	v526 = v201 & int32(-4)
	v529 = v205
	v530 = v526
	v536, v536__h = 0x0, 0x0
	goto L99
L34:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 4, 4)))
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 84, 4)))
	if base.Ui32(int32(6)) < base.Ui32(v241) {
		v480 = v222
		v482 = v224
		goto L36
	} else {
		goto L37
	}
L35:
	;
	goto L33
L36:
	;
	v498 = v235 + int32(1)
	if v498 != v30 {
		v222 = v480
		v224 = v482
		v232 = v239
		v235 = v498
		goto L34
	} else {
		goto L98
	}
L37:
	;
	if int32(1)<<(uint(v241)%32)&int32(73) == int32(0) {
		v480 = v222
		v482 = v224
		goto L36
	} else {
		goto L38
	}
L38:
	;
	v250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1470, 1))))
	if v250 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 56, 4)))
	v256 = F__Z21tablename_to_filenamePKcPcm(m, v253, v25+int32(528))
	mBase = m.M
	v257 = m.ExcPending
	if v257 != 0 {
		goto L10
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 332, 4)))
	if v383 == int32(0) {
		v480 = v222
		v482 = v224
		goto L36
	} else {
		goto L79
	}
L42:
	;
	v259 = v25 + int32(528)
	if (v224^v259)&int32(3) != 0 {
		goto L46
	} else {
		goto L47
	}
L43:
	;
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 80, 4)))
	if v375 != 0 {
		goto L76
	} else {
		goto L77
	}
L44:
	;
	v372 = v367
	goto L43
L45:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 1))) = uint8(v345)
	if v345&int32(255) == int32(0) {
		goto L70
	} else {
		goto L71
	}
L46:
	;
	v265 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 1))))
	v343 = v224
	v344 = v259
	v345 = v265
	goto L45
L47:
	;
	goto L48
L48:
	;
	if v259&int32(3) == int32(0) {
		v314 = v224
		v315 = v259
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 4)))
	v322 = int32(-2139062144)
	if (int32(16843008)-v319|v319)&v322 != v322 {
		v343 = v314
		v344 = v315
		v345 = v319
		goto L45
	} else {
		goto L66
	}
L50:
	;
	v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 1))) = uint8(v270)
	if v270 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v372 = v224
	goto L43
L52:
	;
	goto L53
L53:
	;
	v275 = v224 + int32(1)
	v277 = v25 + int32(529)
	if v277&int32(3) == int32(0) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v314 = v275
	v315 = v277
	goto L49
L55:
	;
	goto L56
L56:
	;
	v282 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 0, 1))) = uint8(v282)
	if v282 == int32(0) {
		v367 = v275
		goto L44
	} else {
		goto L57
	}
L57:
	;
	v287 = v224 + int32(2)
	v289 = v25 + int32(530)
	if v289&int32(3) == int32(0) {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v314 = v287
	v315 = v289
	goto L49
L59:
	;
	goto L60
L60:
	;
	v294 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 1))) = uint8(v294)
	if v294 == int32(0) {
		v367 = v287
		goto L44
	} else {
		goto L61
	}
L61:
	;
	v298 = int32(3)
	v299 = v224 + v298
	v301 = v25 + int32(531)
	if v301&v298 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v314 = v299
	v315 = v301
	goto L49
L63:
	;
	goto L64
L64:
	;
	v306 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 0, 1))) = uint8(v306)
	if v306 == int32(0) {
		v367 = v299
		goto L44
	} else {
		goto L65
	}
L65:
	;
	v314 = v224 + int32(4)
	v315 = v25 + int32(532)
	goto L49
L66:
	;
	v326 = v314
	v327 = v315
	v328 = v319
	goto L67
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 4))) = v328
	v331 = int32(4)
	v332 = v326 + v331
	v335 = v327 + v331
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 4)))
	v339 = int32(-2139062144)
	if (int32(16843008)-v336|v336)&v339 == v339 {
		v326 = v332
		v327 = v335
		v328 = v336
		goto L67
	} else {
		goto L69
	}
L68:
	;
	v343 = v332
	v344 = v335
	v345 = v336
	goto L45
L69:
	;
	goto L68
L70:
	;
	v372 = v343
	goto L43
L71:
	;
	goto L72
L72:
	;
	v356 = v344 + int32(1)
	v357 = v343
	goto L73
L73:
	;
	v358 = int32(1)
	v359 = v357 + v358
	v360 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 0, 1))) = uint8(v360)
	if v360 != 0 {
		v356 = v356 + v358
		v357 = v359
		goto L73
	} else {
		goto L75
	}
L74:
	;
	v367 = v359
	goto L44
L75:
	;
	goto L74
L76:
	;
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 84, 4)))
	v378 = v376
	goto L78
L77:
	;
	v378 = int32(0)
	goto L78
L78:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 1))) = uint8(v378)
	v480 = v222 + int32(1)
	v482 = v372 + int32(1)
	goto L36
L79:
	;
	v391 = int32(0)
	v396 = v224
	v402 = v240 + int32(4)
	goto L80
L80:
	;
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 0, 4)))
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 4, 4)))
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 56, 4)))
	v416 = F__Z21tablename_to_filenamePKcPcm(m, v413, v25+int32(528))
	mBase = m.M
	v417 = m.ExcPending
	if v417 != 0 {
		goto L10
	} else {
		goto L82
	}
L81:
	;
	v480 = v470 + v222
	v482 = v463
	goto L36
L82:
	;
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 56, 4)))
	v421 = F__Z21tablename_to_filenamePKcPcm(m, v418, v25+int32(16))
	mBase = m.M
	v422 = m.ExcPending
	if v422 != 0 {
		goto L10
	} else {
		goto L83
	}
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = int32(8913536)
	v427 = int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4))) = v25 + v427
	v431 = v25 + int32(528)
	v434 = m.G0
	v436 = v434 - v427
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 12, 4))) = v25
	if v431 != 0 {
		goto L85
	} else {
		goto L86
	}
L84:
	;
	v463 = v454 + int32(1)
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 80, 4)))
	if v465 != 0 {
		goto L94
	} else {
		goto L95
	}
L85:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 12, 4)))
	v439 = v396
	v440 = v431
	v441 = v438
	goto L88
L86:
	;
	v454 = v396
	goto L87
L87:
	;
	v459 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 1))) = uint8(v459)
	goto L84
L88:
	;
	v444 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 0, 1))) = uint8(v444)
	if v444 != 0 {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	v454 = v439
	goto L87
L90:
	;
	v446 = int32(1)
	v439 = v439 + v446
	v440 = v440 + v446
	goto L88
L91:
	;
	goto L92
L92:
	;
	v451 = v441 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 12, 4))) = v451
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 0, 4)))
	if v453 != 0 {
		v440 = v453
		v441 = v451
		goto L88
	} else {
		goto L93
	}
L93:
	;
	goto L89
L94:
	;
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 84, 4)))
	v467 = v466
	goto L96
L95:
	;
	v467 = int32(0)
	goto L96
L96:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391+v222)), 0, 1))) = uint8(v467)
	v470 = v391 + int32(1)
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 332, 4)))
	if base.Ui32(v470) < base.Ui32(v472) {
		v391 = v470
		v396 = v463
		v402 = v411
		goto L80
	} else {
		goto L97
	}
L97:
	;
	goto L81
L98:
	;
	goto L35
L99:
	;
	v551, v551__h = base.Simd_p_fx751(m, v529, v536, v536__h)
	v555 = v530 - int32(4)
	if v555 != 0 {
		v529 = v529 + int32(16)
		v530 = v555
		v536, v536__h = v551, v551__h
		goto L99
	} else {
		goto L101
	}
L100:
	;
	v558, v558__h = base.Simd_p_fx752(m, v551, v551__h)
	__sv1, __sv1__h = base.Simd_p_fx753(m, v558, v558__h)
	v563 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
	if v526 != v201 {
		goto L102
	} else {
		goto L103
	}
L101:
	;
	goto L100
L102:
	;
	v575 = v205 + v201<<(uint(int32(2))%32)&int32(-16)
	v576 = v563
	v579 = v199 - v526 + int32(4)
	goto L105
L103:
	;
	v604 = v563
	goto L104
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 4, 4))) = v604
	v629 = F_fn_format(m, v25+int32(1040), l1, int32(8953159), int32(8536183), int32(256))
	mBase = m.M
	v630 = m.ExcPending
	if v630 != 0 {
		goto L10
	} else {
		goto L108
	}
L105:
	;
	v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575)), 0, 4)))
	v596 = v595 ^ v576
	v600 = v579 - int32(1)
	if v600 != 0 {
		v575 = v575 + int32(4)
		v576 = v596
		v579 = v600
		goto L105
	} else {
		goto L107
	}
L106:
	;
	v604 = v596
	goto L104
L107:
	;
	goto L106
L108:
	;
	v631 = int32(0)
	v637 = F_my_create(m, v25+int32(1040), v631, int32(335577088), int32(16))
	mBase = m.M
	v638 = m.ExcPending
	if v638 != 0 {
		goto L10
	} else {
		goto L110
	}
L109:
	;
	F_my_free(m, v205)
	mBase = m.M
	v659 = m.ExcPending
	if v659 != 0 {
		goto L10
	} else {
		goto L118
	}
L110:
	;
	if int32(0) <= v637 {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v642 = F_my_write(m, v637, v205, v203, int32(20))
	mBase = m.M
	v643 = m.ExcPending
	if v643 != 0 {
		goto L10
	} else {
		goto L114
	}
L112:
	;
	goto L113
L113:
	;
	v657 = int32(1)
	goto L109
L114:
	;
	v645 = F_my_close(m, v637, int32(0))
	mBase = m.M
	v646 = m.ExcPending
	if v646 != 0 {
		goto L10
	} else {
		goto L115
	}
L115:
	;
	if v642 == int32(0) {
		v657 = v631
		goto L109
	} else {
		goto L116
	}
L116:
	;
	v652 = F_my_delete(m, v25+int32(1040), int32(16))
	mBase = m.M
	v653 = m.ExcPending
	if v653 != 0 {
		goto L10
	} else {
		goto L117
	}
L117:
	;
	goto L113
L118:
	;
	v665 = v657
	goto L1
}
func F__ZN12ha_partition20open_read_partitionsEPcm(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int64
	_ = v50
	var v56 int32
	_ = v56
	var v58 int64
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int64
	_ = v75
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int64
	_ = v108
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	v3 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1680, 4))) = v3
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1252, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v26 = v3
	v27 = v23
	v30 = v21
	v32 = int32(18551408)
	v33 = v23
	v36 = v18 + int32(16)
	goto L2
L1:
	;
	return v137
L2:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v42 = (v33 - v39) >> (uint(int32(2)) % 32)
	v46 = int32(base.Ui32(v42)>>(uint(int32(6))%32)) << (uint(int32(3)) % 32)
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 168, 4)))
	v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+v48)), 0, 8)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1656, 4)))
	v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+v46)), 0, 8)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4)))
	if v60 != 0 {
		v69 = v60
		v71 = v59
		v72 = v36
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v137 = int32(0)
	goto L1
L4:
	;
	v73 = base.I32_wrap_i64(int64(base.Ui64(v50) >> (uint(base.I64_extend_i32_u(v42)) % 64)))
	v75 = int64(1) << (uint(base.I64_extend_i32_u(v42&int32(63))) % 64)
	if v75&v58 != int64(0) {
		v113 = v26
		goto L12
	} else {
		goto L13
	}
L5:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
	if v62 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v69 = int32(0)
	v71 = v59
	v72 = v61
	goto L4
L7:
	;
	goto L8
L8:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 4)))
	if v67 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v68 = v67
	goto L11
L10:
	;
	v68 = v62
	goto L11
L11:
	;
	v69 = v68
	v71 = v66
	v72 = v61
	goto L4
L12:
	;
	v117 = int32(0)
	if (v73^int32(-1)|base.B2i32(v113 != v117))&int32(1) == v117 {
		goto L20
	} else {
		goto L21
	}
L13:
	;
	if v73&int32(1) == int32(0) {
		v113 = v26
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 368, 4)))
	v87 = int32(0)
	v89 = F__Z21create_partition_namePcmPKcS1_jb(m, l1, int32(513), v86, v30, v87, v87)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	return int32(0)
L16:
	;
	if v89 != 0 {
		v137 = v89
		goto L1
	} else {
		goto L17
	}
L17:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 112, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 116, 4))) = v94
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1244, 4)))
	v102 = int32(0)
	v104 = F__ZN7handler7ha_openEP5TABLEPKcijP11st_mem_rootP4ListI6StringE(m, v96, v97, l1, v98, v99|int32(1024), v102, v102)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L15
	} else {
		goto L18
	}
L18:
	;
	if v104 != 0 {
		v137 = v104
		goto L1
	} else {
		goto L19
	}
L19:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1656, 4)))
	v107 = v106 + v46
	v108 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 8))) = v108 | v75
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4))) = v42
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1680, 4)))
	v113 = v112
	goto L12
L20:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1680, 4))) = v124
	v126 = v124
	goto L22
L21:
	;
	v126 = v113
	goto L22
L22:
	;
	v127 = int32(4)
	v129 = F_strlen(m, v30)
	mBase = m.M
	v134 = v27 + v127
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	if v135 != 0 {
		v26 = v126
		v27 = v134
		v30 = v129 + v30 + int32(1)
		v32 = v71
		v33 = v33 + v127
		v36 = v72
		goto L2
	} else {
		goto L23
	}
L23:
	;
	goto L3
}
func F__ZN12ha_partition21check_parallel_searchEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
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
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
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
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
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
	var v66 int32
	_ = v66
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
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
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
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v102 int32
	_ = v102
	v2 = int32(0)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 144, 4)))
	if v7 == v2 {
		v102 = v2
		return v102
	} else {
		v11 = v7
		for {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 304, 4)))
			if v15 != 0 {
				v11 = v15
				continue
			} else {
				break
			}
			break
		}
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 240, 4)))
		if v16 == int32(0) {
			v102 = v2
			return v102
		} else {
			v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 432, 1))))
			if v19 != int32(1) {
				v102 = int32(1)
				return v102
			} else {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 144, 4)))
				if v22 == int32(0) {
					v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 396, 4)))
					if v92 != 0 {
						v102 = int32(1)
					} else {
						v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 332, 4)))
						if v93 == int32(0) {
							v102 = v2
						} else {
							v102 = int32(1)
						}
					}
					return v102
				} else {
					v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 609, 1))))
					if v25 != int32(1) {
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 396, 4)))
						if v92 != 0 {
							v102 = int32(1)
						} else {
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 332, 4)))
							if v93 == int32(0) {
								v102 = v2
							} else {
								v102 = int32(1)
							}
						}
						return v102
					} else {
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 396, 4)))
						if v28 != 0 {
							v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 400, 4)))
							v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
							v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
							v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
							v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 112, 4)))
							v34 = m.T0[v33].(func(*base.Module, int32) int32)(m, v31)
							mBase = m.M
							v37 = m.ExcPending
							if v37 != 0 {
								return int32(0)
							} else {
								if v34 != 0 {
									v102 = int32(1)
									return v102
								} else {
									v38 = int32(1)
									v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
									v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 316, 4)))
									if v40 != v38 {
										v102 = v38
										return v102
									} else {
										v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1470, 1))))
										if v43 != 0 {
											v102 = v38
											return v102
										} else {
											v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 152, 4)))
											if v44 != 0 {
												v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
												v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 112, 4)))
												v47 = m.T0[v46].(func(*base.Module, int32) int32)(m, v44)
												mBase = m.M
												v48 = m.ExcPending
												if v48 != 0 {
													return int32(0)
												} else {
													if v47 != 0 {
														v102 = v38
														return v102
													} else {
														v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 152, 4)))
														if v49 == int32(0) {
															v102 = v38
															return v102
														} else {
															v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4)))
															v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 148, 4)))
															if v52 != v53 {
																v102 = v38
																return v102
															} else {
																v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
																v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 104, 4)))
																v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
																return base.B2i32(v57 != v49)
															}
														}
													}
												}
											} else {
												v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 152, 4)))
												if v49 == int32(0) {
													v102 = v38
													return v102
												} else {
													v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4)))
													v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 148, 4)))
													if v52 != v53 {
														v102 = v38
														return v102
													} else {
														v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
														v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 104, 4)))
														v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
														return base.B2i32(v57 != v49)
													}
												}
											}
										}
									}
								}
							}
						} else {
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 332, 4)))
							if v60 == int32(0) {
								v102 = v2
								return v102
							} else {
								v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 336, 4)))
								v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
								v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
								v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 112, 4)))
								v68 = m.T0[v67].(func(*base.Module, int32) int32)(m, v65)
								mBase = m.M
								v69 = m.ExcPending
								if v69 != 0 {
									return int32(0)
								} else {
									if v68 != 0 {
										v102 = int32(1)
										return v102
									} else {
										v70 = int32(1)
										v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
										v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 316, 4)))
										if v72 != v70 {
											v102 = v70
											return v102
										} else {
											v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1470, 1))))
											if v75 != 0 {
												v102 = v70
												return v102
											} else {
												v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 152, 4)))
												if v76 != 0 {
													v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
													v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 112, 4)))
													v79 = m.T0[v78].(func(*base.Module, int32) int32)(m, v76)
													mBase = m.M
													v80 = m.ExcPending
													if v80 != 0 {
														return int32(0)
													} else {
														if v79 != 0 {
															v102 = v70
															return v102
														} else {
															v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 152, 4)))
															if v81 == int32(0) {
																v102 = v70
																return v102
															} else {
																v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 12, 4)))
																v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 148, 4)))
																if v84 != v85 {
																	v102 = v70
																	return v102
																} else {
																	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
																	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 104, 4)))
																	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
																	return base.B2i32(v89 != v81)
																}
															}
														}
													}
												} else {
													v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 152, 4)))
													if v81 == int32(0) {
														v102 = v70
														return v102
													} else {
														v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 12, 4)))
														v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 148, 4)))
														if v84 != v85 {
															v102 = v70
															return v102
														} else {
															v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
															v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 104, 4)))
															v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
															return base.B2i32(v89 != v81)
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
func F__ZN12ha_partition22release_auto_incrementEv(m *base.Module, l0 int32) {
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
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int64
	_ = v22
	var v31 int32
	_ = v31
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v74 int64
	_ = v74
	var v78 int64
	_ = v78
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v92 int32
	_ = v92
	var v93 int64
	_ = v93
	var v118 int32
	_ = v118
	var v127 int32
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
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int64
	_ = v139
	var v142 int32
	_ = v142
	var v143 int64
	_ = v143
	var v145 int64
	_ = v145
	var v147 int64
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int64
	_ = v156
	var v158 int64
	_ = v158
	var v159 int64
	_ = v159
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 696, 4)))
	if v7 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return
L2:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v10 = v8 + int32(192)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	if base.Ui32(v14) <= base.Ui32(v15) {
		goto L6
	} else {
		goto L7
	}
L3:
	;
	goto L4
L4:
	;
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1501, 1))))
	if v130 != 0 {
		goto L34
	} else {
		goto L35
	}
L5:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v43) <= base.Ui32(v42) {
		goto L1
	} else {
		goto L15
	}
L6:
	;
	v18 = int32(0)
	v19 = v14
	goto L9
L7:
	;
	goto L8
L8:
	;
	v42 = int32(-1)
	goto L5
L9:
	;
	v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8)))
	if v22 != int64(0) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	goto L8
L11:
	;
	v42 = base.I32_wrap_i64(base.I64_ctz(v22)) + v18
	goto L5
L12:
	;
	goto L13
L13:
	;
	v31 = v19 + int32(8)
	if base.Ui32(v31) <= base.Ui32(v15) {
		v18 = v18 - int32(-64)
		v19 = v31
		goto L9
	} else {
		goto L14
	}
L14:
	;
	goto L10
L15:
	;
	v46 = v42
	goto L16
L16:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+v46<<(uint(int32(2))%32))), 0, 4)))
	F__ZN7handler25ha_release_auto_incrementEv(m, v53)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L1
L18:
	;
	return
L19:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v58 = v56 + int32(192)
	v63 = int32(-1)
	v65 = v46 + int32(1)
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 4)))
	if base.Ui32(v66) <= base.Ui32(v65) {
		v118 = v63
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v127) < base.Ui32(v128) {
		v46 = v127
		goto L16
	} else {
		goto L33
	}
L21:
	;
	v127 = v118
	goto L20
L22:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v73 = v68 + int32(base.Ui32(v65)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v74 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 8)))
	v78 = v74 & (int64(-1) << (uint(base.I64_extend_i32_u(v65)) % 64))
	if v78 == int64(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4)))
	v84 = v73 + int32(8)
	v85 = v65
	goto L26
L24:
	;
	goto L25
L25:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v78)>>(uint(base.I64_extend_i32_u(v65&int32(63)))%64)))&int32(1) != 0 {
		goto L30
	} else {
		goto L31
	}
L26:
	;
	if base.Ui32(v81) < base.Ui32(v84) {
		v118 = v63
		goto L21
	} else {
		goto L28
	}
L27:
	;
	v127 = base.I32_wrap_i64(base.I64_ctz(v93)) | v92&int32(-64)
	goto L20
L28:
	;
	v92 = v85 - int32(-64)
	v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 8)))
	if v93 == int64(0) {
		v84 = v84 + int32(8)
		v85 = v92
		goto L26
	} else {
		goto L29
	}
L29:
	;
	goto L27
L30:
	;
	v127 = v65
	goto L20
L31:
	;
	goto L32
L32:
	;
	v118 = base.I32_wrap_i64(base.I64_ctz(v78)) | v65&int32(-64)
	goto L21
L33:
	;
	goto L17
L34:
	;
	v139 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 8)))
	if v139 == int64(0) {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 552, 4)))
	if v132 != 0 {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1576, 4)))
	v136 = F___pthread_mutex_lock(m, v133+int32(8))
	mBase = m.M
	v137 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1500, 1))) = uint8(v137)
	goto L34
L37:
	;
	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1501, 1))))
	if v166 == int32(1) {
		goto L52
	} else {
		goto L53
	}
L38:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1576, 4)))
	v143 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 40, 8)))
	if base.Ui64(v143) <= base.Ui64(v139) {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	v145 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1112, 8)))
	if base.Ui64(v145) < base.Ui64(v143) {
		goto L37
	} else {
		goto L40
	}
L40:
	;
	v147 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1096, 8)))
	if base.Ui64(v139) < base.Ui64(v147) {
		goto L37
	} else {
		goto L41
	}
L41:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v149 != 0 {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 10036, 4)))
	if v154 != 0 {
		goto L48
	} else {
		goto L49
	}
L43:
	;
	goto L42
L44:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 32, 4)))
	if v150 != 0 {
		v153 = v150
		goto L43
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	v152 = F__current_thd(m)
	mBase = m.M
	v153 = v152
	goto L43
L47:
	;
	goto L46
L48:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 10040, 4)))
	v156 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 16, 8)))
	v158 = v156
	goto L50
L49:
	;
	v158 = int64(0)
	goto L50
L50:
	;
	v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 8)))
	if base.Ui64(v159) <= base.Ui64(v158) {
		goto L37
	} else {
		goto L51
	}
L51:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1576, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 40, 8))) = v159
	goto L37
L52:
	;
	v169 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1501, 1))) = uint8(v169)
	goto L54
L53:
	;
	goto L54
L54:
	;
	v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1500, 1))))
	if v171 != int32(1) {
		goto L1
	} else {
		goto L55
	}
L55:
	;
	v174 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1500, 1))) = uint8(v174)
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1576, 4)))
	v179 = F___pthread_mutex_unlock(m, v176+int32(8))
	mBase = m.M
	goto L1
}
func F__ZN12ha_partition4openEPKcij(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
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
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v131 int32
	_ = v131
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v205 int32
	_ = v205
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v223 int32
	_ = v223
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v298 int32
	_ = v298
	var v318 int32
	_ = v318
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v329 int32
	_ = v329
	var v338 int32
	_ = v338
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v392 int32
	_ = v392
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v420 int32
	_ = v420
	var v424 int32
	_ = v424
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
	var v464 int32
	_ = v464
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v508 int32
	_ = v508
	var v516 int32
	_ = v516
	var v521 int32
	_ = v521
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v549 int32
	_ = v549
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v555 int32
	_ = v555
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v576 int32
	_ = v576
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v594 int32
	_ = v594
	var v605 int64
	_ = v605
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v613 int64
	_ = v613
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v621 int32
	_ = v621
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v625 int32
	_ = v625
	var v628 int32
	_ = v628
	var v631 int32
	_ = v631
	var v633 int32
	_ = v633
	var v634 int32
	_ = v634
	var v635 int32
	_ = v635
	var v636 int32
	_ = v636
	var v637 int32
	_ = v637
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v645 int32
	_ = v645
	var v647 int32
	_ = v647
	var v648 int32
	_ = v648
	var v650 int32
	_ = v650
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v655 int32
	_ = v655
	var v656 int32
	_ = v656
	var v657 int32
	_ = v657
	var v658 int32
	_ = v658
	var v664 int32
	_ = v664
	var v667 int32
	_ = v667
	var v669 int32
	_ = v669
	var v671 int32
	_ = v671
	var v672 int32
	_ = v672
	var v673 int32
	_ = v673
	var v674 int64
	_ = v674
	var v682 int32
	_ = v682
	var v687 int32
	_ = v687
	var v688 int32
	_ = v688
	var v691 int32
	_ = v691
	var v692 int32
	_ = v692
	var v693 int32
	_ = v693
	var v694 int32
	_ = v694
	var v695 int32
	_ = v695
	var v698 int32
	_ = v698
	var v699 int32
	_ = v699
	var v700 int32
	_ = v700
	var v703 int32
	_ = v703
	var v704 int32
	_ = v704
	var v705 int32
	_ = v705
	var v708 int32
	_ = v708
	var v709 int32
	_ = v709
	var v710 int32
	_ = v710
	var v713 int32
	_ = v713
	var v714 int32
	_ = v714
	var v717 int32
	_ = v717
	var v718 int32
	_ = v718
	var v728 int32
	_ = v728
	var v729 int32
	_ = v729
	var v732 int32
	_ = v732
	var v733 int64
	_ = v733
	var v741 int32
	_ = v741
	var v742 int32
	_ = v742
	var v743 int32
	_ = v743
	var v744 int32
	_ = v744
	var v745 int32
	_ = v745
	var v746 int32
	_ = v746
	var v747 int32
	_ = v747
	var v749 int32
	_ = v749
	var v764 int32
	_ = v764
	var v769 int32
	_ = v769
	var v772 int32
	_ = v772
	var v773 int32
	_ = v773
	var v775 int32
	_ = v775
	var v776 int32
	_ = v776
	var v777 int64
	_ = v777
	var v778 int32
	_ = v778
	var v782 int32
	_ = v782
	var v783 int32
	_ = v783
	var v788 int32
	_ = v788
	var v799 int32
	_ = v799
	var v801 int32
	_ = v801
	var v803 int32
	_ = v803
	var v809 int64
	_ = v809
	var v817 int32
	_ = v817
	var v822 int32
	_ = v822
	var v823 int32
	_ = v823
	var v824 int32
	_ = v824
	var v825 int64
	_ = v825
	var v833 int32
	_ = v833
	var v836 int32
	_ = v836
	var v845 int32
	_ = v845
	var v856 int32
	_ = v856
	var v858 int32
	_ = v858
	var v860 int32
	_ = v860
	var v864 int32
	_ = v864
	var v866 int32
	_ = v866
	var v871 int32
	_ = v871
	var v872 int32
	_ = v872
	var v877 int32
	_ = v877
	var v878 int32
	_ = v878
	var v883 int32
	_ = v883
	var v884 int32
	_ = v884
	var v885 int32
	_ = v885
	var v886 int32
	_ = v886
	var v887 int32
	_ = v887
	var v888 int32
	_ = v888
	var v889 int32
	_ = v889
	var v890 int32
	_ = v890
	var v891 int32
	_ = v891
	var v893 int32
	_ = v893
	var v894 int32
	_ = v894
	var v899 int32
	_ = v899
	var v902 int32
	_ = v902
	var v903 int32
	_ = v903
	var v904 int32
	_ = v904
	var v905 int32
	_ = v905
	var v906 int32
	_ = v906
	var v907 int32
	_ = v907
	var v909 int32
	_ = v909
	var v912 int32
	_ = v912
	var v916 int32
	_ = v916
	var v917 int32
	_ = v917
	var v925 int32
	_ = v925
	var v939 int32
	_ = v939
	var v940 int32
	_ = v940
	var v942 int32
	_ = v942
	var v948 int64
	_ = v948
	var v951 int32
	_ = v951
	var v959 int32
	_ = v959
	var __phi959 int32
	_ = __phi959
	var v960 int32
	_ = v960
	var __phi960 int32
	_ = __phi960
	var v970 int64
	_ = v970
	var __phi970 int64
	_ = __phi970
	var v979 int32
	_ = v979
	var v981 int32
	_ = v981
	var v982 int32
	_ = v982
	var v983 int32
	_ = v983
	var v988 int32
	_ = v988
	var v994 int64
	_ = v994
	var v1004 int32
	_ = v1004
	var v1021 int32
	_ = v1021
	var v1025 int32
	_ = v1025
	var v1029 int32
	_ = v1029
	var v1033 int32
	_ = v1033
	var v1037 int32
	_ = v1037
	var v1041 int32
	_ = v1041
	var v1042 int32
	_ = v1042
	var v1044 int32
	_ = v1044
	var v1052 int32
	_ = v1052
	v5 = int32(0)
	v20 = m.G0
	v22 = v20 - int32(608)
	m.G0 = v22
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1244, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4))) = v5
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1320, 4))) = v29
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 4)))
	if v31 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v22 + int32(608)
	return v1052
L2:
	;
	v59 = int32(174)
	v60 = m.G0
	v62 = v60 + int32(-64)
	m.G0 = v62
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v65 = int32(1)
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1470, 1))))
	if v66 == v65 {
		goto L20
	} else {
		goto L21
	}
L3:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1476, 4)))
	v34 = F__ZN12ha_partition13read_par_fileEPKc(m, l0, l1)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	if v34 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v38 = int32(174)
	if v33 != 0 {
		v1052 = v38
		goto L1
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	v46 = int32(174)
	v47 = F__ZN12ha_partition19get_def_part_engineEPKc(m, l0, l1)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L4
	} else {
		goto L15
	}
L9:
	;
	if v34 != int32(1) {
		v1052 = v38
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v41 = F__ZN12ha_partition18re_create_par_fileEPKc(m, l0, l1)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L4
	} else {
		goto L11
	}
L11:
	;
	if v41 != 0 {
		v1052 = v38
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v43 = F__ZN12ha_partition13read_par_fileEPKc(m, l0, l1)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L4
	} else {
		goto L13
	}
L13:
	;
	if v43 != 0 {
		v1052 = v38
		goto L1
	} else {
		goto L14
	}
L14:
	;
	goto L8
L15:
	;
	if v47 == int32(0) {
		v1052 = v46
		goto L1
	} else {
		goto L16
	}
L16:
	;
	if v33 != 0 {
		goto L2
	} else {
		goto L17
	}
L17:
	;
	v53 = F__ZN12ha_partition18setup_engine_arrayEP11st_mem_rootP10handlerton(m, l0, v32+int32(560), v47)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L4
	} else {
		goto L18
	}
L18:
	;
	if v53 != 0 {
		v1052 = v46
		goto L1
	} else {
		goto L19
	}
L19:
	;
	goto L2
L20:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 332, 4)))
	v70 = v69
	goto L22
L21:
	;
	v70 = v65
	goto L22
L22:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1576, 4)))
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 48, 1))))
	if v72 != 0 {
		v338 = v5
		goto L23
	} else {
		goto L24
	}
L23:
	;
	m.G0 = v62 - int32(-64)
	if v338 != 0 {
		v1052 = v59
		goto L1
	} else {
		goto L92
	}
L24:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 328, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 552, 4)))
	if v75 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1576, 4)))
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 48, 1))))
	if v82 == int32(1) {
		goto L29
	} else {
		goto L30
	}
L26:
	;
	v80 = F___pthread_mutex_lock(m, v74+int32(148))
	mBase = m.M
	goto L28
L27:
	;
	goto L28
L28:
	;
	goto L25
L29:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 552, 4)))
	if v86 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L30:
	;
	goto L31
L31:
	;
	v92 = int32(1)
	v93 = int32(0)
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1470, 1))))
	if v98 == v92 {
		goto L37
	} else {
		goto L38
	}
L32:
	;
	v338 = v5
	goto L23
L33:
	;
	v91 = F___pthread_mutex_unlock(m, v85+int32(148))
	mBase = m.M
	goto L35
L34:
	;
	goto L35
L35:
	;
	goto L32
L36:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1576, 4)))
	F_my_hash_free(m, v318+int32(52))
	mBase = m.M
	v322 = m.ExcPending
	if v322 != 0 {
		goto L4
	} else {
		goto L87
	}
L37:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	v103 = v101 + v73
	goto L39
L38:
	;
	v103 = v73
	goto L39
L39:
	;
	v104 = int32(0)
	v109 = F_my_hash_init2(m, v93, v81+int32(52), v93, int32(18485312), v103, v104, v104, int32(3016), int32(663), int32(1))
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L4
	} else {
		goto L40
	}
L40:
	;
	if v109 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v115 = int32(1)
	if base.Ui32(v73) <= base.Ui32(v115) {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	goto L43
L43:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 552, 4)))
	if v293 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L44:
	;
	v118 = v115
	goto L46
L45:
	;
	v118 = v73
	goto L46
L46:
	;
	v119 = int32(1)
	if base.Ui32(v70) <= base.Ui32(v119) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v122 = v119
	goto L49
L48:
	;
	v122 = v70
	goto L49
L49:
	;
	v131 = v5
	v138 = v5
	v139 = v64 + int32(16)
	goto L50
L50:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 84, 4)))
	if v144 != 0 {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1576, 4)))
	v282 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 48, 1))) = uint8(v282)
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 552, 4)))
	if v285 == int32(0) {
		goto L80
	} else {
		goto L81
	}
L52:
	;
	v279 = v138 + int32(1)
	if v279 != v118 {
		v131 = v131 + v70
		v138 = v279
		v139 = v142
		goto L50
	} else {
		goto L78
	}
L53:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 56, 4)))
	v146 = F_strlen(m, v145)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+int32(-16))), 0, 4))) = int32(0)
	v151 = int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 36, 4))) = v151
	v154 = v146 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 44, 4))) = v154
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 40, 4))) = v60 + int32(-8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 32, 4))) = v60 + int32(-4)
	v165 = F_my_multi_malloc(m, v151, v60+int32(-32))
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L4
	} else {
		goto L54
	}
L54:
	;
	if v165 == int32(0) {
		goto L36
	} else {
		goto L55
	}
L55:
	;
	if v154 != 0 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 56, 4)))
	base.MemoryCopy(m, v169, v145, v154)
	goto L58
L57:
	;
	goto L58
L58:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 60, 4)))
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = v172
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 60, 4)))
	v175 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 12, 1))) = uint8(v175)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 8, 4))) = v70 * v138
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 4, 4))) = v146
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1576, 4)))
	v183 = F_my_hash_insert(m, v180+int32(52), v174)
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L4
	} else {
		goto L59
	}
L59:
	;
	if v183 != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 60, 4)))
	F_my_free(m, v185)
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L4
	} else {
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	v188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1470, 1))))
	if v188 != int32(1) {
		goto L52
	} else {
		goto L64
	}
L63:
	;
	goto L36
L64:
	;
	v195 = v131
	v196 = v122
	v205 = v143 + int32(4)
	goto L65
L65:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 4, 4)))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 56, 4)))
	v215 = F_strlen(m, v214)
	mBase = m.M
	v216 = int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+int32(-48))), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4))) = v216
	v223 = v215 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 12, 4))) = v223
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 8, 4))) = v60 + int32(-8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4))) = v60 + int32(-4)
	v232 = F_my_multi_malloc(m, v216, v62)
	mBase = m.M
	v233 = m.ExcPending
	if v233 != 0 {
		goto L4
	} else {
		goto L67
	}
L66:
	;
	goto L52
L67:
	;
	if v232 == int32(0) {
		goto L36
	} else {
		goto L68
	}
L68:
	;
	if v223 != 0 {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 56, 4)))
	base.MemoryCopy(m, v236, v214, v223)
	goto L71
L70:
	;
	goto L71
L71:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 60, 4)))
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4))) = v239
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 60, 4)))
	v242 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 12, 1))) = uint8(v242)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 8, 4))) = v195
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 4, 4))) = v215
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1576, 4)))
	v249 = F_my_hash_insert(m, v246+int32(52), v241)
	mBase = m.M
	v250 = m.ExcPending
	if v250 != 0 {
		goto L4
	} else {
		goto L72
	}
L72:
	;
	if v249 != 0 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 60, 4)))
	F_my_free(m, v251)
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L4
	} else {
		goto L76
	}
L74:
	;
	goto L75
L75:
	;
	v254 = int32(1)
	v257 = v196 - v254
	if v257 != 0 {
		v195 = v195 + v254
		v196 = v257
		v205 = v212
		goto L65
	} else {
		goto L77
	}
L76:
	;
	goto L36
L77:
	;
	goto L66
L78:
	;
	goto L51
L79:
	;
	v338 = int32(0)
	goto L23
L80:
	;
	v290 = F___pthread_mutex_unlock(m, v284+int32(148))
	mBase = m.M
	goto L82
L81:
	;
	goto L82
L82:
	;
	goto L79
L83:
	;
	v338 = v92
	goto L23
L84:
	;
	v298 = F___pthread_mutex_unlock(m, v292+int32(148))
	mBase = m.M
	goto L86
L85:
	;
	goto L86
L86:
	;
	goto L83
L87:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 552, 4)))
	if v324 == int32(0) {
		goto L89
	} else {
		goto L90
	}
L88:
	;
	v338 = int32(1)
	goto L23
L89:
	;
	v329 = F___pthread_mutex_unlock(m, v323+int32(148))
	mBase = m.M
	goto L91
L90:
	;
	goto L91
L91:
	;
	goto L88
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1436, 4))) = int32(0)
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 424, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1464, 4))) = v356
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1592, 4)))
	if v358 != 0 {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v420 = int32(1)
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	v427 = F_my_bitmap_init(m, l0+int32(1504), int32(0), v424+v420)
	mBase = m.M
	v428 = m.ExcPending
	if v428 != 0 {
		goto L4
	} else {
		goto L102
	}
L94:
	;
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	v363 = F_my_malloc(m, v359<<(uint(int32(2))%32), int32(16))
	mBase = m.M
	v364 = m.ExcPending
	if v364 != 0 {
		goto L4
	} else {
		goto L95
	}
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1592, 4))) = v363
	if v363 == int32(0) {
		v1052 = v59
		goto L1
	} else {
		goto L96
	}
L96:
	;
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if v368 == int32(0) {
		goto L93
	} else {
		goto L97
	}
L97:
	;
	v371 = int32(0)
	v375 = v371
	v376 = v371
	goto L98
L98:
	;
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1592, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392+v376)), 0, 4))) = v375
	v398 = v375 + int32(1)
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v398) < base.Ui32(v399) {
		v375 = v398
		v376 = v376 + int32(4)
		goto L98
	} else {
		goto L100
	}
L99:
	;
	goto L93
L100:
	;
	goto L99
L101:
	;
	if v469 != 0 {
		v1004 = v59
		goto L119
	} else {
		goto L120
	}
L102:
	;
	if v427 != 0 {
		v469 = v420
		goto L101
	} else {
		goto L103
	}
L103:
	;
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	v433 = F_my_bitmap_init(m, l0+int32(1552), int32(0), v432)
	mBase = m.M
	v434 = m.ExcPending
	if v434 != 0 {
		goto L4
	} else {
		goto L104
	}
L104:
	;
	if v433 != 0 {
		v469 = v420
		goto L101
	} else {
		goto L105
	}
L105:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	v439 = F_my_bitmap_init(m, l0+int32(1600), int32(0), v438)
	mBase = m.M
	v440 = m.ExcPending
	if v440 != 0 {
		goto L4
	} else {
		goto L106
	}
L106:
	;
	if v439 != 0 {
		v469 = v420
		goto L101
	} else {
		goto L107
	}
L107:
	;
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	v445 = F_my_bitmap_init(m, l0+int32(1624), int32(0), v444)
	mBase = m.M
	v446 = m.ExcPending
	if v446 != 0 {
		goto L4
	} else {
		goto L108
	}
L108:
	;
	if v445 != 0 {
		v469 = v420
		goto L101
	} else {
		goto L109
	}
L109:
	;
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	v451 = F_my_bitmap_init(m, l0+int32(1712), int32(0), v450)
	mBase = m.M
	v452 = m.ExcPending
	if v452 != 0 {
		goto L4
	} else {
		goto L110
	}
L110:
	;
	if v451 != 0 {
		v469 = v420
		goto L101
	} else {
		goto L111
	}
L111:
	;
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	v457 = F_my_bitmap_init(m, l0+int32(1656), int32(0), v456)
	mBase = m.M
	v458 = m.ExcPending
	if v458 != 0 {
		goto L4
	} else {
		goto L112
	}
L112:
	;
	if v457 != 0 {
		v469 = v420
		goto L101
	} else {
		goto L113
	}
L113:
	;
	v459 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1680, 4))) = v459
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1476, 4)))
	if v461 == v459 {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v466 = F__ZN14partition_info21set_partition_bitmapsEP4ListI6StringE(m, v464, int32(0))
	mBase = m.M
	v467 = m.ExcPending
	if v467 != 0 {
		goto L4
	} else {
		goto L117
	}
L115:
	;
	goto L116
L116:
	;
	v469 = int32(0)
	goto L101
L117:
	;
	if v466 != 0 {
		v469 = v420
		goto L101
	} else {
		goto L118
	}
L118:
	;
	goto L116
L119:
	;
	F_my_bitmap_free(m, l0+int32(1504))
	mBase = m.M
	v1021 = m.ExcPending
	if v1021 != 0 {
		goto L4
	} else {
		goto L229
	}
L120:
	;
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1476, 4)))
	if v470 != 0 {
		goto L123
	} else {
		goto L124
	}
L121:
	;
	v939 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1656, 4)))
	v940 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	v942 = v940 - int32(1)
	v948 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v939+int32(base.Ui32(v942)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	v951 = int32(2)
	__phi959 = v940<<(uint(v951)%32) - int32(4)
	__phi960 = v940 - v951
	__phi970 = int64(base.Ui64(v948) >> (uint(base.I64_extend_i32_u(v942)) % 64))
	v959 = __phi959
	v960 = __phi960
	v970 = __phi970
	goto L222
L122:
	;
	v1004 = int32(1)
	goto L119
L123:
	;
	v477 = int32(174)
	goto L125
L124:
	;
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1652, 4)))
	v474 = F__ZN14partition_info21set_partition_bitmapsEP4ListI6StringE(m, v472, v473)
	mBase = m.M
	v475 = m.ExcPending
	if v475 != 0 {
		goto L4
	} else {
		goto L126
	}
L125:
	;
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22-int32(-64))), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(56))), 0, 4))) = l0 + int32(1780)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(48))), 0, 4))) = l0 + int32(1776)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(40))), 0, 4))) = l0 + int32(1772)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(32))), 0, 4))) = l0 + int32(1768)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(24))), 0, 4))) = l0 + int32(1692)
	v508 = int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+v508)), 0, 4))) = l0 + int32(1688)
	v516 = v478 * int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(60))), 0, 4))) = v516
	v521 = v478 << (uint(int32(2)) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(52))), 0, 4))) = v521
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(44))), 0, 4))) = v521
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(36))), 0, 4))) = v521
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(28))), 0, 4))) = v521
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(20))), 0, 4))) = v516
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = l0 + int32(1736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = l0 + int32(1748)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4))) = v521
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4))) = v521
	v544 = F_my_multi_malloc(m, v508, v22)
	mBase = m.M
	v545 = m.ExcPending
	if v545 != 0 {
		goto L4
	} else {
		goto L128
	}
L126:
	;
	if v474 != 0 {
		goto L122
	} else {
		goto L127
	}
L127:
	;
	v477 = int32(0)
	goto L125
L128:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1748, 4))) = v544
	if v544 == int32(0) {
		v1004 = v477
		goto L119
	} else {
		goto L129
	}
L129:
	;
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	v551 = v549 * int32(12)
	if v551 != 0 {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1688, 4)))
	base.MemoryFill(m, v552, int32(0), v551)
	goto L132
L131:
	;
	goto L132
L132:
	;
	v555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	v557 = v555 << (uint(int32(2)) % 32)
	if v557 != 0 {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1772, 4)))
	base.MemoryFill(m, v558, int32(0), v557)
	goto L135
L134:
	;
	goto L135
L135:
	;
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1476, 4)))
	if v561 != 0 {
		goto L137
	} else {
		goto L138
	}
L136:
	;
	v769 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1408, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1408, 4))) = v769 * v764
	v772 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1680, 4)))
	v773 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v772)), 396, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4))) = v773
	v775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v776 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v775)), 4, 4)))
	if v776 != 0 {
		goto L184
	} else {
		goto L185
	}
L137:
	;
	v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1480, 4)))
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	v567 = v563<<(uint(int32(2))%32) + int32(4)
	v568 = F_alloc_root(m, v562, v567)
	mBase = m.M
	v569 = m.ExcPending
	if v569 != 0 {
		goto L4
	} else {
		goto L140
	}
L138:
	;
	goto L139
L139:
	;
	v691 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1576, 4)))
	v692 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v691)), 4, 1))))
	if v692 != 0 {
		goto L169
	} else {
		goto L170
	}
L140:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4))) = v568
	if v568 == int32(0) {
		goto L141
	} else {
		goto L142
	}
L141:
	;
	v1004 = int32(174)
	goto L119
L142:
	;
	goto L143
L143:
	;
	if v567 != 0 {
		goto L144
	} else {
		goto L145
	}
L144:
	;
	base.MemoryFill(m, v568, int32(0), v567)
	goto L146
L145:
	;
	goto L146
L146:
	;
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if v576 == int32(0) {
		v764 = v5
		goto L136
	} else {
		goto L147
	}
L147:
	;
	v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1476, 4)))
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v579)), 1296, 4)))
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1252, 4)))
	v582 = int32(0)
	v586 = v582
	v587 = v582
	v594 = v581
	goto L148
L148:
	;
	v605 = int64(1) << (uint(base.I64_extend_i32_u(v586)) % 64)
	v609 = int32(base.Ui32(v586)>>(uint(int32(6))%32)) << (uint(int32(3)) % 32)
	v610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1476, 4)))
	v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 1656, 4)))
	v613 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609+v611)), 0, 8)))
	if v605&v613 == int64(0) {
		goto L151
	} else {
		goto L152
	}
L149:
	;
	v764 = v688
	goto L136
L150:
	;
	v687 = v586 + int32(1)
	v688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v687) < base.Ui32(v688) {
		v586 = v687
		v587 = v587 + int32(4)
		v594 = v682
		goto L148
	} else {
		goto L167
	}
L151:
	;
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 0, 4)))
	v619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1480, 4)))
	v620 = v587 + v580
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 0, 4)))
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 112, 4)))
	v623 = F__Z15get_new_handlerP11TABLE_SHAREP11st_mem_rootP10handlerton(m, v618, v619, v622)
	mBase = m.M
	v624 = m.ExcPending
	if v624 != 0 {
		goto L4
	} else {
		goto L154
	}
L152:
	;
	goto L153
L153:
	;
	v645 = int32(0)
	v647 = F__Z21create_partition_namePcmPKcS1_jb(m, v22+int32(80), int32(513), l1, v594, v645, v645)
	mBase = m.M
	v648 = m.ExcPending
	if v648 != 0 {
		goto L4
	} else {
		goto L158
	}
L154:
	;
	v625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625+v587)), 0, 4))) = v623
	v628 = int32(174)
	if v623 == int32(0) {
		v925 = v628
		goto L121
	} else {
		goto L155
	}
L155:
	;
	v631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631+v587)), 0, 4)))
	v634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 0, 4)))
	v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634)), 1216, 4)))
	v636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v633)), 0, 4)))
	v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v636)), 808, 4)))
	v638 = m.T0[v637].(func(*base.Module, int32, int32) int32)(m, v633, v635)
	mBase = m.M
	v639 = m.ExcPending
	if v639 != 0 {
		goto L4
	} else {
		goto L156
	}
L156:
	;
	if v638 == int32(0) {
		v682 = v594
		goto L150
	} else {
		goto L157
	}
L157:
	;
	v925 = v628
	goto L121
L158:
	;
	if v647 != 0 {
		v925 = v647
		goto L121
	} else {
		goto L159
	}
L159:
	;
	v650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587+v580)), 0, 4)))
	v653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1480, 4)))
	v654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650)), 0, 4)))
	v655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 20, 4)))
	v656 = m.T0[v655].(func(*base.Module, int32, int32, int32) int32)(m, v650, v22+int32(80), v653)
	mBase = m.M
	v657 = m.ExcPending
	if v657 != 0 {
		goto L4
	} else {
		goto L160
	}
L160:
	;
	v658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658+v587)), 0, 4))) = v656
	if v656 == int32(0) {
		goto L161
	} else {
		goto L162
	}
L161:
	;
	v925 = int32(174)
	goto L121
L162:
	;
	goto L163
L163:
	;
	v664 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1680, 4)))
	if v664 == int32(0) {
		goto L164
	} else {
		goto L165
	}
L164:
	;
	v667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667+v587)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1680, 4))) = v669
	goto L166
L165:
	;
	goto L166
L166:
	;
	v671 = F_strlen(m, v594)
	mBase = m.M
	v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1656, 4)))
	v673 = v672 + v609
	v674 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 0, 8))) = v674 | v605
	v682 = v671 + v594 + int32(1)
	goto L150
L167:
	;
	goto L149
L168:
	;
	v741 = F__ZN12ha_partition20open_read_partitionsEPcm(m, l0, v22+int32(80))
	mBase = m.M
	v742 = m.ExcPending
	if v742 != 0 {
		goto L4
	} else {
		goto L181
	}
L169:
	;
	goto L168
L170:
	;
	v693 = F__ZNK7handler6ha_thdEv(m, l0)
	mBase = m.M
	v694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 48, 4)))
	v695 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v694)), 4, 4)))
	if v695 == int32(5) {
		goto L171
	} else {
		goto L172
	}
L171:
	;
	v713 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 132, 4)))
	if v714 == int32(0) {
		goto L169
	} else {
		goto L176
	}
L172:
	;
	v698 = F__ZNK7handler6ha_thdEv(m, l0)
	mBase = m.M
	v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 48, 4)))
	v700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699)), 4, 4)))
	if v700 == int32(6) {
		goto L171
	} else {
		goto L173
	}
L173:
	;
	v703 = F__ZNK7handler6ha_thdEv(m, l0)
	mBase = m.M
	v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 48, 4)))
	v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 4, 4)))
	if v705 == int32(40) {
		goto L171
	} else {
		goto L174
	}
L174:
	;
	v708 = F__ZNK7handler6ha_thdEv(m, l0)
	mBase = m.M
	v709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 48, 4)))
	v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 4, 4)))
	if v710 != int32(41) {
		goto L169
	} else {
		goto L175
	}
L175:
	;
	goto L171
L176:
	;
	v717 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v717)), 184, 4)))
	if v718 == int32(0) {
		goto L169
	} else {
		goto L177
	}
L177:
	;
	v728 = int32(base.Ui32(v718+int32(63))>>(uint(int32(3))%32))&int32(536870904) - int32(8)
	if v728 != 0 {
		goto L178
	} else {
		goto L179
	}
L178:
	;
	v729 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v717)), 168, 4)))
	base.MemoryFill(m, v729, int32(255), v728)
	goto L180
L179:
	;
	goto L180
L180:
	;
	v732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v717)), 172, 4)))
	v733 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v717)), 176, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732)), 0, 8))) = v733 ^ int64(-1)
	goto L169
L181:
	;
	if v741 != 0 {
		v925 = v741
		goto L121
	} else {
		goto L182
	}
L182:
	;
	v743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1680, 4)))
	v744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v743)), 0, 4)))
	v745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 512, 4)))
	v746 = m.T0[v745].(func(*base.Module, int32) int32)(m, v743)
	mBase = m.M
	v747 = m.ExcPending
	if v747 != 0 {
		goto L4
	} else {
		goto L183
	}
L183:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1408, 4))) = v746
	v749 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	v764 = v749
	goto L136
L184:
	;
	v777 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v772)), 16, 8)))
	v778 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1656, 4)))
	v782 = v776
	v783 = int32(0)
	v788 = v773
	goto L187
L185:
	;
	v845 = v773
	goto L186
L186:
	;
	v856 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v772)), 384, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 4))) = v856
	v858 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v772)), 368, 1))))
	v860 = v845 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1428, 4))) = v860
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4))) = v860
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 1))) = uint8(v858)
	v864 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1292, 4)))
	if v864 != 0 {
		goto L196
	} else {
		goto L197
	}
L187:
	;
	v799 = v783 + v775
	v801 = v783 + int32(4)
	v803 = v801 >> (uint(int32(2)) % 32)
	v809 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778+int32(base.Ui32(v803)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v809)>>(uint(base.I64_extend_i32_u(v803))%64)))&int32(1) == int32(0) {
		v833 = v788
		goto L189
	} else {
		goto L190
	}
L188:
	;
	v845 = v833
	goto L186
L189:
	;
	v836 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v799+int32(8))), 0, 4)))
	if v836 != 0 {
		v782 = v836
		v783 = v801
		v788 = v833
		goto L187
	} else {
		goto L195
	}
L190:
	;
	v817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v782)), 396, 4)))
	if base.Ui32(v788) < base.Ui32(v817) {
		goto L191
	} else {
		goto L192
	}
L191:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4))) = v817
	v822 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v799+int32(4))), 0, 4)))
	v823 = v817
	v824 = v822
	goto L193
L192:
	;
	v823 = v788
	v824 = v782
	goto L193
L193:
	;
	v825 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v824)), 16, 8)))
	if (v825^v777)&int64(-712621040877833) == int64(0) {
		v833 = v823
		goto L189
	} else {
		goto L194
	}
L194:
	;
	v925 = int32(174)
	goto L121
L195:
	;
	goto L188
L196:
	;
	F__Z18plugin_unlock_listP3THDPP13st_plugin_intm(m, v864, v764)
	mBase = m.M
	v866 = m.ExcPending
	if v866 != 0 {
		goto L4
	} else {
		goto L199
	}
L197:
	;
	goto L198
L198:
	;
	F_free_root(m, l0+int32(1256), int32(1))
	mBase = m.M
	v871 = m.ExcPending
	if v871 != 0 {
		goto L4
	} else {
		goto L200
	}
L199:
	;
	goto L198
L200:
	;
	v872 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1292, 4))) = v872
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 4))) = v872
	v877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v878 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v877)), 552, 4)))
	if v878 == v872 {
		goto L202
	} else {
		goto L203
	}
L201:
	;
	v884 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v885 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v884)), 0, 4)))
	if v885 != 0 {
		goto L205
	} else {
		goto L206
	}
L202:
	;
	v883 = F___pthread_mutex_lock(m, v877+int32(148))
	mBase = m.M
	goto L204
L203:
	;
	goto L204
L204:
	;
	goto L201
L205:
	;
	v886 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 0, 4)))
	v887 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v886)), 440, 4)))
	v888 = m.T0[v887].(func(*base.Module, int32) int32)(m, v885)
	mBase = m.M
	v889 = m.ExcPending
	if v889 != 0 {
		goto L4
	} else {
		goto L208
	}
L206:
	;
	v890 = v872
	goto L207
L207:
	;
	v891 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1576, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v891)), 116, 4))) = v890
	v893 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v894 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v893)), 552, 4)))
	if v894 == int32(0) {
		goto L210
	} else {
		goto L211
	}
L208:
	;
	v890 = v888
	goto L207
L209:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1396, 4))) = int32(2)
	v902 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v903 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v902)), 152, 4)))
	if v903 != 0 {
		goto L215
	} else {
		goto L216
	}
L210:
	;
	v899 = F___pthread_mutex_unlock(m, v893+int32(148))
	mBase = m.M
	goto L212
L211:
	;
	goto L212
L212:
	;
	goto L209
L213:
	;
	v916 = F__ZN12ha_partition4infoEj(m, l0, int32(280))
	mBase = m.M
	v917 = m.ExcPending
	if v917 != 0 {
		goto L4
	} else {
		goto L220
	}
L214:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1536, 4))) = v912
	goto L213
L215:
	;
	v904 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v903)), 0, 4)))
	v905 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v904)), 120, 4)))
	v906 = m.T0[v905].(func(*base.Module, int32) int32)(m, v903)
	mBase = m.M
	v907 = m.ExcPending
	if v907 != 0 {
		goto L4
	} else {
		goto L218
	}
L216:
	;
	goto L217
L217:
	;
	v909 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v902)), 378, 1))))
	if v909 != int32(1) {
		goto L213
	} else {
		goto L219
	}
L218:
	;
	v912 = v906
	goto L214
L219:
	;
	v912 = int32(3)
	goto L214
L220:
	;
	if v916 != 0 {
		v925 = v916
		goto L121
	} else {
		goto L221
	}
L221:
	;
	v1052 = int32(0)
	goto L1
L222:
	;
	if base.I32_wrap_i64(v970&int64(1)) != 0 {
		goto L224
	} else {
		goto L225
	}
L224:
	;
	v979 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v981 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v979+v959)), 0, 4)))
	v982 = F__ZN7handler8ha_closeEv(m, v981)
	mBase = m.M
	v983 = m.ExcPending
	if v983 != 0 {
		goto L4
	} else {
		goto L227
	}
L225:
	;
	goto L226
L226:
	;
	if v960 == int32(-1) {
		v1004 = v925
		goto L119
	} else {
		goto L228
	}
L227:
	;
	goto L226
L228:
	;
	v988 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1656, 4)))
	v994 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988+int32(base.Ui32(v960)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	__phi959 = v959 - int32(4)
	__phi960 = v960 - int32(1)
	__phi970 = int64(base.Ui64(v994) >> (uint(base.I64_extend_i32_u(v960)) % 64))
	v959 = __phi959
	v960 = __phi960
	v970 = __phi970
	goto L222
L229:
	;
	F_my_bitmap_free(m, l0+int32(1552))
	mBase = m.M
	v1025 = m.ExcPending
	if v1025 != 0 {
		goto L4
	} else {
		goto L230
	}
L230:
	;
	F_my_bitmap_free(m, l0+int32(1600))
	mBase = m.M
	v1029 = m.ExcPending
	if v1029 != 0 {
		goto L4
	} else {
		goto L231
	}
L231:
	;
	F_my_bitmap_free(m, l0+int32(1624))
	mBase = m.M
	v1033 = m.ExcPending
	if v1033 != 0 {
		goto L4
	} else {
		goto L232
	}
L232:
	;
	F_my_bitmap_free(m, l0+int32(1656))
	mBase = m.M
	v1037 = m.ExcPending
	if v1037 != 0 {
		goto L4
	} else {
		goto L233
	}
L233:
	;
	F_my_bitmap_free(m, l0+int32(1712))
	mBase = m.M
	v1041 = m.ExcPending
	if v1041 != 0 {
		goto L4
	} else {
		goto L234
	}
L234:
	;
	v1042 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1748, 4)))
	F_my_free(m, v1042)
	mBase = m.M
	v1044 = m.ExcPending
	if v1044 != 0 {
		goto L4
	} else {
		goto L235
	}
L235:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1748, 4))) = int32(0)
	v1052 = v1004
	goto L1
}
func F__ZN12ha_partition5cloneEPKcP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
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
	var v31 int64
	_ = v31
	var v49, v49__h uint64
	_, _ = v49, v49__h
	var v70, v70__h uint64
	_, _ = v70, v70__h
	var v119 int32
	_ = v119
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v133, v133__h uint64
	_, _ = v133, v133__h
	var v136 int64
	_ = v136
	var v143 int32
	_ = v143
	var v159, v159__h uint64
	_, _ = v159, v159__h
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v266 int64
	_ = v266
	var v275 int32
	_ = v275
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v297 int32
	_ = v297
	var v303 int64
	_ = v303
	var v309 int32
	_ = v309
	var v313 int32
	_ = v313
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v329 int32
	_ = v329
	var v330 int64
	_ = v330
	var v334 int64
	_ = v334
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v348 int32
	_ = v348
	var v349 int64
	_ = v349
	var v374 int32
	_ = v374
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v424 int32
	_ = v424
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v445 int32
	_ = v445
	var v451 int32
	_ = v451
	var v454 int32
	_ = v454
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v471 int32
	_ = v471
	var v472, v472__h uint64
	_, _ = v472, v472__h
	var v474, v474__h uint64
	_, _ = v474, v474__h
	var v475, v475__h uint64
	_, _ = v475, v475__h
	var v478 int32
	_ = v478
	var v483 int32
	_ = v483
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v507 int64
	_ = v507
	var v508 int64
	_ = v508
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v514 int32
	_ = v514
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v526 int64
	_ = v526
	var v527 int64
	_ = v527
	var v530 int32
	_ = v530
	var v533 int64
	_ = v533
	var v538 int64
	_ = v538
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v549 int32
	_ = v549
	v9 = m.G0
	goto L1
L1:
	;
	v11 = F_alloc_root(m, l2, int32(1816))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	v21 = int32(0)
	if v11 == v21 {
		v549 = v21
		goto L7
	} else {
		goto L8
	}
L3:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	goto L2
L5:
	;
	return int32(0)
L6:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L7:
	;
	return v549
L8:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v27 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 136, 4))) = v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 124, 4))) = v27
	v31 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 116, 8))) = v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 112, 4))) = v24
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 104, 4))) = v27
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 8))) = v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 132, 4))) = v11
	base.MemoryFill(m, v11+int32(144), v27, int32(68))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 232, 8))) = v31
	v49, v49__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v11, int32(216), v49, v49__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 368, 4))) = v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 352, 4))) = v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 332, 4))) = v27
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 252, 8))) = v31
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 248, 1))) = uint8(v27)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 240, 8))) = int64(8192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 372, 1))) = uint8(v27)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1064, 8))) = v31
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 392, 8))) = int64(34359738432)
	v70, v70__h = 0xffffffffffffffff, 0x4000000040
	base.Simd_p_v128_store(m, v11, int32(376), v70, v70__h)
	base.Simd_p_v128_store(m, v11, int32(400), v49, v49__h)
	base.Simd_p_v128_store(m, v11, int32(416), v49, v49__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1080, 1))) = uint8(v27)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1084, 4))) = v27
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1088, 1))) = uint8(v27)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1072, 8))) = int64(64)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1120, 4))) = v27
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1112, 8))) = v31
	base.Simd_p_v128_store(m, v11, int32(1096), v49, v49__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1136, 4))) = v27
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1144, 8))) = v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1152, 4))) = v27
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1128, 8))) = v31
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1212, 8))) = int64(2)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1208, 2))) = uint16(v27)
	base.MemoryFill(m, v11+int32(432), v27, int32(632))
	base.Simd_p_v128_store(m, v11, int32(1224), v49, v49__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1588, 4))) = v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(16070832)
	v119 = v11 + int32(1580)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1584, 4))) = v119
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1580, 4))) = int32(18586424)
	v126 = int32(512)
	F_init_alloc_root(m, v27, v11+int32(1256), v126, v126, v27)
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L5
	} else {
		goto L9
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 388, 4))) = int32(64)
	v133, v133__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v11, int32(1240), v133, v133__h)
	v136 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1292, 8))) = v136
	base.Simd_p_v128_store(m, v11, int32(1300), v133, v133__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1456, 4))) = int32(6)
	v143 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1452, 1))) = uint8(v143)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1428, 4))) = v143
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1484, 8))) = v136
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1448, 4))) = v143
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1432, 8))) = v136
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1492, 1))) = uint8(v143)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1496, 4))) = int32(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1460, 8))) = int64(4294967295)
	v159, v159__h = 0xffffffff00000000, 0x2ffffffff
	base.Simd_p_v128_store(m, v11, int32(1412), v159, v159__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1348, 4))) = v143
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1536, 4))) = v143
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1648, 1))) = uint8(v143)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1336, 8))) = v136
	base.Simd_p_v128_store(m, v11, int32(1396), v133, v133__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1500, 2))) = uint16(v143)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1576, 4))) = v143
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1588, 8))) = v136
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1476, 8))) = v136
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1470, 1))) = uint8(v143)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1580, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1584, 4))) = v119
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1652, 4))) = v143
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1748, 4))) = v143
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1700, 8))) = v136
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1696, 4))) = v143
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1760, 4))) = v143
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1548, 2))) = uint16(v143)
	base.Simd_p_v128_store(m, v11, int32(1320), v133, v133__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1550, 1))) = uint8(v143)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1712, 4))) = v143
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1624, 4))) = v143
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1600, 4))) = v143
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1552, 4))) = v143
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1504, 4))) = v143
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1680, 8))) = v136
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1656, 4))) = v143
	v217 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1469, 1))) = uint8(v217)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1316, 4))) = v26
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 320, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1480, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1476, 4))) = l0
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1470, 1))) = uint8(base.B2i32(v220 != v143))
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1576, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1576, 4))) = v226
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1404, 4))) = v228
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1428, 4)))
	v237 = F_alloc_root(m, l2, (v230<<(uint(v217)%32)+int32(14))&int32(-16))
	mBase = m.M
	v238 = m.ExcPending
	if v238 != 0 {
		goto L5
	} else {
		goto L10
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 124, 4))) = v237
	if v237 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v544 = F__ZN12ha_partitionD2Ev(m, v11)
	mBase = m.M
	v545 = m.ExcPending
	if v545 != 0 {
		goto L5
	} else {
		goto L79
	}
L12:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 476, 4)))
	v245 = int32(0)
	v247 = F__ZN7handler7ha_openEP5TABLEPKcijP11st_mem_rootP4ListI6StringE(m, v11, v242, l1, v243, int32(1026), v245, v245)
	mBase = m.M
	v248 = m.ExcPending
	if v248 != 0 {
		goto L5
	} else {
		goto L13
	}
L13:
	;
	if v247 != 0 {
		goto L11
	} else {
		goto L14
	}
L14:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	if v249 == int32(0) {
		v549 = v11
		goto L7
	} else {
		goto L15
	}
L15:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1316, 4)))
	v254 = v252 + int32(192)
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 4)))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 4, 4)))
	if base.Ui32(v258) <= base.Ui32(v259) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1404, 4)))
	if base.Ui32(v286) < base.Ui32(v287) {
		goto L26
	} else {
		goto L27
	}
L17:
	;
	v262 = int32(0)
	v263 = v258
	goto L20
L18:
	;
	goto L19
L19:
	;
	v286 = int32(-1)
	goto L16
L20:
	;
	v266 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 8)))
	if v266 != int64(0) {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	goto L19
L22:
	;
	v286 = base.I32_wrap_i64(base.I64_ctz(v266)) + v262
	goto L16
L23:
	;
	goto L24
L24:
	;
	v275 = v263 + int32(8)
	if base.Ui32(v275) <= base.Ui32(v259) {
		v262 = v262 - int32(-64)
		v263 = v275
		goto L20
	} else {
		goto L25
	}
L25:
	;
	goto L21
L26:
	;
	v289 = v286
	goto L29
L27:
	;
	goto L28
L28:
	;
	v395 = v11 + int32(1600)
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1316, 4)))
	v398 = v396 + int32(192)
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 0, 4)))
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 0, 4)))
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 16, 4)))
	v410 = int32(63)
	v412 = int32(6)
	v413 = int32(base.Ui32(v409+v410) >> (uint(v412) % 32))
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 16, 4)))
	v418 = int32(base.Ui32(v414+v410) >> (uint(v412) % 32))
	if base.Ui32(v413) < base.Ui32(v418) {
		goto L50
	} else {
		goto L51
	}
L29:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1656, 4)))
	v303 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297+int32(base.Ui32(v289)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v303)>>(uint(base.I64_extend_i32_u(v289))%64))&int64(1)) != 0 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	goto L28
L31:
	;
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1296, 4)))
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309+v289<<(uint(int32(2))%32))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 256, 4))) = v249
	goto L33
L32:
	;
	goto L33
L33:
	;
	v319 = int32(-1)
	v321 = v289 + int32(1)
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 16, 4)))
	if base.Ui32(v322) <= base.Ui32(v321) {
		v374 = v319
		goto L35
	} else {
		goto L36
	}
L34:
	;
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1404, 4)))
	if base.Ui32(v383) < base.Ui32(v384) {
		v289 = v383
		goto L29
	} else {
		goto L47
	}
L35:
	;
	v383 = v374
	goto L34
L36:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 4)))
	v329 = v324 + int32(base.Ui32(v321)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v330 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 0, 8)))
	v334 = v330 & (int64(-1) << (uint(base.I64_extend_i32_u(v321)) % 64))
	if v334 == int64(0) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 4, 4)))
	v340 = v329 + int32(8)
	v341 = v321
	goto L40
L38:
	;
	goto L39
L39:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v334)>>(uint(base.I64_extend_i32_u(v321&int32(63)))%64)))&int32(1) != 0 {
		goto L44
	} else {
		goto L45
	}
L40:
	;
	if base.Ui32(v337) < base.Ui32(v340) {
		v374 = v319
		goto L35
	} else {
		goto L42
	}
L41:
	;
	v383 = base.I32_wrap_i64(base.I64_ctz(v349)) | v348&int32(-64)
	goto L34
L42:
	;
	v348 = v341 - int32(-64)
	v349 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 8)))
	if v349 == int64(0) {
		v340 = v340 + int32(8)
		v341 = v348
		goto L40
	} else {
		goto L43
	}
L43:
	;
	goto L41
L44:
	;
	v383 = v321
	goto L34
L45:
	;
	goto L46
L46:
	;
	v374 = base.I32_wrap_i64(base.I64_ctz(v334)) | v321&int32(-64)
	goto L35
L47:
	;
	goto L30
L48:
	;
	return v11
L49:
	;
	v526 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 8)))
	v527 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 0, 8)))
	if base.Ui32(v409) < base.Ui32(v414) {
		goto L73
	} else {
		goto L74
	}
L50:
	;
	v420 = v413
	goto L52
L51:
	;
	v420 = v418
	goto L52
L52:
	;
	if base.Ui32(v420) < base.Ui32(int32(2)) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v516 = v408
	v517 = v407
	goto L49
L54:
	;
	goto L55
L55:
	;
	v424 = v407 ^ int32(-1)
	v427 = v407 + v420<<(uint(int32(3))%32)
	v428 = int32(8)
	v429 = v427 - v428
	v431 = v407 + v428
	if base.Ui32(v431) < base.Ui32(v429) {
		goto L58
	} else {
		goto L59
	}
L56:
	;
	v497 = v487
	v498 = v488
	goto L70
L57:
	;
	v487 = v408
	v488 = v407
	goto L56
L58:
	;
	v433 = v429
	goto L60
L59:
	;
	v433 = v431
	goto L60
L60:
	;
	v434 = v424 + v433
	if base.Ui32(v434) < base.Ui32(int32(152)) {
		goto L57
	} else {
		goto L61
	}
L61:
	;
	v438 = v427 - int32(8)
	if base.Ui32(v431) < base.Ui32(v438) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v440 = v438
	goto L64
L63:
	;
	v440 = v431
	goto L64
L64:
	;
	v445 = (v440+v424)&int32(-8) + int32(8)
	if base.B2i32(base.Ui32(v407) < base.Ui32(v408+v445))&base.B2i32(base.Ui32(v408) < base.Ui32(v445+v407)) != 0 {
		goto L57
	} else {
		goto L65
	}
L65:
	;
	v451 = int32(3)
	v454 = int32(base.Ui32(v434)>>(uint(v451)%32)) + int32(1)
	v456 = v454 & int32(1073741822)
	v458 = v456 << (uint(v451) % 32)
	v459 = v408 + v458
	v460 = v458 + v407
	v463 = v407
	v464 = v408
	v465 = v456
	goto L66
L66:
	;
	v471 = int32(0)
	base.Simd_p_fx108(m, v463, v464)
	v478 = int32(16)
	v483 = v465 - int32(2)
	if v483 != 0 {
		v463 = v463 + v478
		v464 = v464 + v478
		v465 = v483
		goto L66
	} else {
		goto L68
	}
L67:
	;
	if v456 == v454 {
		v516 = v459
		v517 = v460
		goto L49
	} else {
		goto L69
	}
L68:
	;
	goto L67
L69:
	;
	v487 = v459
	v488 = v460
	goto L56
L70:
	;
	v507 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 0, 8)))
	v508 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 0, 8))) = v507 | v508
	v511 = int32(8)
	v512 = v497 + v511
	v514 = v498 + v511
	if base.Ui32(v514) < base.Ui32(v429) {
		v497 = v512
		v498 = v514
		goto L70
	} else {
		goto L72
	}
L71:
	;
	v516 = v512
	v517 = v514
	goto L49
L72:
	;
	goto L71
L73:
	;
	v530 = v409
	goto L75
L74:
	;
	v530 = v414
	goto L75
L75:
	;
	v533 = int64(-1)
	if v530&int32(63) != 0 {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v538 = int64(-1)<<(uint(base.I64_extend_i32_u(v530))%64) ^ v533
	goto L78
L77:
	;
	v538 = v533
	goto L78
L78:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 8))) = v526 | v527&v538
	goto L48
L79:
	;
	v549 = int32(0)
	goto L7
}
func F__ZN12ha_partition6repairEP3THDP15st_ha_check_opt(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F__ZN12ha_partition21handle_opt_partitionsEP3THDP15st_ha_check_optj(m, l0, l1, l2, int32(4))
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZN12ha_partition7ft_readEPh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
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
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v151 int64
	_ = v151
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v230 int32
	_ = v230
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4)))
	if v11 == int32(-1) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v230
L2:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 472, 4))) = v220
	v230 = v218
	goto L1
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4))) = int32(-1)
	v218 = int32(137)
	v220 = int32(2)
	goto L2
L4:
	;
	goto L5
L5:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1473, 1))))
	if v18 != int32(1) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78+v11<<(uint(int32(2))%32))), 0, 4)))
	v85 = v82
	v86 = v11
	goto L32
L7:
	;
	v21 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1473, 1))) = uint8(v21)
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1550, 1))))
	if v23 == v21 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v26 = F__ZN12ha_partition21check_parallel_searchEv(m, l0)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L10
L10:
	;
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1487, 1))))
	if v36 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L11:
	;
	return int32(0)
L12:
	;
	v30 = F__ZN12ha_partition15handle_pre_scanEbb(m, l0, v26)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	if v30 != 0 {
		v230 = v30
		goto L1
	} else {
		goto L14
	}
L14:
	;
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))))
	if v32&int32(1) != 0 {
		v230 = v30
		goto L1
	} else {
		goto L15
	}
L15:
	;
	goto L10
L16:
	;
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1492, 1))))
	if v39&int32(1) == int32(0) {
		goto L6
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+v11<<(uint(int32(2))%32))), 0, 4)))
	if v36 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	goto L18
L20:
	;
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1492, 1))))
	if v65 == int32(1) {
		goto L27
	} else {
		goto L28
	}
L21:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1488, 4)))
	if v52 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 340, 4)))
	v57 = m.T0[v56].(func(*base.Module, int32, int32) int32)(m, v48, int32(3))
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L11
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 344, 4)))
	v61 = m.T0[v60].(func(*base.Module, int32, int32, int32) int32)(m, v48, int32(3), v52)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L11
	} else {
		goto L26
	}
L25:
	;
	goto L20
L26:
	;
	goto L20
L27:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 340, 4)))
	v71 = m.T0[v70].(func(*base.Module, int32, int32) int32)(m, v48, int32(28))
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L11
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1496, 4))) = v11
	goto L6
L30:
	;
	goto L29
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4))) = v210
	v218 = v207
	v220 = v209
	goto L2
L32:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 284, 4)))
	v95 = m.T0[v94].(func(*base.Module, int32, int32) int32)(m, v85, l1)
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L11
	} else {
		goto L35
	}
L33:
	;
	v218 = v95
	v220 = int32(2)
	goto L2
L34:
	;
	goto L33
L35:
	;
	if v95 != int32(137) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	if v95 != 0 {
		goto L34
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1487, 1))))
	if v102 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4))) = v86
	v100 = int32(0)
	v207 = v100
	v209 = v100
	v210 = v86
	goto L31
L40:
	;
	v123 = int32(137)
	v124 = int32(2)
	v125 = int32(-1)
	v127 = v86 + int32(1)
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v128) <= base.Ui32(v127) {
		v207 = v123
		v209 = v124
		v210 = v125
		goto L31
	} else {
		goto L46
	}
L41:
	;
	v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1492, 1))))
	if v105&int32(1) == int32(0) {
		goto L40
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+v86<<(uint(int32(2))%32))), 0, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 340, 4)))
	v118 = m.T0[v117].(func(*base.Module, int32, int32) int32)(m, v114, int32(4))
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L11
	} else {
		goto L45
	}
L44:
	;
	goto L43
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1496, 4))) = int32(-1)
	goto L40
L46:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 168, 4)))
	v138 = v86<<(uint(int32(2))%32) + int32(4)
	v139 = v127
	goto L47
L47:
	;
	v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(base.Ui32(v139)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	if int64(base.Ui64(v151)>>(uint(base.I64_extend_i32_u(v139))%64))&int64(1) == int64(0) {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4))) = v139
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4))) = v139
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v138)), 0, 4)))
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1487, 1))))
	if v168 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L49:
	;
	v161 = v139 + int32(1)
	if base.Ui32(v161) < base.Ui32(v128) {
		v138 = v138 + int32(4)
		v139 = v161
		goto L47
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	goto L48
L52:
	;
	v207 = v123
	v209 = v124
	v210 = v125
	goto L31
L53:
	;
	v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1492, 1))))
	if v171&int32(1) == int32(0) {
		v85 = v167
		v86 = v139
		goto L32
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	if v168 == int32(0) {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	goto L55
L57:
	;
	v192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1492, 1))))
	if v192 == int32(1) {
		goto L64
	} else {
		goto L65
	}
L58:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4)))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1488, 4)))
	if v179 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 340, 4)))
	v184 = m.T0[v183].(func(*base.Module, int32, int32) int32)(m, v167, int32(3))
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L11
	} else {
		goto L62
	}
L60:
	;
	goto L61
L61:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 344, 4)))
	v188 = m.T0[v187].(func(*base.Module, int32, int32, int32) int32)(m, v167, int32(3), v179)
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L11
	} else {
		goto L63
	}
L62:
	;
	goto L57
L63:
	;
	goto L57
L64:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4)))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 340, 4)))
	v198 = m.T0[v197].(func(*base.Module, int32, int32) int32)(m, v167, int32(28))
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L11
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1496, 4))) = v139
	v85 = v167
	v86 = v139
	goto L32
L67:
	;
	goto L66
}
