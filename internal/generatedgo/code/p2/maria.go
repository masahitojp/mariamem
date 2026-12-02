package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_maria_flush_log_for_page(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int64
	_ = v9
	var v12 int64
	_ = v12
	var v16 int64
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v9 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(2))), 0, 1))))
	v12 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))))
	v16 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 3, 4))))
	v18 = F_translog_flush(m, v9<<(uint(int64(48))%64)|v12<<(uint(int64(32))%64)|v16)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int32(0)
	} else {
		if v18 != 0 {
			v28 = int32(1)
			return v28
		} else {
			v22 = int32(0)
			if v4 == v22 {
				v28 = v22
				return v28
			} else {
				v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 1535, 1))))
				if v25 != 0 {
					v28 = v22
					return v28
				} else {
					v26 = F__ma_mark_file_changed_now(m, v4)
					mBase = m.M
					v27 = m.ExcPending
					if v27 != 0 {
						return int32(0)
					} else {
						v28 = v22
						return v28
					}
				}
			}
		}
	}
}
func F_maria_ft_nlq_find_relevance(m *base.Module, l0 int32, l1 int32, l2 int32) float32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 float32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int64
	_ = v10
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v33 int64
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v44 int32
	_ = v44
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v55 float64
	_ = v55
	var v58 float32
	_ = v58
	v4 = int32(0)
	v7 = float32(0)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 8)))
	if v10 == int64(-1) {
		return float32(-5)
	} else {
		v16 = l0 + int32(16)
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if int32(2) <= v17 {
			v20 = v17
			v21 = v17
			v23 = v4
			for {
				v29 = int32(base.Ui32(v21) >> (uint(int32(1)) % 32))
				v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v29<<(uint(int32(4))%32))), 0, 8)))
				v34 = base.B2i32(base.Ui64(v10) < base.Ui64(v33))
				if base.Ui64(v10) < base.Ui64(v33) {
					v35 = v23
				} else {
					v35 = v29
				}
				if base.Ui64(v10) < base.Ui64(v33) {
					v36 = v29
				} else {
					v36 = v20
				}
				if int32(1) < v36-v35 {
					v20 = v36
					v21 = v35 + v36
					v23 = v35
					continue
				} else {
					break
				}
				break
			}
			v44 = v35
		} else {
			v44 = v4
		}
		if v17 <= v44 {
			v58 = v7
		} else {
			v52 = v16 + v44<<(uint(int32(4))%32)
			v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 8)))
			if v53 != v10 {
				v58 = v7
			} else {
				v55 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 8)))
				v58 = base.F32_demote_f64(v55)
			}
		}
		return v58
	}
}
func F_maria_ft_parse_init(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v3 == int32(0) {
		v6 = int32(0)
		F_init_tree(m, l0, v6, v6, int32(16), int32(1182), v6, l1, v6)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return
		} else {
			return
		}
	} else {
		return
	}
}
func F_maria_ftparser_call_deinitializer(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v83 int32
	_ = v83
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 18, 1))))
	F_free_root(m, l0+int32(552), int32(0))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 588, 4)))
	if v16 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return
L4:
	;
	if v10 == int32(0) {
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v26 = int32(0)
	goto L6
L6:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1120, 4)))
	v34 = v33 + v26
	v36 = v34 + int32(44)
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
	if v37 != int32(4) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	goto L3
L8:
	;
	v83 = v26 + int32(116)
	if v10*int32(116) != v83 {
		v26 = v83
		goto L6
	} else {
		goto L21
	}
L9:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 588, 4)))
	v42 = v34 + int32(68)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v46 = v40 + v43*int32(72)
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
	if v47 == int32(0) {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v51 = v34 + int32(80)
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 12, 4)))
	if v53 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v54 = m.T0[v53].(func(*base.Module, int32) int32)(m, v46)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L1
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4))) = int32(0)
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
	if v58 != int32(4) {
		goto L8
	} else {
		goto L15
	}
L14:
	;
	goto L13
L15:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 588, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v65 = v61 + v62*int32(72)
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 40, 4)))
	if v66 == int32(0) {
		goto L8
	} else {
		goto L16
	}
L16:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 12, 4)))
	if v70 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v73 = m.T0[v70].(func(*base.Module, int32) int32)(m, v65+int32(36))
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L1
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 40, 4))) = int32(0)
	goto L8
L20:
	;
	goto L19
L21:
	;
	goto L7
}
func F_maria_ftparser_call_initializer(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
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
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	v4 = int32(0)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 588, 4)))
	if v8 == v4 {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1384, 4)))
		v16 = F_my_malloc(m, v12*int32(72), int32(48))
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 588, 4))) = v16
			v21 = int32(0)
			F_init_alloc_root(m, v21, l0+int32(552), int32(65536), v21, v21)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return int32(0)
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 588, 4)))
				if v29 == int32(0) {
					v74 = v4
					return v74
				} else {
					v32 = v29
					if l1 == int32(-1) {
						v47 = int32(0)
						v49 = int32(18542096)
					} else {
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1120, 4)))
						v42 = v39 + l1*int32(116)
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 68, 4)))
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 80, 4)))
						v47 = v43 << (uint(int32(1)) % 32)
						v49 = v46
					}
					v50 = v47 + l2
					v52 = v50 * int32(36)
					v53 = v32 + v52
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
					if v54 != 0 {
						v70 = v32
						v74 = v52 + v70
						return v74
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4))) = int32(1)
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 588, 4)))
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
						if v58 == int32(0) {
							v70 = v57
							v74 = v52 + v70
							return v74
						} else {
							v65 = m.T0[v58].(func(*base.Module, int32) int32)(m, v57+v50*int32(36))
							mBase = m.M
							v66 = m.ExcPending
							if v66 != 0 {
								return int32(0)
							} else {
								if v65 != 0 {
									v74 = int32(0)
								} else {
									v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 588, 4)))
									v70 = v67
									v74 = v52 + v70
								}
								return v74
							}
						}
					}
				}
			}
		}
	} else {
		v32 = v8
		if l1 == int32(-1) {
			v47 = int32(0)
			v49 = int32(18542096)
		} else {
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1120, 4)))
			v42 = v39 + l1*int32(116)
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 68, 4)))
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 80, 4)))
			v47 = v43 << (uint(int32(1)) % 32)
			v49 = v46
		}
		v50 = v47 + l2
		v52 = v50 * int32(36)
		v53 = v32 + v52
		v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
		if v54 != 0 {
			v70 = v32
			v74 = v52 + v70
			return v74
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4))) = int32(1)
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 588, 4)))
			v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
			if v58 == int32(0) {
				v70 = v57
				v74 = v52 + v70
				return v74
			} else {
				v65 = m.T0[v58].(func(*base.Module, int32) int32)(m, v57+v50*int32(36))
				mBase = m.M
				v66 = m.ExcPending
				if v66 != 0 {
					return int32(0)
				} else {
					if v65 != 0 {
						v74 = int32(0)
					} else {
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 588, 4)))
						v70 = v67
						v74 = v52 + v70
					}
					return v74
				}
			}
		}
	}
}
func F_maria_page_write_failure(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	if l0 != 0 {
		v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 336, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 336, 4))) = v4 | int32(2)
		v8 = m.G1
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(368))), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1204, 4))) = v13
	} else {
	}
	return
}
func F_maria_rename(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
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
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int64
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int64
	_ = v85
	var v86 int64
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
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
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	v9 = m.G0
	v11 = v9 - int32(1024)
	m.G0 = v11
	v15 = F_maria_open(m, l0, int32(335544320), int32(32))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		if v15 == int32(0) {
			v21 = m.G1
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(368))), 0, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
			if v25 != int32(44) {
				v173 = v25
				m.G0 = v11 + int32(1024)
				return v173
			} else {
				v33 = F_fn_format(m, v11+int32(512), l0, int32(8951523), int32(8764480), int32(260))
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					return int32(0)
				} else {
					v38 = F_fn_format(m, v11, l0, int32(8951523), int32(8794460), int32(260))
					mBase = m.M
					v39 = m.ExcPending
					if v39 != 0 {
						return int32(0)
					} else {
						v41 = F_access(m, v11, int32(0))
						mBase = m.M
						v42 = m.ExcPending
						if v42 != 0 {
							return int32(0)
						} else {
							if v41 != 0 {
								v173 = int32(44)
								m.G0 = v11 + int32(1024)
								return v173
							} else {
								v49 = F_access(m, v11+int32(512), int32(0))
								mBase = m.M
								v50 = m.ExcPending
								if v50 != 0 {
									return int32(0)
								} else {
									if v49 != 0 {
										v100 = int32(16)
										v108 = F_fn_format(m, v11+int32(512), l0, int32(8951523), int32(8764480), int32(260))
										mBase = m.M
										v109 = m.ExcPending
										if v109 != 0 {
											return int32(0)
										} else {
											v113 = F_fn_format(m, v11, l1, int32(8951523), int32(8764480), int32(260))
											mBase = m.M
											v114 = m.ExcPending
											if v114 != 0 {
												return int32(0)
											} else {
												v117 = F_my_rename_with_symlink(m, v11+int32(512), v11, v100)
												mBase = m.M
												v118 = m.ExcPending
												if v118 != 0 {
													return int32(0)
												} else {
													if v117 != 0 {
														v119 = m.G1
														v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+int32(368))), 0, 4)))
														v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
														v125 = v123
													} else {
														v125 = int32(0)
													}
													v131 = F_fn_format(m, v11+int32(512), l0, int32(8951523), int32(8794460), int32(260))
													mBase = m.M
													v132 = m.ExcPending
													if v132 != 0 {
														return int32(0)
													} else {
														v136 = F_fn_format(m, v11, l1, int32(8951523), int32(8794460), int32(260))
														mBase = m.M
														v137 = m.ExcPending
														if v137 != 0 {
															return int32(0)
														} else {
															v140 = F_my_rename_with_symlink(m, v11+int32(512), v11, v100)
															mBase = m.M
															v141 = m.ExcPending
															if v141 != 0 {
																return int32(0)
															} else {
																if v140 == int32(0) {
																	v173 = v125
																	m.G0 = v11 + int32(1024)
																	return v173
																} else {
																	v144 = m.G1
																	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+int32(368))), 0, 4)))
																	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
																	if v148 == int32(0) {
																		if v148 != 0 {
																			v173 = v148
																		} else {
																			v173 = v125
																		}
																		m.G0 = v11 + int32(1024)
																		return v173
																	} else {
																		if v15 == int32(0) {
																			if v148 != 0 {
																				v173 = v148
																			} else {
																				v173 = v125
																			}
																			m.G0 = v11 + int32(1024)
																			return v173
																		} else {
																			if v148 == int32(44) {
																				if v148 != 0 {
																					v173 = v148
																				} else {
																					v173 = v125
																				}
																				m.G0 = v11 + int32(1024)
																				return v173
																			} else {
																				if v125 != 0 {
																					if v148 != 0 {
																						v173 = v148
																					} else {
																						v173 = v125
																					}
																					m.G0 = v11 + int32(1024)
																					return v173
																				} else {
																					v160 = F_fn_format(m, v11+int32(512), l0, int32(8951523), int32(8764480), int32(260))
																					mBase = m.M
																					v161 = m.ExcPending
																					if v161 != 0 {
																						return int32(0)
																					} else {
																						v165 = F_fn_format(m, v11, l1, int32(8951523), int32(8764480), int32(260))
																						mBase = m.M
																						v166 = m.ExcPending
																						if v166 != 0 {
																							return int32(0)
																						} else {
																							v169 = F_my_rename_with_symlink(m, v11, v11+int32(512), v100)
																							mBase = m.M
																							v170 = m.ExcPending
																							if v170 != 0 {
																								return int32(0)
																							} else {
																								v173 = v148
																								m.G0 = v11 + int32(1024)
																								return v173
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
									} else {
										v173 = int32(44)
										m.G0 = v11 + int32(1024)
										return v173
									}
								}
							}
						}
					}
				}
			}
		} else {
			v51 = int32(16)
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
			v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 1543, 1))))
			if v53 == int32(0) {
				v93 = v51
				F__ma_reset_state(m, v15)
				mBase = m.M
				v96 = m.ExcPending
				if v96 != 0 {
					return int32(0)
				} else {
					v97 = F_maria_close(m, v15)
					mBase = m.M
					v98 = m.ExcPending
					if v98 != 0 {
						return int32(0)
					} else {
						v100 = v93
						v108 = F_fn_format(m, v11+int32(512), l0, int32(8951523), int32(8764480), int32(260))
						mBase = m.M
						v109 = m.ExcPending
						if v109 != 0 {
							return int32(0)
						} else {
							v113 = F_fn_format(m, v11, l1, int32(8951523), int32(8764480), int32(260))
							mBase = m.M
							v114 = m.ExcPending
							if v114 != 0 {
								return int32(0)
							} else {
								v117 = F_my_rename_with_symlink(m, v11+int32(512), v11, v100)
								mBase = m.M
								v118 = m.ExcPending
								if v118 != 0 {
									return int32(0)
								} else {
									if v117 != 0 {
										v119 = m.G1
										v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+int32(368))), 0, 4)))
										v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
										v125 = v123
									} else {
										v125 = int32(0)
									}
									v131 = F_fn_format(m, v11+int32(512), l0, int32(8951523), int32(8794460), int32(260))
									mBase = m.M
									v132 = m.ExcPending
									if v132 != 0 {
										return int32(0)
									} else {
										v136 = F_fn_format(m, v11, l1, int32(8951523), int32(8794460), int32(260))
										mBase = m.M
										v137 = m.ExcPending
										if v137 != 0 {
											return int32(0)
										} else {
											v140 = F_my_rename_with_symlink(m, v11+int32(512), v11, v100)
											mBase = m.M
											v141 = m.ExcPending
											if v141 != 0 {
												return int32(0)
											} else {
												if v140 == int32(0) {
													v173 = v125
													m.G0 = v11 + int32(1024)
													return v173
												} else {
													v144 = m.G1
													v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+int32(368))), 0, 4)))
													v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
													if v148 == int32(0) {
														if v148 != 0 {
															v173 = v148
														} else {
															v173 = v125
														}
														m.G0 = v11 + int32(1024)
														return v173
													} else {
														if v15 == int32(0) {
															if v148 != 0 {
																v173 = v148
															} else {
																v173 = v125
															}
															m.G0 = v11 + int32(1024)
															return v173
														} else {
															if v148 == int32(44) {
																if v148 != 0 {
																	v173 = v148
																} else {
																	v173 = v125
																}
																m.G0 = v11 + int32(1024)
																return v173
															} else {
																if v125 != 0 {
																	if v148 != 0 {
																		v173 = v148
																	} else {
																		v173 = v125
																	}
																	m.G0 = v11 + int32(1024)
																	return v173
																} else {
																	v160 = F_fn_format(m, v11+int32(512), l0, int32(8951523), int32(8764480), int32(260))
																	mBase = m.M
																	v161 = m.ExcPending
																	if v161 != 0 {
																		return int32(0)
																	} else {
																		v165 = F_fn_format(m, v11, l1, int32(8951523), int32(8764480), int32(260))
																		mBase = m.M
																		v166 = m.ExcPending
																		if v166 != 0 {
																			return int32(0)
																		} else {
																			v169 = F_my_rename_with_symlink(m, v11, v11+int32(512), v100)
																			mBase = m.M
																			v170 = m.ExcPending
																			if v170 != 0 {
																				return int32(0)
																			} else {
																				v173 = v148
																				m.G0 = v11 + int32(1024)
																				return v173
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
			} else {
				v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 1529, 1))))
				v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18999194, 0, 1))))
				if v56|v58 != 0 {
					v93 = v51
					F__ma_reset_state(m, v15)
					mBase = m.M
					v96 = m.ExcPending
					if v96 != 0 {
						return int32(0)
					} else {
						v97 = F_maria_close(m, v15)
						mBase = m.M
						v98 = m.ExcPending
						if v98 != 0 {
							return int32(0)
						} else {
							v100 = v93
							v108 = F_fn_format(m, v11+int32(512), l0, int32(8951523), int32(8764480), int32(260))
							mBase = m.M
							v109 = m.ExcPending
							if v109 != 0 {
								return int32(0)
							} else {
								v113 = F_fn_format(m, v11, l1, int32(8951523), int32(8764480), int32(260))
								mBase = m.M
								v114 = m.ExcPending
								if v114 != 0 {
									return int32(0)
								} else {
									v117 = F_my_rename_with_symlink(m, v11+int32(512), v11, v100)
									mBase = m.M
									v118 = m.ExcPending
									if v118 != 0 {
										return int32(0)
									} else {
										if v117 != 0 {
											v119 = m.G1
											v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+int32(368))), 0, 4)))
											v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
											v125 = v123
										} else {
											v125 = int32(0)
										}
										v131 = F_fn_format(m, v11+int32(512), l0, int32(8951523), int32(8794460), int32(260))
										mBase = m.M
										v132 = m.ExcPending
										if v132 != 0 {
											return int32(0)
										} else {
											v136 = F_fn_format(m, v11, l1, int32(8951523), int32(8794460), int32(260))
											mBase = m.M
											v137 = m.ExcPending
											if v137 != 0 {
												return int32(0)
											} else {
												v140 = F_my_rename_with_symlink(m, v11+int32(512), v11, v100)
												mBase = m.M
												v141 = m.ExcPending
												if v141 != 0 {
													return int32(0)
												} else {
													if v140 == int32(0) {
														v173 = v125
														m.G0 = v11 + int32(1024)
														return v173
													} else {
														v144 = m.G1
														v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+int32(368))), 0, 4)))
														v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
														if v148 == int32(0) {
															if v148 != 0 {
																v173 = v148
															} else {
																v173 = v125
															}
															m.G0 = v11 + int32(1024)
															return v173
														} else {
															if v15 == int32(0) {
																if v148 != 0 {
																	v173 = v148
																} else {
																	v173 = v125
																}
																m.G0 = v11 + int32(1024)
																return v173
															} else {
																if v148 == int32(44) {
																	if v148 != 0 {
																		v173 = v148
																	} else {
																		v173 = v125
																	}
																	m.G0 = v11 + int32(1024)
																	return v173
																} else {
																	if v125 != 0 {
																		if v148 != 0 {
																			v173 = v148
																		} else {
																			v173 = v125
																		}
																		m.G0 = v11 + int32(1024)
																		return v173
																	} else {
																		v160 = F_fn_format(m, v11+int32(512), l0, int32(8951523), int32(8764480), int32(260))
																		mBase = m.M
																		v161 = m.ExcPending
																		if v161 != 0 {
																			return int32(0)
																		} else {
																			v165 = F_fn_format(m, v11, l1, int32(8951523), int32(8764480), int32(260))
																			mBase = m.M
																			v166 = m.ExcPending
																			if v166 != 0 {
																				return int32(0)
																			} else {
																				v169 = F_my_rename_with_symlink(m, v11, v11+int32(512), v100)
																				mBase = m.M
																				v170 = m.ExcPending
																				if v170 != 0 {
																					return int32(0)
																				} else {
																					v173 = v148
																					m.G0 = v11 + int32(1024)
																					return v173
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
				} else {
					v60 = F_strlen(m, l0)
					mBase = m.M
					v61 = F_strlen(m, l1)
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 536, 4))) = l1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 528, 4))) = l0
					v64 = int32(1)
					v66 = v60 + v64
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 532, 4))) = v66
					v69 = v61 + v64
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 540, 4))) = v69
					v73 = int32(0)
					v80 = F_translog_write_record(m, v11, int32(31), int32(27394024), v73, v66+v69, int32(4), v11+int32(512), v73, v73)
					mBase = m.M
					v81 = m.ExcPending
					if v81 != 0 {
						return int32(0)
					} else {
						if v80 != 0 {
							v171 = F_maria_close(m, v15)
							mBase = m.M
							v172 = m.ExcPending
							if v172 != 0 {
								return int32(0)
							} else {
								v173 = v64
								m.G0 = v11 + int32(1024)
								return v173
							}
						} else {
							v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8)))
							v83 = F_translog_flush(m, v82)
							mBase = m.M
							v84 = m.ExcPending
							if v84 != 0 {
								return int32(0)
							} else {
								if v83 != 0 {
									v171 = F_maria_close(m, v15)
									mBase = m.M
									v172 = m.ExcPending
									if v172 != 0 {
										return int32(0)
									} else {
										v173 = v64
										m.G0 = v11 + int32(1024)
										return v173
									}
								} else {
									v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8)))
									v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 224, 8)))
									v87 = int32(1)
									v89 = F__ma_update_state_lsns(m, v52, v85, v86, v87, v87)
									mBase = m.M
									v90 = m.ExcPending
									if v90 != 0 {
										return int32(0)
									} else {
										if v89 != 0 {
											v171 = F_maria_close(m, v15)
											mBase = m.M
											v172 = m.ExcPending
											if v172 != 0 {
												return int32(0)
											} else {
												v173 = v64
												m.G0 = v11 + int32(1024)
												return v173
											}
										} else {
											v93 = int32(32784)
											F__ma_reset_state(m, v15)
											mBase = m.M
											v96 = m.ExcPending
											if v96 != 0 {
												return int32(0)
											} else {
												v97 = F_maria_close(m, v15)
												mBase = m.M
												v98 = m.ExcPending
												if v98 != 0 {
													return int32(0)
												} else {
													v100 = v93
													v108 = F_fn_format(m, v11+int32(512), l0, int32(8951523), int32(8764480), int32(260))
													mBase = m.M
													v109 = m.ExcPending
													if v109 != 0 {
														return int32(0)
													} else {
														v113 = F_fn_format(m, v11, l1, int32(8951523), int32(8764480), int32(260))
														mBase = m.M
														v114 = m.ExcPending
														if v114 != 0 {
															return int32(0)
														} else {
															v117 = F_my_rename_with_symlink(m, v11+int32(512), v11, v100)
															mBase = m.M
															v118 = m.ExcPending
															if v118 != 0 {
																return int32(0)
															} else {
																if v117 != 0 {
																	v119 = m.G1
																	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+int32(368))), 0, 4)))
																	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
																	v125 = v123
																} else {
																	v125 = int32(0)
																}
																v131 = F_fn_format(m, v11+int32(512), l0, int32(8951523), int32(8794460), int32(260))
																mBase = m.M
																v132 = m.ExcPending
																if v132 != 0 {
																	return int32(0)
																} else {
																	v136 = F_fn_format(m, v11, l1, int32(8951523), int32(8794460), int32(260))
																	mBase = m.M
																	v137 = m.ExcPending
																	if v137 != 0 {
																		return int32(0)
																	} else {
																		v140 = F_my_rename_with_symlink(m, v11+int32(512), v11, v100)
																		mBase = m.M
																		v141 = m.ExcPending
																		if v141 != 0 {
																			return int32(0)
																		} else {
																			if v140 == int32(0) {
																				v173 = v125
																				m.G0 = v11 + int32(1024)
																				return v173
																			} else {
																				v144 = m.G1
																				v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+int32(368))), 0, 4)))
																				v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
																				if v148 == int32(0) {
																					if v148 != 0 {
																						v173 = v148
																					} else {
																						v173 = v125
																					}
																					m.G0 = v11 + int32(1024)
																					return v173
																				} else {
																					if v15 == int32(0) {
																						if v148 != 0 {
																							v173 = v148
																						} else {
																							v173 = v125
																						}
																						m.G0 = v11 + int32(1024)
																						return v173
																					} else {
																						if v148 == int32(44) {
																							if v148 != 0 {
																								v173 = v148
																							} else {
																								v173 = v125
																							}
																							m.G0 = v11 + int32(1024)
																							return v173
																						} else {
																							if v125 != 0 {
																								if v148 != 0 {
																									v173 = v148
																								} else {
																									v173 = v125
																								}
																								m.G0 = v11 + int32(1024)
																								return v173
																							} else {
																								v160 = F_fn_format(m, v11+int32(512), l0, int32(8951523), int32(8764480), int32(260))
																								mBase = m.M
																								v161 = m.ExcPending
																								if v161 != 0 {
																									return int32(0)
																								} else {
																									v165 = F_fn_format(m, v11, l1, int32(8951523), int32(8764480), int32(260))
																									mBase = m.M
																									v166 = m.ExcPending
																									if v166 != 0 {
																										return int32(0)
																									} else {
																										v169 = F_my_rename_with_symlink(m, v11, v11+int32(512), v100)
																										mBase = m.M
																										v170 = m.ExcPending
																										if v170 != 0 {
																											return int32(0)
																										} else {
																											v173 = v148
																											m.G0 = v11 + int32(1024)
																											return v173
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
func F_maria_repair_parallel(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v11 int64
	_ = v11
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int64
	_ = v54
	var v55 int32
	_ = v55
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int64
	_ = v121
	var v124 int32
	_ = v124
	var v129 int64
	_ = v129
	var v133 int64
	_ = v133
	var v137 int64
	_ = v137
	var v145 int32
	_ = v145
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v157 int64
	_ = v157
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v177 int64
	_ = v177
	var v181 int64
	_ = v181
	var v185 int64
	_ = v185
	var v189 int64
	_ = v189
	var v193 int64
	_ = v193
	var v197 int64
	_ = v197
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v245, v245__h uint64
	_, _ = v245, v245__h
	var v264 int32
	_ = v264
	var v280, v280__h uint64
	_, _ = v280, v280__h
	var v306 int32
	_ = v306
	var v321 int32
	_ = v321
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v406 int32
	_ = v406
	var v449 int32
	_ = v449
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v455 int64
	_ = v455
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v460 int64
	_ = v460
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v468 int32
	_ = v468
	var v474 int32
	_ = v474
	var v477 int32
	_ = v477
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v506 int32
	_ = v506
	var v508 int32
	_ = v508
	var v510 int32
	_ = v510
	var v512 int32
	_ = v512
	var v515 int32
	_ = v515
	var v517 int32
	_ = v517
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v524 int32
	_ = v524
	var v531 int32
	_ = v531
	var v543 int32
	_ = v543
	var v545 int32
	_ = v545
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v565 int32
	_ = v565
	var v569 int32
	_ = v569
	var v575 int32
	_ = v575
	var v588 int32
	_ = v588
	var v593 int32
	_ = v593
	var v620 int32
	_ = v620
	var v621 int32
	_ = v621
	var v624 int32
	_ = v624
	var v627 int32
	_ = v627
	var v638 int32
	_ = v638
	var v686 int32
	_ = v686
	var v691 int32
	_ = v691
	var v699 int32
	_ = v699
	var v704 int64
	_ = v704
	var v717 int32
	_ = v717
	var v718 int32
	_ = v718
	var v721 int32
	_ = v721
	var v722 int32
	_ = v722
	var v723 int32
	_ = v723
	var v726 int32
	_ = v726
	var v729 int32
	_ = v729
	var v730 int32
	_ = v730
	var v735 int32
	_ = v735
	var v736 int32
	_ = v736
	var v737 int64
	_ = v737
	var v742 int32
	_ = v742
	var v746 int32
	_ = v746
	var v754 int32
	_ = v754
	var v757 int64
	_ = v757
	var v788 int64
	_ = v788
	var v791 int64
	_ = v791
	var v800 int64
	_ = v800
	var v845 int32
	_ = v845
	var v848 int32
	_ = v848
	var v849 int32
	_ = v849
	var v850 int32
	_ = v850
	var v851 int32
	_ = v851
	var v860 int32
	_ = v860
	var v861 int32
	_ = v861
	var v894 int32
	_ = v894
	var v901 int32
	_ = v901
	var v902 int32
	_ = v902
	var v947 int64
	_ = v947
	var v949 int64
	_ = v949
	var v972 int64
	_ = v972
	var v991 int64
	_ = v991
	var v992 int64
	_ = v992
	var v994 int64
	_ = v994
	var v1002 int64
	_ = v1002
	var v1003 int64
	_ = v1003
	var v1004 int32
	_ = v1004
	var v1005 int32
	_ = v1005
	var v1006 int32
	_ = v1006
	var v1011 int32
	_ = v1011
	var v1012 int32
	_ = v1012
	var v1015 int32
	_ = v1015
	var v1019 int32
	_ = v1019
	var v1020 int64
	_ = v1020
	var v1022 int32
	_ = v1022
	var v1027, v1027__h uint64
	_, _ = v1027, v1027__h
	var v1030 int32
	_ = v1030
	var v1032 int32
	_ = v1032
	var v1043 int64
	_ = v1043
	var v1045 int32
	_ = v1045
	var v1047 int32
	_ = v1047
	var v1076 int32
	_ = v1076
	var v1077 int32
	_ = v1077
	var v1080 int32
	_ = v1080
	var v1083 int32
	_ = v1083
	var v1085 int32
	_ = v1085
	var v1093 int32
	_ = v1093
	var v1095 int32
	_ = v1095
	var v1096 int32
	_ = v1096
	var v1101 int32
	_ = v1101
	var v1111 int32
	_ = v1111
	var v1112 int32
	_ = v1112
	var v1113 int32
	_ = v1113
	var v1114 int32
	_ = v1114
	var v1122 int32
	_ = v1122
	var v1123 int32
	_ = v1123
	var v1127 int32
	_ = v1127
	var v1129 int32
	_ = v1129
	var v1131 int32
	_ = v1131
	var v1139 int64
	_ = v1139
	var v1142 int32
	_ = v1142
	var v1146 int32
	_ = v1146
	var v1154 int32
	_ = v1154
	var v1156 int32
	_ = v1156
	var v1157 int32
	_ = v1157
	var v1161 int32
	_ = v1161
	var v1163 int32
	_ = v1163
	var v1165 int32
	_ = v1165
	var v1166 int32
	_ = v1166
	var v1171 int32
	_ = v1171
	var v1176 int32
	_ = v1176
	var v1211 int32
	_ = v1211
	var v1212 int32
	_ = v1212
	var v1213 int32
	_ = v1213
	var v1216 int32
	_ = v1216
	var v1217 int32
	_ = v1217
	var v1222 int32
	_ = v1222
	var v1225 int32
	_ = v1225
	var v1226 int32
	_ = v1226
	var v1228 int32
	_ = v1228
	var v1229 int32
	_ = v1229
	var v1230 int32
	_ = v1230
	var v1235 int32
	_ = v1235
	var v1238 int32
	_ = v1238
	var v1239 int32
	_ = v1239
	var v1241 int32
	_ = v1241
	var v1242 int32
	_ = v1242
	var v1243 int32
	_ = v1243
	var v1247 int32
	_ = v1247
	var v1249 int32
	_ = v1249
	var v1250 int32
	_ = v1250
	var v1255 int32
	_ = v1255
	var v1294 int32
	_ = v1294
	var v1295 int32
	_ = v1295
	var v1296 int32
	_ = v1296
	var v1299 int32
	_ = v1299
	var v1300 int32
	_ = v1300
	var v1301 int32
	_ = v1301
	var v1308 int32
	_ = v1308
	var v1311 int32
	_ = v1311
	var v1315 int32
	_ = v1315
	var v1323 int32
	_ = v1323
	var v1357 int32
	_ = v1357
	var v1358 int32
	_ = v1358
	var v1359 int32
	_ = v1359
	var v1364 int64
	_ = v1364
	var v1365 int64
	_ = v1365
	var v1379 int32
	_ = v1379
	var v1408 int32
	_ = v1408
	var v1414 int32
	_ = v1414
	var v1418 int32
	_ = v1418
	var v1421 int32
	_ = v1421
	var v1422 int32
	_ = v1422
	var v1423 int32
	_ = v1423
	var v1427 int32
	_ = v1427
	var v1428 int32
	_ = v1428
	var v1430 int32
	_ = v1430
	var v1437 int32
	_ = v1437
	var v1438 int32
	_ = v1438
	var v1439 int32
	_ = v1439
	var v1446 int32
	_ = v1446
	var v1450 int32
	_ = v1450
	var v1451 int32
	_ = v1451
	var v1455 int32
	_ = v1455
	var v1460 int32
	_ = v1460
	var v1465 int32
	_ = v1465
	var v1470 int32
	_ = v1470
	var v1484 int32
	_ = v1484
	var v1486 int32
	_ = v1486
	var v1487 int32
	_ = v1487
	var v1490 int32
	_ = v1490
	var v1495 int32
	_ = v1495
	var v1500 int32
	_ = v1500
	var v1505 int32
	_ = v1505
	var v1521 int32
	_ = v1521
	var v1527 int32
	_ = v1527
	var v1528 int32
	_ = v1528
	var v1529 int32
	_ = v1529
	var v1532 int32
	_ = v1532
	var v1533 int64
	_ = v1533
	var v1536 int32
	_ = v1536
	var v1540 int32
	_ = v1540
	var v1544 int32
	_ = v1544
	var v1549 int64
	_ = v1549
	var v1553 int64
	_ = v1553
	var v1557 int64
	_ = v1557
	var v1561 int64
	_ = v1561
	var v1565 int32
	_ = v1565
	var v1567 int32
	_ = v1567
	var v1570 int32
	_ = v1570
	var v1573 int32
	_ = v1573
	var v1590 int32
	_ = v1590
	var v1591 int32
	_ = v1591
	var v1593 int32
	_ = v1593
	var v1600 int32
	_ = v1600
	var v1601 int32
	_ = v1601
	var v1603 int32
	_ = v1603
	var v1604 int32
	_ = v1604
	var v1619 int32
	_ = v1619
	var v1621 int32
	_ = v1621
	var v1622 int32
	_ = v1622
	var v1627 int32
	_ = v1627
	var v1629 int32
	_ = v1629
	var v1633 int32
	_ = v1633
	var v1636 int64
	_ = v1636
	var v1637 int64
	_ = v1637
	var v1638 int64
	_ = v1638
	var v1639 int64
	_ = v1639
	var v1642 int64
	_ = v1642
	var v1647 int32
	_ = v1647
	var v1648 int32
	_ = v1648
	var v1652 int32
	_ = v1652
	var v1653 int32
	_ = v1653
	var v1655 int32
	_ = v1655
	var v1658 int32
	_ = v1658
	var v1662 int32
	_ = v1662
	var v1669 int32
	_ = v1669
	var v1673 int32
	_ = v1673
	var v1678 int32
	_ = v1678
	var v1713 int32
	_ = v1713
	var v1716 int64
	_ = v1716
	var v1717 int64
	_ = v1717
	var v1718 int64
	_ = v1718
	var v1719 int64
	_ = v1719
	var v1722 int64
	_ = v1722
	var v1725 int32
	_ = v1725
	var v1729 int32
	_ = v1729
	var v1730 int32
	_ = v1730
	var v1734 int32
	_ = v1734
	var v1735 int32
	_ = v1735
	var v1737 int32
	_ = v1737
	var v1740 int32
	_ = v1740
	var v1747 int32
	_ = v1747
	var v1748 int32
	_ = v1748
	var v1791 int32
	_ = v1791
	var v1836 int32
	_ = v1836
	var v1837 int32
	_ = v1837
	var v1881 int32
	_ = v1881
	var v1882 int32
	_ = v1882
	var v1884 int32
	_ = v1884
	var v1886 int32
	_ = v1886
	var v1888 int32
	_ = v1888
	var v1889 int32
	_ = v1889
	var v1890 int32
	_ = v1890
	var v1891 int32
	_ = v1891
	var v1896 int32
	_ = v1896
	var v1897 int32
	_ = v1897
	var v1899 int32
	_ = v1899
	var v1905 int32
	_ = v1905
	var v1906 int32
	_ = v1906
	var v1919 int32
	_ = v1919
	var v1941 int32
	_ = v1941
	var v1944 int32
	_ = v1944
	var v1946 int32
	_ = v1946
	var v1948 int64
	_ = v1948
	var v1950 int64
	_ = v1950
	var v1954 int32
	_ = v1954
	var v1956 int32
	_ = v1956
	var v1959 int32
	_ = v1959
	var v1960 int64
	_ = v1960
	var v1969 int32
	_ = v1969
	var v1970 int32
	_ = v1970
	var v1971 int32
	_ = v1971
	var v1973 int32
	_ = v1973
	var v1974 int32
	_ = v1974
	var v1976 int32
	_ = v1976
	var v1978 int32
	_ = v1978
	var v1987 int32
	_ = v1987
	var v1992 int64
	_ = v1992
	var v2023 int32
	_ = v2023
	var v2024 int32
	_ = v2024
	var v2025 int32
	_ = v2025
	var v2026 int32
	_ = v2026
	var v2032 int64
	_ = v2032
	var v2077 int32
	_ = v2077
	var v2078 int32
	_ = v2078
	var v2079 int32
	_ = v2079
	var v2082 int64
	_ = v2082
	var v2085 int32
	_ = v2085
	var v2086 int32
	_ = v2086
	var v2087 int32
	_ = v2087
	var v2088 int32
	_ = v2088
	var v2091 int32
	_ = v2091
	var v2092 int32
	_ = v2092
	var v2093 int32
	_ = v2093
	var v2094 int32
	_ = v2094
	var v2096 int32
	_ = v2096
	var v2097 int32
	_ = v2097
	var v2098 int32
	_ = v2098
	var v2104 int32
	_ = v2104
	var v2105 int32
	_ = v2105
	var v2113 int32
	_ = v2113
	var v2149 int32
	_ = v2149
	var v2151 int32
	_ = v2151
	var v2152 int32
	_ = v2152
	var v2154 int32
	_ = v2154
	var v2162 int32
	_ = v2162
	var v2201 int32
	_ = v2201
	var v2202 int32
	_ = v2202
	var v2208 int32
	_ = v2208
	var v2209 int32
	_ = v2209
	var v2213 int32
	_ = v2213
	var v2216 int32
	_ = v2216
	var v2218 int32
	_ = v2218
	var v2222 int32
	_ = v2222
	var v2226 int32
	_ = v2226
	var v2230 int32
	_ = v2230
	var v2254 int32
	_ = v2254
	var v2255 int32
	_ = v2255
	var v2257 int32
	_ = v2257
	var v2258 int32
	_ = v2258
	var v2262 int32
	_ = v2262
	var v2266 int32
	_ = v2266
	var v2268 int32
	_ = v2268
	var v2272 int32
	_ = v2272
	var v2274 int32
	_ = v2274
	var v2298 int32
	_ = v2298
	var v2321 int32
	_ = v2321
	var v2322 int32
	_ = v2322
	var v2324 int32
	_ = v2324
	var v2326 int32
	_ = v2326
	var v2342 int32
	_ = v2342
	var v2350 int32
	_ = v2350
	var v2372 int32
	_ = v2372
	var v2373 int32
	_ = v2373
	var v2376 int32
	_ = v2376
	var v2379 int32
	_ = v2379
	var v2380 int64
	_ = v2380
	var v2389 int32
	_ = v2389
	var v2392 int32
	_ = v2392
	var v2397 int32
	_ = v2397
	var v2398 int32
	_ = v2398
	var v2401 int32
	_ = v2401
	var v2403 int32
	_ = v2403
	var v2404 int32
	_ = v2404
	var v2408 int32
	_ = v2408
	var v2409 int32
	_ = v2409
	var v2410 int32
	_ = v2410
	var v2413 int32
	_ = v2413
	var v2421 int32
	_ = v2421
	var v2424 int32
	_ = v2424
	var v2425 int32
	_ = v2425
	var v2429 int32
	_ = v2429
	var v2430 int32
	_ = v2430
	var v2431 int32
	_ = v2431
	var v2432 int32
	_ = v2432
	var v2433 int32
	_ = v2433
	var v2436 int64
	_ = v2436
	var v2439 int32
	_ = v2439
	var v2440 int32
	_ = v2440
	var v2441 int32
	_ = v2441
	var v2442 int32
	_ = v2442
	var v2443 int32
	_ = v2443
	var v2444 int32
	_ = v2444
	var v2445 int32
	_ = v2445
	var v2446 int32
	_ = v2446
	var v2448 int32
	_ = v2448
	var v2449 int32
	_ = v2449
	var v2453 int32
	_ = v2453
	var v2454 int32
	_ = v2454
	var v2471 int32
	_ = v2471
	var v2479 int32
	_ = v2479
	var v2503 int32
	_ = v2503
	var v2506 int32
	_ = v2506
	var v2509 int32
	_ = v2509
	var v2515 int32
	_ = v2515
	var v2517 int32
	_ = v2517
	var v2519 int32
	_ = v2519
	var v2520 int32
	_ = v2520
	var v2524 int32
	_ = v2524
	var v2525 int32
	_ = v2525
	var v2567 int32
	_ = v2567
	var v2569 int32
	_ = v2569
	var v2570 int32
	_ = v2570
	var v2572 int32
	_ = v2572
	var v2578 int32
	_ = v2578
	var v2579 int32
	_ = v2579
	var v2580 int32
	_ = v2580
	var v2581 int32
	_ = v2581
	var v2583 int32
	_ = v2583
	var v2586 int32
	_ = v2586
	var v2587 int32
	_ = v2587
	var v2588 int32
	_ = v2588
	var v2596 int32
	_ = v2596
	var v2597 int32
	_ = v2597
	var v2598 int32
	_ = v2598
	var v2599 int32
	_ = v2599
	var v2600 int32
	_ = v2600
	var v2603 int32
	_ = v2603
	var v2605 int32
	_ = v2605
	var v2606 int32
	_ = v2606
	var v2618 int32
	_ = v2618
	var v2619 int32
	_ = v2619
	var v2705 int32
	_ = v2705
	var v2706 int32
	_ = v2706
	var v2712 int32
	_ = v2712
	var v2716 int32
	_ = v2716
	var v2719 int32
	_ = v2719
	var v2720 int64
	_ = v2720
	var v2721 int32
	_ = v2721
	var v2722 int32
	_ = v2722
	var v2723 int32
	_ = v2723
	var v2731 int32
	_ = v2731
	var v2739 int64
	_ = v2739
	var v2741 int32
	_ = v2741
	var v2743 int32
	_ = v2743
	var v2762 int32
	_ = v2762
	var v2770 float64
	_ = v2770
	var v2772 int64
	_ = v2772
	var v2773 int64
	_ = v2773
	var v2774 int64
	_ = v2774
	var v2776 int64
	_ = v2776
	var v2779 float64
	_ = v2779
	var v2785 float64
	_ = v2785
	var v2788 float64
	_ = v2788
	var v2790 int32
	_ = v2790
	var v2797 int32
	_ = v2797
	var v2798 int32
	_ = v2798
	var v2800 float64
	_ = v2800
	var v2805 int32
	_ = v2805
	var v2813 int64
	_ = v2813
	var v2815 int32
	_ = v2815
	var v2817 int32
	_ = v2817
	var v2844 float64
	_ = v2844
	var v2846 int64
	_ = v2846
	var v2847 int64
	_ = v2847
	var v2849 int64
	_ = v2849
	var v2857 float64
	_ = v2857
	var v2860 float64
	_ = v2860
	var v2862 int32
	_ = v2862
	var v2867 int32
	_ = v2867
	var v2868 int32
	_ = v2868
	var v2916 int32
	_ = v2916
	var v2922 int32
	_ = v2922
	var v2930 int32
	_ = v2930
	var v2955 int32
	_ = v2955
	var v2959 int32
	_ = v2959
	var v2963 int32
	_ = v2963
	var v2966 int32
	_ = v2966
	var v2967 int32
	_ = v2967
	var v2972 int32
	_ = v2972
	var v2973 int32
	_ = v2973
	var v2980 int32
	_ = v2980
	var v2986 int32
	_ = v2986
	var v3017 int32
	_ = v3017
	var v3021 int32
	_ = v3021
	var v3023 int32
	_ = v3023
	var v3024 int32
	_ = v3024
	var v3026 int32
	_ = v3026
	var v3027 int32
	_ = v3027
	var v3031 int32
	_ = v3031
	var v3032 int32
	_ = v3032
	var v3033 int32
	_ = v3033
	var v3034 int32
	_ = v3034
	var v3035 int32
	_ = v3035
	var v3040 int32
	_ = v3040
	var v3041 int32
	_ = v3041
	var v3042 int64
	_ = v3042
	var v3046 int64
	_ = v3046
	var v3053 int32
	_ = v3053
	var v3055 int64
	_ = v3055
	var v3060 int32
	_ = v3060
	var v3062 int32
	_ = v3062
	var v3067 int64
	_ = v3067
	var v3070 int32
	_ = v3070
	var v3071 int64
	_ = v3071
	var v3073 int64
	_ = v3073
	var v3079 int32
	_ = v3079
	var v3081 int32
	_ = v3081
	var v3082 int32
	_ = v3082
	var v3085 int64
	_ = v3085
	var v3090 int64
	_ = v3090
	var v3091 int64
	_ = v3091
	var v3097 int32
	_ = v3097
	var v3101 int32
	_ = v3101
	var v3102 int32
	_ = v3102
	var v3105 int64
	_ = v3105
	var v3109 int32
	_ = v3109
	var v3114 int64
	_ = v3114
	var v3117 int32
	_ = v3117
	var v3120 int64
	_ = v3120
	var v3121 int64
	_ = v3121
	var v3122 int64
	_ = v3122
	var v3124 int32
	_ = v3124
	var v3125 int32
	_ = v3125
	var v3127 int32
	_ = v3127
	var v3128 int32
	_ = v3128
	var v3131 int32
	_ = v3131
	var v3134 int32
	_ = v3134
	var v3135 int32
	_ = v3135
	var v3141 int32
	_ = v3141
	var v3143 int32
	_ = v3143
	var v3146 int32
	_ = v3146
	var v3148 int32
	_ = v3148
	var v3149 int32
	_ = v3149
	var v3150 int64
	_ = v3150
	var v3151 int32
	_ = v3151
	var v3153 int32
	_ = v3153
	var v3154 int32
	_ = v3154
	var v3157 int32
	_ = v3157
	var v3160 int32
	_ = v3160
	var v3161 int32
	_ = v3161
	var v3167 int32
	_ = v3167
	var v3168 int32
	_ = v3168
	var v3171 int64
	_ = v3171
	var v3174 int32
	_ = v3174
	var v3176 int32
	_ = v3176
	var v3182 int32
	_ = v3182
	var v3184 int64
	_ = v3184
	var v3188 int32
	_ = v3188
	var v3190 int32
	_ = v3190
	var v3196 int32
	_ = v3196
	var v3197 int32
	_ = v3197
	var v3198 int32
	_ = v3198
	var v3200 int32
	_ = v3200
	var v3201 int64
	_ = v3201
	var v3203 int32
	_ = v3203
	var v3204, v3204__h uint64
	_, _ = v3204, v3204__h
	var v3207 int32
	_ = v3207
	var v3208, v3208__h uint64
	_, _ = v3208, v3208__h
	var v3211 int32
	_ = v3211
	var v3212, v3212__h uint64
	_, _ = v3212, v3212__h
	var v3216, v3216__h uint64
	_, _ = v3216, v3216__h
	var v3218, v3218__h uint64
	_, _ = v3218, v3218__h
	var v3220, v3220__h uint64
	_, _ = v3220, v3220__h
	var v3221 int64
	_ = v3221
	var v3232 int32
	_ = v3232
	var v3237 int32
	_ = v3237
	var v3243 int32
	_ = v3243
	var v3254 int32
	_ = v3254
	var v3258 int32
	_ = v3258
	var v3269 int64
	_ = v3269
	var v3277 int32
	_ = v3277
	var v3283 int32
	_ = v3283
	var v3284 int32
	_ = v3284
	var v3287 int32
	_ = v3287
	var v3288 int32
	_ = v3288
	var v3289 int32
	_ = v3289
	var v3290 int32
	_ = v3290
	var v3297 int32
	_ = v3297
	var v3298 int32
	_ = v3298
	var v3299 int32
	_ = v3299
	var v3303 int32
	_ = v3303
	var v3308 int32
	_ = v3308
	var v3309 int32
	_ = v3309
	var v3313 int32
	_ = v3313
	var v3314 int32
	_ = v3314
	var v3315 int32
	_ = v3315
	var v3318 int64
	_ = v3318
	var v3319 int32
	_ = v3319
	var v3322 int32
	_ = v3322
	var v3326 int32
	_ = v3326
	var v3327 int32
	_ = v3327
	var v3328 int32
	_ = v3328
	var v3330 int32
	_ = v3330
	var v3338 int32
	_ = v3338
	var v3339 int32
	_ = v3339
	var v3345 int32
	_ = v3345
	var v3346 int32
	_ = v3346
	var v3347 int32
	_ = v3347
	var v3348 int32
	_ = v3348
	var v3351 int32
	_ = v3351
	var v3354 int32
	_ = v3354
	var v3355 int32
	_ = v3355
	var v3358 int32
	_ = v3358
	var v3361 int32
	_ = v3361
	var v3362 int32
	_ = v3362
	var v3368 int32
	_ = v3368
	var v3370 int32
	_ = v3370
	var v3372 int32
	_ = v3372
	var v3373 int32
	_ = v3373
	var v3374 int32
	_ = v3374
	var v3377 int32
	_ = v3377
	var v3378 int32
	_ = v3378
	var v3382 int32
	_ = v3382
	var v3383 int32
	_ = v3383
	var v3387 int32
	_ = v3387
	var v3388 int32
	_ = v3388
	var v3392 int32
	_ = v3392
	var v3393 int32
	_ = v3393
	var v3394 int32
	_ = v3394
	var v3398 int32
	_ = v3398
	var v3399 int32
	_ = v3399
	var v3403 int32
	_ = v3403
	var v3407 int32
	_ = v3407
	var v3410 int32
	_ = v3410
	var v3411 int32
	_ = v3411
	var v3412 int32
	_ = v3412
	var v3418 int32
	_ = v3418
	var v3419 int32
	_ = v3419
	var v3420 int64
	_ = v3420
	var v3422 int32
	_ = v3422
	var v3426 int32
	_ = v3426
	var v3428 int32
	_ = v3428
	var v3431 int32
	_ = v3431
	var v3433 int32
	_ = v3433
	var v3436 int32
	_ = v3436
	var v3439 int32
	_ = v3439
	var v3442 int32
	_ = v3442
	var v3445 int32
	_ = v3445
	var v3449 int32
	_ = v3449
	var v3453 int32
	_ = v3453
	var v3457 int32
	_ = v3457
	var v3460 int32
	_ = v3460
	var v3464 int32
	_ = v3464
	var v3468 int32
	_ = v3468
	var v3470 int32
	_ = v3470
	var v3472 int32
	_ = v3472
	var v3478 int32
	_ = v3478
	var v3482 int32
	_ = v3482
	var v3493 int32
	_ = v3493
	var v3498 int32
	_ = v3498
	var v3499 int32
	_ = v3499
	var v3500 int32
	_ = v3500
	var v3501 int32
	_ = v3501
	var v3502 int32
	_ = v3502
	var v3508 int32
	_ = v3508
	var v3509 int32
	_ = v3509
	var v3511 int32
	_ = v3511
	var v3514 int32
	_ = v3514
	var v3516 int32
	_ = v3516
	var v3517 int32
	_ = v3517
	var v3519 int32
	_ = v3519
	var v3524 int32
	_ = v3524
	var v3525 int32
	_ = v3525
	var v3526 int32
	_ = v3526
	var v3533 int32
	_ = v3533
	var v3535 int32
	_ = v3535
	var v3543 int32
	_ = v3543
	var v3545 int32
	_ = v3545
	var v3547 int32
	_ = v3547
	var v3548 int32
	_ = v3548
	var v3550 int32
	_ = v3550
	var v3552 int32
	_ = v3552
	var v3553 int32
	_ = v3553
	var v3555 int32
	_ = v3555
	var v3558 int32
	_ = v3558
	var v3563 int32
	_ = v3563
	var v3565 int32
	_ = v3565
	var v3568 int32
	_ = v3568
	var v3570 int32
	_ = v3570
	var v3574 int32
	_ = v3574
	var v3577 int32
	_ = v3577
	var v3584 int32
	_ = v3584
	var v3596 int32
	_ = v3596
	var v3598 int32
	_ = v3598
	var v3608 int32
	_ = v3608
	var v3609 int32
	_ = v3609
	var v3618 int32
	_ = v3618
	var v3622 int32
	_ = v3622
	var v3628 int32
	_ = v3628
	var v3641 int32
	_ = v3641
	var v3646 int32
	_ = v3646
	var v3673 int32
	_ = v3673
	var v3674 int32
	_ = v3674
	var v3677 int32
	_ = v3677
	var v3680 int32
	_ = v3680
	var v3691 int32
	_ = v3691
	var v3739 int32
	_ = v3739
	var v3744 int32
	_ = v3744
	var v3752 int32
	_ = v3752
	var v3757 int32
	_ = v3757
	var v3759 int32
	_ = v3759
	v5 = int32(0)
	v11 = int64(0)
	v42 = m.G0
	v44 = v42 - int32(6832)
	m.G0 = v44
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1543, 1))))
	if v47 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1529, 1))))
	if v50 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v53 = int32(48)
	goto L3
L3:
	;
	v54 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 24, 8)))
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2810, 1))))
	if v55&int32(64) == int32(0) {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	v51 = int32(48)
	goto L6
L5:
	;
	v51 = int32(32816)
	goto L6
L6:
	;
	v53 = v51
	goto L3
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 160, 4))) = l2
	F_printf(m, int32(8950325), v44+int32(160))
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	base.MemoryFill(m, v44+int32(2704), int32(0), int32(160))
	v83 = int32(1)
	v84 = int32(-1)
	v91 = F_initialize_variables_for_repair(m, l0, v44+int32(2352), v44+int32(2896), l1, l3, v44+int32(200))
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L10
	} else {
		goto L15
	}
L10:
	;
	return int32(0)
L11:
	;
	v69 = v44 + int32(2864)
	v71 = F_longlong10_to_str(m, v54, v69, int32(-10))
	mBase = m.M
	goto L12
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 144, 4))) = v69
	F_printf(m, int32(8933738), v44+int32(144))
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L10
	} else {
		goto L13
	}
L13:
	;
	goto L9
L14:
	;
	F__ma_reset_state(m, l1)
	mBase = m.M
	v3283 = m.ExcPending
	if v3283 != 0 {
		goto L10
	} else {
		goto L470
	}
L15:
	;
	if v91 != 0 {
		v3243 = v83
		v3254 = v5
		v3258 = v84
		v3269 = v11
		v3277 = v5
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1543, 1))))
	if v93 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	F__ma_tmp_disable_logging_for_table(m, l1, int32(0))
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L10
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2811, 1))))
	if v97&int32(4) == int32(0) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	goto L19
L21:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1136, 4)))
	v103 = v102
	goto L23
L22:
	;
	v103 = v5
	goto L23
L23:
	;
	if l3 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2728, 4))) = int32(0)
	goto L26
L25:
	;
	goto L26
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2376, 4))) = int32(0)
	v116 = m.G0
	v118 = v116 - int32(32)
	v120 = v118 + int32(16)
	v121 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 8))) = v121
	v124 = v118 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 8))) = v121
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 8, 8))) = v121
	v129 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+int32(2352))), 0, 8))) = v129
	v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+int32(2360))), 0, 8))) = v133
	v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+int32(2368))), 0, 8))) = v137
	goto L29
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2428, 4))) = int32(0)
	v145 = v44 + int32(2380)
	v152 = m.G0
	v154 = v152 - int32(48)
	v156 = v154 + int32(8)
	v157 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 8))) = v157
	v160 = v154 + int32(16)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 8))) = v157
	v164 = v154 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 8))) = v157
	v168 = v154 + int32(32)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 8))) = v157
	v172 = v154 + int32(40)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 8))) = v157
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 8))) = v157
	v177 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 8))) = v177
	v181 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+int32(2388))), 0, 8))) = v181
	v185 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+int32(2396))), 0, 8))) = v185
	v189 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+int32(2404))), 0, 8))) = v189
	v193 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+int32(2412))), 0, 8))) = v193
	v197 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+int32(2420))), 0, 8))) = v197
	goto L31
L29:
	;
	goto L30
L30:
	;
	goto L27
L31:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2872, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 920, 4)))
	v206 = F_my_malloc(m, v200*(v201+int32(6448)), int32(65536))
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L10
	} else {
		goto L33
	}
L32:
	;
	v3243 = v449
	v3254 = int32(0)
	v3258 = v3237
	v3269 = v11
	v3277 = v93
	goto L14
L33:
	;
	if v206 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	if v200 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	goto L36
L36:
	;
	F__ma_check_print_error(m, l0, int32(8479140), int32(0))
	mBase = m.M
	v3232 = m.ExcPending
	if v3232 != 0 {
		goto L10
	} else {
		goto L469
	}
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2448, 4))) = v206
	v449 = int32(1)
	v451 = l0 + int32(101384)
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 776, 4)))
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2864, 4)))
	v455 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1136, 4))))
	v458 = F_init_io_cache_ext(m, v451, v452, v453, v449, v455, v449, int32(16))
	mBase = m.M
	v459 = m.ExcPending
	if v459 != 0 {
		goto L10
	} else {
		goto L49
	}
L38:
	;
	v211 = v201 + int32(4096)
	v213 = v200 * int32(2352)
	if base.Ui32(int32(4)) <= base.Ui32(v200) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v216 = v206 + v213
	v220 = v200 & int32(-4)
	v223 = v206
	v226 = v220
	v245, v245__h = 0x100000000, 0x300000002
	goto L42
L40:
	;
	v321 = v5
	goto L41
L41:
	;
	v358 = v206 + v321*int32(2352)
	v361 = v200 - v321
	v363 = v206 + (v211*v321 + v213)
	goto L46
L42:
	;
	v264 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223+int32(9404))), 0, 4))) = v264
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223+int32(7052))), 0, 4))) = v264
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223+int32(4700))), 0, 4))) = v264
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223+int32(2348))), 0, 4))) = v264
	v280, v280__h = base.Simd_p_fx91(m, v211, v245, v245__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223+int32(7056))), 0, 4))) = v216 + base.Simd_p_i32x4_extract_lane(v280, v280__h, int32(3))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223+int32(4704))), 0, 4))) = v216 + base.Simd_p_i32x4_extract_lane(v280, v280__h, int32(2))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223+int32(2352))), 0, 4))) = v216 + base.Simd_p_i32x4_extract_lane(v280, v280__h, int32(1))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4))) = v216 + base.Simd_p_i32x4_extract_lane(v280, v280__h, v264)
	v306 = v226 - int32(4)
	if v306 != 0 {
		v223 = v223 + int32(9408)
		v226 = v306
		v245, v245__h = base.Simd_p_i32x4_add(v245, v245__h, 0x400000004, 0x400000004)
		goto L42
	} else {
		goto L44
	}
L43:
	;
	if v200 == v220 {
		goto L37
	} else {
		goto L45
	}
L44:
	;
	goto L43
L45:
	;
	v321 = v220
	goto L41
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 0, 4))) = v363
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358+int32(2348))), 0, 4))) = int32(0)
	v406 = v361 - int32(1)
	if v406 != 0 {
		v358 = v358 + int32(2352)
		v361 = v406
		v363 = v363 + v211
		goto L46
	} else {
		goto L48
	}
L47:
	;
	goto L37
L48:
	;
	goto L47
L49:
	;
	if v458 != 0 {
		v3237 = v84
		goto L32
	} else {
		goto L50
	}
L50:
	;
	v460 = base.I64_extend_i32_u(v103)
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2872, 4)))
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 776, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 932, 4))) = v462
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1024, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1024, 4))) = v464 | int32(16)
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2448, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2452, 4))) = v468 + v461*int32(2352)
	v474 = l1 + int32(808)
	if l3 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v477 = int32(0)
	v479 = l0 + int32(100868)
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1164, 4)))
	v484 = F_fn_format(m, v479, v480, int32(8951523), int32(8786350), int32(6))
	mBase = m.M
	v485 = m.ExcPending
	if v485 != 0 {
		goto L10
	} else {
		goto L54
	}
L52:
	;
	v735 = v84
	goto L53
L53:
	;
	v736 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v737 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2808, 8)))
	if v737&int64(64) != int64(0) {
		goto L95
	} else {
		goto L96
	}
L54:
	;
	v486 = int32(0)
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100844, 4)))
	v489 = F_my_create(m, v484, v486, v487, v486)
	mBase = m.M
	v490 = m.ExcPending
	if v490 != 0 {
		goto L10
	} else {
		goto L55
	}
L55:
	;
	if v489 < int32(0) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 32, 4))) = v479
	F__ma_check_print_error(m, l0, int32(8908083), v44+int32(32))
	mBase = m.M
	v498 = m.ExcPending
	if v498 != 0 {
		goto L10
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	if v103 != 0 {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	v3243 = v449
	v3254 = v477
	v3258 = v489
	v3269 = v11
	v3277 = v93
	goto L14
L60:
	;
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 776, 4)))
	v501 = F_maria_filecopy(m, l0, v489, v499, v460, int32(8534742))
	mBase = m.M
	v502 = m.ExcPending
	if v502 != 0 {
		goto L10
	} else {
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	v503 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2811, 1))))
	if v503&int32(4) != 0 {
		goto L65
	} else {
		goto L66
	}
L63:
	;
	if v501 != 0 {
		v3237 = v489
		goto L32
	} else {
		goto L64
	}
L64:
	;
	goto L62
L65:
	;
	v506 = m.G0
	v508 = v506 - int32(2160)
	m.G0 = v508
	v510 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1136, 4))) = v510
	v512 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 23, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1480, 4))) = v512
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 22, 1))) = uint8(v512)
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1356, 4)))
	v517 = v515 & int32(-5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 5, 1))) = uint8(v517)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1356, 4))) = v517
	v520 = int32(8)
	v521 = int32(base.Ui32(v515) >> (uint(v520) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 1))) = uint8(v521)
	v524 = v508 + v520
	base.MemoryCopy(m, v524, v46, int32(2152))
	v531 = int32(1287)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1308, 4))) = v531
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1304, 4))) = v531
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1272, 4))) = int32(1288)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1264, 4))) = int32(1289)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1260, 4))) = int32(1290)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1256, 4))) = int32(1291)
	v543 = int32(1292)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1252, 4))) = v543
	v545 = int32(1293)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1244, 4))) = v545
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1236, 4))) = v543
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1232, 4))) = v545
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1228, 4))) = int32(1294)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1224, 4))) = int32(1295)
	v555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1480, 4)))
	switch v555 {
	case 0:
		goto L72
	case 1:
		goto L73
	case 2:
		goto L74
	case 3:
		goto L70
	case 4:
		goto L71
	default:
		goto L75
	}
L66:
	;
	goto L67
L67:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 200, 8))) = int64(-1)
	v717 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2868, 4)))
	v718 = int32(1)
	v721 = F_init_io_cache_ext(m, v44+int32(2704), int32(-1), v717, v718, v460, v718, int32(144))
	mBase = m.M
	v722 = m.ExcPending
	if v722 != 0 {
		goto L10
	} else {
		goto L90
	}
L68:
	;
	v704 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 1312, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1304, 8))) = v704
	m.G0 = v508 + int32(2160)
	goto L67
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1320, 4))) = int32(1210)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1316, 4))) = int32(1211)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1296, 4))) = v691
	if v555 == int32(2) {
		goto L87
	} else {
		goto L88
	}
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1272, 4))) = int32(1326)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1264, 4))) = int32(1327)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1236, 4))) = int32(1328)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1232, 4))) = int32(1329)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1228, 4))) = int32(1330)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1224, 4))) = int32(1331)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1252, 4))) = int32(1332)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1244, 4))) = int32(1333)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1260, 4))) = int32(1334)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1256, 4))) = int32(1335)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1248, 4))) = int32(1336)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1284, 4))) = int32(1337)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1280, 4))) = int32(1338)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1240, 4))) = int32(1339)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1276, 4))) = int32(1340)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1300, 4))) = int32(1341)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1268, 4))) = int32(1342)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1308, 4))) = int32(1343)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1304, 4))) = int32(1344)
	v686 = int32(1301)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1288, 4))) = v686
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1292, 4))) = int32(0)
	v691 = v686
	goto L69
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1280, 4))) = int32(1320)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1248, 4))) = int32(1321)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1240, 4))) = int32(1322)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1276, 4))) = int32(1323)
	v638 = int32(1324)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1308, 4))) = v638
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1268, 4))) = int32(1325)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1304, 4))) = v638
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1300, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1284, 8))) = int64(0)
	v691 = v510
	goto L69
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1284, 4))) = int32(1311)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1280, 4))) = int32(1312)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1248, 4))) = int32(1313)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1240, 4))) = int32(1314)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1276, 4))) = int32(1315)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1308, 4))) = int32(1316)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1304, 4))) = int32(1317)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1300, 4))) = int32(1318)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1268, 4))) = int32(1319)
	v620 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 23, 1))))
	if v620 != 0 {
		goto L84
	} else {
		goto L85
	}
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1300, 4))) = int32(1302)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1284, 4))) = int32(1303)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1280, 4))) = int32(1304)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1248, 4))) = int32(1305)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1240, 4))) = int32(1306)
	v588 = int32(1301)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1292, 4))) = v588
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1288, 4))) = v588
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 900, 4)))
	if v593 != 0 {
		goto L81
	} else {
		goto L82
	}
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1248, 4))) = int32(1296)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1240, 4))) = int32(1297)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1228, 4))) = int32(1298)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1224, 4))) = int32(1299)
	v565 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 23, 1))))
	if v565 == int32(0) {
		goto L77
	} else {
		goto L78
	}
L75:
	;
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1288, 4)))
	v691 = v556
	goto L69
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1292, 4))) = v575
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1288, 4))) = v575
	v691 = v575
	goto L69
L77:
	;
	v569 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1357, 1))))
	if v569&int32(4) == int32(0) {
		v575 = int32(1300)
		goto L76
	} else {
		goto L80
	}
L78:
	;
	goto L79
L79:
	;
	v575 = int32(1301)
	goto L76
L80:
	;
	goto L79
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1268, 4))) = int32(1307)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1276, 4))) = int32(1308)
	v691 = v588
	goto L69
L82:
	;
	goto L83
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1276, 4))) = int32(1309)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1268, 4))) = int32(1310)
	v691 = v588
	goto L69
L84:
	;
	v627 = int32(1301)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1288, 4))) = v627
	v691 = v627
	goto L69
L85:
	;
	v621 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1357, 1))))
	if v621&int32(4) != 0 {
		goto L84
	} else {
		goto L86
	}
L86:
	;
	v624 = int32(1300)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1288, 4))) = v624
	v691 = v624
	goto L69
L87:
	;
	goto L68
L88:
	;
	v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1356, 4)))
	if v699&int32(32) != 0 {
		goto L87
	} else {
		goto L89
	}
L89:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 1288, 8))) = int64(0)
	goto L87
L90:
	;
	if v721 != 0 {
		v3243 = v449
		v3254 = v477
		v3258 = v489
		v3269 = v11
		v3277 = v93
		goto L14
	} else {
		goto L91
	}
L91:
	;
	v723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2868, 4)))
	v726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100852, 4)))
	v729 = F_init_io_cache_ext(m, v474, v489, v723, int32(2), v460, int32(1), v726&int32(48))
	mBase = m.M
	v730 = m.ExcPending
	if v730 != 0 {
		goto L10
	} else {
		goto L92
	}
L92:
	;
	if v729 != 0 {
		v3243 = v449
		v3254 = v477
		v3258 = v489
		v3269 = v11
		v3277 = v93
		goto L14
	} else {
		goto L93
	}
L93:
	;
	v735 = v489
	goto L53
L94:
	;
	v991 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 288, 8)))
	v992 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2464, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 101392, 8))) = v992
	v994 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2496, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2496, 8))) = v994 + int64(1)
	v1002 = v991 ^ v972<<(uint(int64(57))%64)>>(uint(int64(63))%64)
	v1003 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 32, 8)))
	v1004 = int32(0)
	v1005 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 892, 4)))
	v1006 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 840, 4)))
	v1011 = F_my_malloc(m, v1005*(v1006+int32(1264)), int32(65568))
	mBase = m.M
	v1012 = m.ExcPending
	if v1012 != 0 {
		goto L10
	} else {
		goto L114
	}
L95:
	;
	v742 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v736)), 892, 4)))
	if v742 == int32(0) {
		v972 = v737
		goto L94
	} else {
		goto L98
	}
L96:
	;
	goto L97
L97:
	;
	v845 = int32(2)
	v848 = F__ma_flush_table_files(m, l1, v845, v845, v845)
	mBase = m.M
	v849 = m.ExcPending
	if v849 != 0 {
		goto L10
	} else {
		goto L107
	}
L98:
	;
	v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v736)), 260, 4)))
	v754 = v746
	v757 = v11
	goto L99
L99:
	;
	v788 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 0, 8)))
	if v788 != int64(-1) {
		goto L102
	} else {
		goto L103
	}
L100:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v736)), 288, 8))) = int64(0)
	goto L97
L101:
	;
	goto L100
L102:
	;
	v791 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v736)), 288, 8)))
	if int64(base.Ui64(v791)>>(uint(v757)%64))&int64(1) == int64(0) {
		goto L101
	} else {
		goto L105
	}
L103:
	;
	goto L104
L104:
	;
	v800 = v757 + int64(1)
	if base.I64_extend_i32_u(v742) != v800 {
		v754 = v754 + int32(8)
		v757 = v800
		goto L99
	} else {
		goto L106
	}
L105:
	;
	goto L104
L106:
	;
	v972 = v737
	goto L94
L107:
	;
	v850 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v736)), 892, 4)))
	if v850 != 0 {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	v851 = int32(0)
	v860 = v851
	v861 = v851
	goto L111
L109:
	;
	goto L110
L110:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v736)), 264, 8))) = int64(-1)
	v947 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v736)), 784, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v736)), 56, 8))) = v947
	v949 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2808, 8)))
	v972 = v949
	goto L94
L111:
	;
	v894 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v736)), 260, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v894+v860)), 0, 8))) = int64(-1)
	v901 = v861 + int32(1)
	v902 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v736)), 892, 4)))
	if base.Ui32(v901) < base.Ui32(v902) {
		v860 = v860 + int32(8)
		v861 = v901
		goto L111
	} else {
		goto L113
	}
L112:
	;
	goto L110
L113:
	;
	goto L112
L114:
	;
	if v1011 == int32(0) {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v1015 = int32(0)
	F__ma_check_print_error(m, l0, int32(8912389), v1015)
	mBase = m.M
	v1019 = m.ExcPending
	if v1019 != 0 {
		goto L10
	} else {
		goto L118
	}
L116:
	;
	goto L117
L117:
	;
	v1020 = int64(0)
	v1022 = v46 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1022)), 0, 8))) = v1020
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 192, 8))) = v1020
	v1027, v1027__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v1022, int32(8), v1027, v1027__h)
	v1030 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 892, 4)))
	if v1030 != 0 {
		goto L119
	} else {
		goto L120
	}
L118:
	;
	v3243 = v449
	v3254 = v1015
	v3258 = v735
	v3269 = v1002
	v3277 = v93
	goto L14
L119:
	;
	v1032 = l0 + int32(35528)
	v1043 = v1020
	v1045 = v1004
	v1047 = v1032
	goto L122
L120:
	;
	v1379 = v1004
	goto L121
L121:
	;
	v1408 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1011)), 1229, 1))) = uint8(v1408)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1011)), 1228, 1))) = uint8(base.B2i32(l3 == int32(0)))
	v1414 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2808, 1))))
	v1418 = int32(base.Ui32(v1414)>>(uint(int32(3))%32)) & v1408
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1011)), 1230, 1))) = uint8(v1418)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2508, 4))) = v1379
	v1421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 588, 4)))
	if v1421 != 0 {
		goto L170
	} else {
		goto L171
	}
L122:
	;
	v1076 = v1011 + v1045*int32(1264)
	v1077 = base.I32_wrap_i64(v1043)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1076)), 1200, 4))) = v1077
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1076)), 616, 4))) = l0
	v1080 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1120, 4)))
	v1083 = v1080 + v1077*int32(116)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1076)), 544, 4))) = v1083
	v1085 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1083)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1076)), 552, 4))) = v1085
	if base.I32_wrap_i64(int64(base.Ui64(v1002)>>(uint(v1043)%64)))&int32(1) == int32(0) {
		goto L125
	} else {
		goto L126
	}
L123:
	;
	v1379 = v1357
	goto L121
L124:
	;
	v1357 = v1323 + v1045
	v1358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1076)), 544, 4)))
	v1359 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1358)), 40, 2))))
	v1364 = v1043 + int64(1)
	v1365 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 892, 4))))
	if base.Ui64(v1364) < base.Ui64(v1365) {
		v1043 = v1364
		v1045 = v1357
		v1047 = v1047 + v1359<<(uint(int32(3))%32)
		goto L122
	} else {
		goto L169
	}
L125:
	;
	v1093 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1083)), 40, 2))))
	v1095 = v1093 << (uint(int32(3)) % 32)
	if v1095 != 0 {
		goto L128
	} else {
		goto L129
	}
L126:
	;
	goto L127
L127:
	;
	v1101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2810, 1))))
	if v1101&int32(64) != 0 {
		goto L131
	} else {
		goto L132
	}
L128:
	;
	v1096 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 248, 4)))
	base.MemoryCopy(m, v1047, v1096+(v1047-v1032), v1095)
	goto L130
L129:
	;
	goto L130
L130:
	;
	v1323 = int32(0)
	goto L124
L131:
	;
	v1113 = v1083
	goto L133
L132:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 128, 4))) = v1077 + int32(1)
	F_printf(m, int32(8937628), v44+int32(128))
	mBase = m.M
	v1111 = m.ExcPending
	if v1111 != 0 {
		goto L10
	} else {
		goto L134
	}
L133:
	;
	v1114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1113)), 44, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1076)), 1248, 4))) = int32(1401)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1076)), 1236, 4))) = int32(1402)
	v1122 = base.B2i32(v1114 == int32(4))
	if v1114 == int32(4) {
		goto L135
	} else {
		goto L136
	}
L134:
	;
	v1112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1076)), 544, 4)))
	v1113 = v1112
	goto L133
L135:
	;
	v1123 = int32(1405)
	goto L137
L136:
	;
	v1123 = int32(1403)
	goto L137
L137:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1076)), 1244, 4))) = v1123
	if v1114 == int32(4) {
		goto L138
	} else {
		goto L139
	}
L138:
	;
	v1127 = int32(1406)
	goto L140
L139:
	;
	v1127 = int32(1404)
	goto L140
L140:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1076)), 1240, 4))) = v1127
	v1129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1076)), 612, 4))) = v1129
	v1131 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1076)), 1230, 1))) = uint8(v1131)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1076)), 1228, 2))) = uint16(v1131)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1076)), 1176, 8))) = v460
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1076)), 548, 4))) = v44 + int32(2352)
	v1139 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1136, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1076)), 1168, 8))) = v1139
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1076)), 1160, 8))) = v1139
	v1142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 892, 4)))
	v1146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 840, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1076)), 608, 4))) = v1011 + v1142*int32(1264) + v1146*v1045
	v1154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 948, 4)))
	v1156 = F__ma_alloc_buffer(m, v1076+int32(560), v1076+int32(1232), v1154, v1131)
	mBase = m.M
	v1157 = m.ExcPending
	if v1157 != 0 {
		goto L10
	} else {
		goto L141
	}
L141:
	;
	if v1156 != 0 {
		goto L142
	} else {
		goto L143
	}
L142:
	;
	F__ma_check_print_error(m, l0, int32(8912286), int32(0))
	mBase = m.M
	v1161 = m.ExcPending
	if v1161 != 0 {
		goto L10
	} else {
		goto L145
	}
L143:
	;
	goto L144
L144:
	;
	v1163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1372, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1076)), 1204, 4))) = v1163
	v1165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1076)), 552, 4)))
	v1166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1165)), 20, 1))))
	if v1166 != 0 {
		goto L146
	} else {
		goto L147
	}
L145:
	;
	v3243 = int32(1)
	v3254 = v1011
	v3258 = v735
	v3269 = v1002
	v3277 = v93
	goto L14
L146:
	;
	v1171 = v1163
	v1176 = v1165 + int32(44)
	goto L149
L147:
	;
	v1255 = v1163
	goto L148
L148:
	;
	v1294 = int32(1)
	v1295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1076)), 544, 4)))
	v1296 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1295)), 44, 1))))
	if v1296 != int32(4) {
		v1323 = v1294
		goto L124
	} else {
		goto L167
	}
L149:
	;
	v1211 = v1176 - int32(28)
	v1212 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1211)), 0, 2))))
	v1213 = v1171 + v1212
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1076)), 1204, 4))) = v1213
	v1216 = v1176 - int32(30)
	v1217 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1216)), 0, 2))))
	if v1217&int32(1) != 0 {
		goto L151
	} else {
		goto L152
	}
L150:
	;
	v1255 = v1249
	goto L148
L151:
	;
	v1222 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1211)), 0, 2))))
	if base.Ui32(int32(254)) < base.Ui32(v1222) {
		goto L154
	} else {
		goto L155
	}
L152:
	;
	v1229 = v1213
	v1230 = v1217
	goto L153
L153:
	;
	if v1230&int32(40) != 0 {
		goto L157
	} else {
		goto L158
	}
L154:
	;
	v1225 = int32(3)
	goto L156
L155:
	;
	v1225 = int32(1)
	goto L156
L156:
	;
	v1226 = v1225 + v1213
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1076)), 1204, 4))) = v1226
	v1228 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1216)), 0, 2))))
	v1229 = v1226
	v1230 = v1228
	goto L153
L157:
	;
	v1235 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1211)), 0, 2))))
	if base.Ui32(int32(126)) < base.Ui32(v1235) {
		goto L160
	} else {
		goto L161
	}
L158:
	;
	v1242 = v1229
	v1243 = v1230
	goto L159
L159:
	;
	if v1243&int32(16) != 0 {
		goto L163
	} else {
		goto L164
	}
L160:
	;
	v1238 = int32(3)
	goto L162
L161:
	;
	v1238 = int32(2)
	goto L162
L162:
	;
	v1239 = v1238 + v1229
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1076)), 1204, 4))) = v1239
	v1241 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1216)), 0, 2))))
	v1242 = v1239
	v1243 = v1241
	goto L159
L163:
	;
	v1247 = v1242 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1076)), 1204, 4))) = v1247
	v1249 = v1247
	goto L165
L164:
	;
	v1249 = v1242
	goto L165
L165:
	;
	v1250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1176)), 0, 1))))
	if v1250 != 0 {
		v1171 = v1249
		v1176 = v1176 + int32(24)
		goto L149
	} else {
		goto L166
	}
L166:
	;
	goto L150
L167:
	;
	v1299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1295)), 72, 4)))
	v1300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 0, 4)))
	v1301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1300)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1076)), 1204, 4))) = v1301*int32(31) + v1255 - int32(254)
	v1308 = int32(0)
	v1311 = int32(65536)
	F_init_alloc_root(m, v1308, v1076+int32(572), v1311, v1308, v1311)
	mBase = m.M
	v1315 = m.ExcPending
	if v1315 != 0 {
		goto L10
	} else {
		goto L168
	}
L168:
	;
	v1323 = v1294
	goto L124
L169:
	;
	goto L123
L170:
	;
	v1439 = v1421
	goto L172
L171:
	;
	v1422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v1423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1422)), 1384, 4)))
	v1427 = F_my_malloc(m, v1423*int32(72), int32(48))
	mBase = m.M
	v1428 = m.ExcPending
	if v1428 != 0 {
		goto L10
	} else {
		goto L173
	}
L172:
	;
	if v1439 == int32(0) {
		v3243 = v1408
		v3254 = v1011
		v3258 = v735
		v3269 = v1002
		v3277 = v93
		goto L14
	} else {
		goto L175
	}
L173:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 588, 4))) = v1427
	v1430 = int32(0)
	F_init_alloc_root(m, v1430, l1+int32(552), int32(65536), v1430, v1430)
	mBase = m.M
	v1437 = m.ExcPending
	if v1437 != 0 {
		goto L10
	} else {
		goto L174
	}
L174:
	;
	v1438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 588, 4)))
	v1439 = v1438
	goto L172
L175:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2512, 4))) = int32(0)
	v1446 = F___pthread_mutex_lock(m, v44+int32(2352))
	mBase = m.M
	if base.Ui32(int32(2)) <= base.Ui32(v1379) {
		goto L177
	} else {
		goto L178
	}
L176:
	;
	v1521 = v44 + int32(164)
	v1527 = m.G0
	v1528 = int32(48)
	v1529 = v1527 - v1528
	m.G0 = v1529
	v1532 = v1529 + int32(16)
	v1533 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1532)), 0, 8))) = v1533
	v1536 = v1529 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1536)), 0, 8))) = v1533
	v1540 = v1529 + int32(32)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1540)), 0, 8))) = v1533
	v1544 = v1529 + int32(40)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1544)), 0, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1529)), 8, 8))) = v1533
	v1549 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1529)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1521)), 0, 8))) = v1549
	v1553 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1532)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+int32(172))), 0, 8))) = v1553
	v1557 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1536)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+int32(180))), 0, 8))) = v1557
	v1561 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1540)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+int32(188))), 0, 8))) = v1561
	v1565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1544)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+int32(196))), 0, 4))) = v1565
	v1567 = int32(18889888)
	F___pthread_rwlock_rdlock(m, v1567)
	mBase = m.M
	v1570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126564, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1521)), 0, 4))) = v1570
	v1573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126568, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1521)), 4, 4))) = v1573
	F___pthread_rwlock_unlock(m, v1567)
	mBase = m.M
	m.G0 = v1529 + v1528
	goto L191
L177:
	;
	if l3 != 0 {
		goto L180
	} else {
		goto L181
	}
L178:
	;
	goto L179
L179:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2696, 4))) = int32(0)
	goto L176
L180:
	;
	v1450 = v44 + int32(2536)
	v1451 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1450)), 24, 4))) = v1451
	v1455 = F_pthread_mutex_init(m, v1450, v1451)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1450)), 76, 4))) = v1451
	v1460 = F_pthread_cond_init(m, v44+int32(2564))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1450)), 128, 4))) = v1451
	v1465 = F_pthread_cond_init(m, v44+int32(2616))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1450)), 164, 4))) = v1451
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1450)), 160, 4))) = v1379
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1450)), 156, 4))) = v1379
	v1470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1450)), 152, 4))) = v1451
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1450)), 148, 4))) = v1470
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1450)), 144, 4))) = v1451
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1450)), 136, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 96, 4))) = int32(783)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 76, 4))) = v1450
	goto L185
L181:
	;
	goto L182
L182:
	;
	v1484 = v44 + int32(2704)
	v1486 = v44 + int32(2536)
	v1487 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1486)), 24, 4))) = v1487
	v1490 = F_pthread_mutex_init(m, v1486, v1487)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1486)), 76, 4))) = v1487
	v1495 = F_pthread_cond_init(m, v44+int32(2564))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1486)), 128, 4))) = v1487
	v1500 = F_pthread_cond_init(m, v44+int32(2616))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1486)), 164, 4))) = v1487
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1486)), 160, 4))) = v1379
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1486)), 156, 4))) = v1379
	v1505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1484)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1486)), 152, 4))) = v1487
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1486)), 148, 4))) = v1505
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1486)), 144, 4))) = v474
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1486)), 136, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1484)), 96, 4))) = int32(783)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1484)), 76, 4))) = v1486
	if v474 != 0 {
		goto L188
	} else {
		goto L189
	}
L183:
	;
	goto L176
L185:
	;
	goto L186
L186:
	;
	goto L183
L187:
	;
	goto L176
L188:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 100, 4))) = int32(781)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 76, 4))) = v1486
	goto L190
L189:
	;
	goto L190
L190:
	;
	goto L187
L191:
	;
	goto L193
L192:
	;
	v1590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519696, 0, 4)))
	v1591 = m.G0
	v1593 = v1591 - int32(16)
	m.G0 = v1593
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1593)), 12, 4))) = int32(0)
	v1600 = v44 + int32(164)
	v1601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1600)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1593+int32(12))), 0, 4))) = v1601
	v1603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1593)), 12, 4)))
	v1604 = v1603 + v1590
	if base.Ui32(int32(-1073741824)) <= base.Ui32(v1604-int32(1073743872)) {
		goto L197
	} else {
		goto L198
	}
L193:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+int32(164))), 12, 4))) = int32(1)
	goto L195
L195:
	;
	goto L192
L196:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1593)), 8, 4))) = int32(0)
	v1619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1600)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1593+int32(8))), 0, 4))) = v1619
	v1621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1593)), 8, 4)))
	v1622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1593)), 12, 4)))
	goto L200
L197:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1600)), 0, 4))) = v1604
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1600)), 8, 4))) = int32(0)
	goto L199
L198:
	;
	goto L199
L199:
	;
	goto L196
L200:
	;
	m.G0 = v1593 + int32(16)
	v1627 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 101628, 4))) = v1627
	v1629 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2508, 4)))
	if v1629 == v1627 {
		goto L202
	} else {
		goto L203
	}
L202:
	;
	v1791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2516, 4)))
	if v1791 != 0 {
		goto L237
	} else {
		goto L238
	}
L203:
	;
	v1633 = v1011 + int32(8)
	base.MemoryCopy(m, v1633, v451, int32(160))
	v1636 = int64(16352)
	v1637 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2840, 8)))
	v1638 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2508, 4))))
	v1639 = base.I64_div_u_s(v1637, v1638)
	if base.Ui64(v1639) <= base.Ui64(v1636) {
		goto L204
	} else {
		goto L205
	}
L204:
	;
	v1642 = v1636
	goto L206
L205:
	;
	v1642 = v1639
	goto L206
L206:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1011)), 1152, 8))) = v1642
	v1647 = F___wrap_pthread_create(m, v1011, v44+int32(164), int32(1407), v1011)
	mBase = m.M
	v1648 = m.ExcPending
	if v1648 != 0 {
		goto L10
	} else {
		goto L208
	}
L207:
	;
	v1662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2508, 4)))
	if base.Ui32(v1662) < base.Ui32(int32(2)) {
		goto L202
	} else {
		goto L217
	}
L208:
	;
	if v1647 != 0 {
		goto L209
	} else {
		goto L210
	}
L209:
	;
	F__ma_check_print_error(m, l0, int32(8694181), int32(0))
	mBase = m.M
	v1652 = m.ExcPending
	if v1652 != 0 {
		goto L10
	} else {
		goto L212
	}
L210:
	;
	goto L211
L211:
	;
	v1658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2516, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2516, 4))) = v1658 + int32(1)
	goto L207
L212:
	;
	v1653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2696, 4)))
	if v1653 != 0 {
		goto L213
	} else {
		goto L214
	}
L213:
	;
	F_remove_io_thread(m, v1633)
	mBase = m.M
	v1655 = m.ExcPending
	if v1655 != 0 {
		goto L10
	} else {
		goto L216
	}
L214:
	;
	goto L215
L215:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2512, 4))) = int32(1)
	goto L207
L216:
	;
	goto L215
L217:
	;
	if l3 != 0 {
		goto L218
	} else {
		goto L219
	}
L218:
	;
	v1669 = v451
	goto L220
L219:
	;
	v1669 = v44 + int32(2704)
	goto L220
L220:
	;
	v1673 = v1011 + int32(2416)
	v1678 = int32(1)
	goto L221
L221:
	;
	v1713 = v1673 - int32(1144)
	base.MemoryCopy(m, v1713, v1669, int32(160))
	v1716 = int64(16352)
	v1717 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2840, 8)))
	v1718 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2508, 4))))
	v1719 = base.I64_div_u_s(v1717, v1718)
	if base.Ui64(v1719) <= base.Ui64(v1716) {
		goto L223
	} else {
		goto L224
	}
L222:
	;
	goto L202
L223:
	;
	v1722 = v1716
	goto L225
L224:
	;
	v1722 = v1719
	goto L225
L225:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1673)), 0, 8))) = v1722
	v1725 = v1673 - int32(1152)
	v1729 = F___wrap_pthread_create(m, v1725, v44+int32(164), int32(1407), v1725)
	mBase = m.M
	v1730 = m.ExcPending
	if v1730 != 0 {
		goto L10
	} else {
		goto L227
	}
L226:
	;
	v1747 = v1678 + int32(1)
	v1748 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2508, 4)))
	if base.Ui32(v1747) < base.Ui32(v1748) {
		v1673 = v1673 + int32(1264)
		v1678 = v1747
		goto L221
	} else {
		goto L236
	}
L227:
	;
	if v1729 != 0 {
		goto L228
	} else {
		goto L229
	}
L228:
	;
	F__ma_check_print_error(m, l0, int32(8694181), int32(0))
	mBase = m.M
	v1734 = m.ExcPending
	if v1734 != 0 {
		goto L10
	} else {
		goto L231
	}
L229:
	;
	goto L230
L230:
	;
	v1740 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2516, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2516, 4))) = v1740 + int32(1)
	goto L226
L231:
	;
	v1735 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2696, 4)))
	if v1735 != 0 {
		goto L232
	} else {
		goto L233
	}
L232:
	;
	F_remove_io_thread(m, v1713)
	mBase = m.M
	v1737 = m.ExcPending
	if v1737 != 0 {
		goto L10
	} else {
		goto L235
	}
L233:
	;
	goto L234
L234:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2512, 4))) = int32(1)
	goto L226
L235:
	;
	goto L234
L236:
	;
	goto L222
L237:
	;
	goto L240
L238:
	;
	goto L239
L239:
	;
	v1881 = F___pthread_mutex_unlock(m, v44+int32(2352))
	mBase = m.M
	v1882 = int32(0)
	v1884 = m.G0
	v1886 = v1884 - int32(368)
	m.G0 = v1886
	v1888 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1011)), 548, 4)))
	v1889 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1888)), 88, 4)))
	v1890 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1888)), 160, 4)))
	v1891 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1888)), 156, 4)))
	if v1891 == v1882 {
		v2980 = v1890
		v2986 = v1882
		goto L244
	} else {
		goto L245
	}
L240:
	;
	v1836 = F___pthread_cond_timedwait(m, v145, v44+int32(2352), int32(0))
	mBase = m.M
	goto L242
L241:
	;
	goto L239
L242:
	;
	v1837 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2516, 4)))
	if v1837 != 0 {
		goto L240
	} else {
		goto L243
	}
L243:
	;
	goto L241
L244:
	;
	F_my_free(m, v2986)
	mBase = m.M
	v3017 = m.ExcPending
	if v3017 != 0 {
		goto L10
	} else {
		goto L408
	}
L245:
	;
	v1896 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1888)), 80, 4)))
	v1897 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1896)), 0, 4)))
	v1899 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8963616, 0, 4)))
	v1905 = v1890
	v1906 = v1011
	v1919 = v1882
	goto L246
L246:
	;
	v1941 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1906)), 556, 4)))
	if v1941 == int32(0) {
		goto L249
	} else {
		goto L250
	}
L247:
	;
	if v2202 == int32(0) {
		goto L286
	} else {
		goto L287
	}
L248:
	;
	v2201 = v1919 + int32(1)
	v2202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1888)), 156, 4)))
	if base.Ui32(v2201) < base.Ui32(v2202) {
		v1905 = v2162
		v1906 = v1906 + int32(1264)
		v1919 = v2201
		goto L246
	} else {
		goto L285
	}
L249:
	;
	v1944 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1906)), 560, 4)))
	F_my_free(m, v1944)
	mBase = m.M
	v1946 = m.ExcPending
	if v1946 != 0 {
		goto L10
	} else {
		goto L252
	}
L250:
	;
	goto L251
L251:
	;
	if v1905 != 0 {
		v2113 = v1905
		goto L253
	} else {
		goto L254
	}
L252:
	;
	v2162 = int32(1)
	goto L248
L253:
	;
	v2149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1906)), 556, 4)))
	F_my_free(m, v2149)
	mBase = m.M
	v2151 = m.ExcPending
	if v2151 != 0 {
		goto L10
	} else {
		goto L283
	}
L254:
	;
	v1948 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1897)), 288, 8)))
	v1950 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1906)), 1200, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1897)), 288, 8))) = v1948 | int64(1)<<(uint(v1950)%64)
	v1954 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1906)), 492, 4)))
	if v1954 != 0 {
		goto L255
	} else {
		goto L256
	}
L255:
	;
	v2113 = int32(0)
	goto L253
L256:
	;
	goto L257
L257:
	;
	v1956 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1889)), 2811, 1))))
	if v1956&int32(16) != 0 {
		goto L258
	} else {
		goto L259
	}
L258:
	;
	v1959 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1906)), 1200, 4)))
	v1960 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1906)), 1216, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1886)), 56, 8))) = v1960
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1886)), 48, 4))) = v1959 + int32(1)
	F_my_fprintf(m, v1899, int32(8931953), v1886+int32(48))
	mBase = m.M
	v1969 = m.ExcPending
	if v1969 != 0 {
		goto L10
	} else {
		goto L261
	}
L259:
	;
	goto L260
L260:
	;
	v1973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1906)), 556, 4)))
	v1974 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1906)), 1216, 4)))
	v1976 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1906)), 1236, 4)))
	F_my_qsort2(m, v1973, v1974, int32(4), v1976, v1906)
	mBase = m.M
	v1978 = m.ExcPending
	if v1978 != 0 {
		goto L10
	} else {
		goto L263
	}
L261:
	;
	v1970 = F_fflush(m, v1899)
	mBase = m.M
	v1971 = m.ExcPending
	if v1971 != 0 {
		goto L10
	} else {
		goto L262
	}
L262:
	;
	goto L260
L263:
	;
	if v1974 == int32(0) {
		goto L264
	} else {
		goto L265
	}
L264:
	;
	v2077 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1906)), 548, 4)))
	v2078 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2077)), 88, 4)))
	v2079 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2078)), 101556, 4)))
	if v2079 != int32(1) {
		goto L274
	} else {
		goto L275
	}
L265:
	;
	v1987 = v1973
	v1992 = base.I64_extend_i32_u(v1974)
	goto L266
L266:
	;
	v2023 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1987)), 0, 4)))
	v2024 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1906)), 1244, 4)))
	v2025 = m.T0[v2024].(func(*base.Module, int32, int32) int32)(m, v1906, v2023)
	mBase = m.M
	v2026 = m.ExcPending
	if v2026 != 0 {
		goto L10
	} else {
		goto L268
	}
L267:
	;
	v2113 = int32(1)
	goto L253
L268:
	;
	if v2025 == int32(0) {
		goto L269
	} else {
		goto L270
	}
L269:
	;
	v2032 = v1992 - int64(1)
	if v2032 != int64(0) {
		v1987 = v1987 + int32(4)
		v1992 = v2032
		goto L266
	} else {
		goto L272
	}
L270:
	;
	goto L271
L271:
	;
	goto L267
L272:
	;
	goto L264
L273:
	;
	v2104 = F__ma_flush_pending_blocks(m, v1906)
	mBase = m.M
	v2105 = m.ExcPending
	if v2105 != 0 {
		goto L10
	} else {
		goto L282
	}
L274:
	;
	v2082 = int64(1)
	F__ma_report_progress(m, v2078, v2082, v2082)
	mBase = m.M
	v2085 = m.ExcPending
	if v2085 != 0 {
		goto L10
	} else {
		goto L277
	}
L275:
	;
	v2087 = v2077
	goto L276
L276:
	;
	v2088 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087)), 104, 4)))
	if v2088 == int32(0) {
		goto L273
	} else {
		goto L278
	}
L277:
	;
	v2086 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1906)), 548, 4)))
	v2087 = v2086
	goto L276
L278:
	;
	v2091 = F__ma_sort_ft_buf_flush(m, v1906)
	mBase = m.M
	v2092 = m.ExcPending
	if v2092 != 0 {
		goto L10
	} else {
		goto L279
	}
L279:
	;
	v2093 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1906)), 548, 4)))
	v2094 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2093)), 104, 4)))
	F_my_free(m, v2094)
	mBase = m.M
	v2096 = m.ExcPending
	if v2096 != 0 {
		goto L10
	} else {
		goto L280
	}
L280:
	;
	v2097 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1906)), 548, 4)))
	v2098 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2097)), 104, 4))) = v2098
	if v2091 == v2098 {
		goto L273
	} else {
		goto L281
	}
L281:
	;
	v2113 = int32(1)
	goto L253
L282:
	;
	v2113 = base.B2i32(v2104 != int32(0))
	goto L253
L283:
	;
	v2152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1906)), 560, 4)))
	F_my_free(m, v2152)
	mBase = m.M
	v2154 = m.ExcPending
	if v2154 != 0 {
		goto L10
	} else {
		goto L284
	}
L284:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1906)), 556, 4))) = int32(0)
	v2162 = v2113
	goto L248
L285:
	;
	goto L247
L286:
	;
	v2980 = v2162
	v2986 = int32(0)
	goto L244
L287:
	;
	goto L288
L288:
	;
	v2208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8963616, 0, 4)))
	v2209 = int32(0)
	v2213 = v1011
	v2216 = v2162
	v2218 = v1889 + int32(35528)
	v2222 = v2209
	v2226 = v2209
	v2230 = v2201
	goto L289
L289:
	;
	if v2216 != 0 {
		v2916 = v2216
		v2922 = v2222
		v2930 = v2230
		goto L291
	} else {
		goto L292
	}
L290:
	;
	v2980 = v2916
	v2986 = v2922
	goto L244
L291:
	;
	F_delete_dynamic(m, v2213+int32(488))
	mBase = m.M
	v2955 = m.ExcPending
	if v2955 != 0 {
		goto L10
	} else {
		goto L404
	}
L292:
	;
	v2254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2213)), 544, 4)))
	v2255 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2254)), 42, 2))))
	v2257 = v2255 & int32(8)
	if v2257 != 0 {
		goto L293
	} else {
		goto L294
	}
L293:
	;
	v2258 = int32(1395)
	goto L295
L294:
	;
	v2258 = int32(1396)
	goto L295
L295:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2213)), 1260, 4))) = v2258
	if v2257 != 0 {
		goto L296
	} else {
		goto L297
	}
L296:
	;
	v2262 = int32(1397)
	goto L298
L297:
	;
	v2262 = int32(1398)
	goto L298
L298:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2213)), 1256, 4))) = v2262
	if v2257 != 0 {
		goto L299
	} else {
		goto L300
	}
L299:
	;
	v2266 = int32(1399)
	goto L301
L300:
	;
	v2266 = int32(1400)
	goto L301
L301:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2213)), 1252, 4))) = v2266
	v2268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2213)), 492, 4)))
	if v2268 == int32(0) {
		v2471 = v2222
		v2479 = v2230
		goto L302
	} else {
		goto L303
	}
L302:
	;
	v2503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2213+int32(352))), 0, 4)))
	if v2503 == int32(0) {
		goto L346
	} else {
		goto L347
	}
L303:
	;
	v2272 = v2268 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1886)), 96, 4))) = v2272
	if v2222 != 0 {
		v2342 = v2222
		v2350 = v2230
		goto L304
	} else {
		goto L305
	}
L304:
	;
	v2372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2213)), 1204, 4)))
	v2373 = base.I32_div_u_s(v2350, v2372)
	if base.Ui32(int32(31)) <= base.Ui32(v2272) {
		goto L315
	} else {
		goto L316
	}
L305:
	;
	v2274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1889)), 2840, 4)))
	if base.Ui32(v2274) < base.Ui32(int32(16352)) {
		goto L306
	} else {
		goto L307
	}
L306:
	;
	v2916 = int32(1)
	v2922 = int32(0)
	v2930 = v2274
	goto L291
L307:
	;
	goto L308
L308:
	;
	v2298 = v2274
	goto L309
L309:
	;
	v2321 = F_my_malloc(m, v2298, int32(0))
	mBase = m.M
	v2322 = m.ExcPending
	if v2322 != 0 {
		goto L10
	} else {
		goto L311
	}
L310:
	;
	v2916 = int32(1)
	v2922 = int32(0)
	v2930 = v2326
	goto L291
L311:
	;
	if v2321 != 0 {
		v2342 = v2321
		v2350 = v2298
		goto L304
	} else {
		goto L312
	}
L312:
	;
	v2324 = v2298 * int32(3)
	v2326 = int32(base.Ui32(v2324) >> (uint(int32(2)) % 32))
	if base.Ui32(int32(65407)) < base.Ui32(v2324) {
		v2298 = v2326
		goto L309
	} else {
		goto L313
	}
L313:
	;
	goto L310
L314:
	;
	v2916 = int32(1)
	v2922 = v2342
	v2930 = v2350
	goto L291
L315:
	;
	v2376 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1889)), 2811, 1))))
	if v2376&int32(16) != 0 {
		goto L318
	} else {
		goto L319
	}
L316:
	;
	goto L317
L317:
	;
	v2401 = v2213 + int32(168)
	v2403 = F_my_b_flush_io_cache(m, v2401, int32(1))
	mBase = m.M
	v2404 = m.ExcPending
	if v2404 != 0 {
		goto L10
	} else {
		goto L324
	}
L318:
	;
	v2379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2213)), 1200, 4)))
	v2380 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2213)), 1216, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1886)), 40, 8))) = v2380
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1886)), 32, 4))) = v2379 + int32(1)
	F_my_fprintf(m, v2208, int32(8931982), v1886+int32(32))
	mBase = m.M
	v2389 = m.ExcPending
	if v2389 != 0 {
		goto L10
	} else {
		goto L321
	}
L319:
	;
	goto L320
L320:
	;
	v2392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2213)), 488, 4)))
	v2397 = F_merge_many_buff_2(m, v2213, base.I64_extend_i32_u(v2373), v2342, v2392, v1886+int32(96), v2213+int32(168))
	mBase = m.M
	v2398 = m.ExcPending
	if v2398 != 0 {
		goto L10
	} else {
		goto L322
	}
L321:
	;
	goto L320
L322:
	;
	if v2397 != 0 {
		goto L314
	} else {
		goto L323
	}
L323:
	;
	goto L317
L324:
	;
	if v2403 != 0 {
		goto L314
	} else {
		goto L325
	}
L325:
	;
	v2408 = F_reinit_io_cache(m, v2401, int32(1), int64(0), int32(0))
	mBase = m.M
	v2409 = m.ExcPending
	if v2409 != 0 {
		goto L10
	} else {
		goto L326
	}
L326:
	;
	if v2408 != 0 {
		goto L314
	} else {
		goto L327
	}
L327:
	;
	v2410 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1889)), 2811, 1))))
	if v2410&int32(16) != 0 {
		goto L328
	} else {
		goto L329
	}
L328:
	;
	v2413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2213)), 1200, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1886)), 16, 4))) = v2413 + int32(1)
	F_printf(m, int32(8932011), v1886+int32(16))
	mBase = m.M
	v2421 = m.ExcPending
	if v2421 != 0 {
		goto L10
	} else {
		goto L331
	}
L329:
	;
	goto L330
L330:
	;
	v2424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2213)), 488, 4)))
	v2425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1886)), 96, 4)))
	v2429 = F_merge_buffers_2(m, v2213, base.I64_extend_i32_u(v2373), v2401, int32(0), v2342, v2424, v2424, v2424+v2425*int32(40))
	mBase = m.M
	v2430 = m.ExcPending
	if v2430 != 0 {
		goto L10
	} else {
		goto L332
	}
L331:
	;
	goto L330
L332:
	;
	if v2429 != 0 {
		goto L314
	} else {
		goto L333
	}
L333:
	;
	v2431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2213)), 548, 4)))
	v2432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2431)), 88, 4)))
	v2433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2432)), 101556, 4)))
	if v2433 != int32(1) {
		goto L334
	} else {
		goto L335
	}
L334:
	;
	v2436 = int64(1)
	F__ma_report_progress(m, v2432, v2436, v2436)
	mBase = m.M
	v2439 = m.ExcPending
	if v2439 != 0 {
		goto L10
	} else {
		goto L337
	}
L335:
	;
	v2441 = v2431
	goto L336
L336:
	;
	v2442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2441)), 104, 4)))
	if v2442 != 0 {
		goto L338
	} else {
		goto L339
	}
L337:
	;
	v2440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2213)), 548, 4)))
	v2441 = v2440
	goto L336
L338:
	;
	v2443 = F__ma_sort_ft_buf_flush(m, v2213)
	mBase = m.M
	v2444 = m.ExcPending
	if v2444 != 0 {
		goto L10
	} else {
		goto L341
	}
L339:
	;
	goto L340
L340:
	;
	v2453 = F__ma_flush_pending_blocks(m, v2213)
	mBase = m.M
	v2454 = m.ExcPending
	if v2454 != 0 {
		goto L10
	} else {
		goto L344
	}
L341:
	;
	v2445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2213)), 548, 4)))
	v2446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2445)), 104, 4)))
	F_my_free(m, v2446)
	mBase = m.M
	v2448 = m.ExcPending
	if v2448 != 0 {
		goto L10
	} else {
		goto L342
	}
L342:
	;
	v2449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2213)), 548, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2449)), 104, 4))) = int32(0)
	if v2443 != 0 {
		goto L314
	} else {
		goto L343
	}
L343:
	;
	goto L340
L344:
	;
	if v2453 == int32(0) {
		v2471 = v2342
		v2479 = v2350
		goto L302
	} else {
		goto L345
	}
L345:
	;
	goto L314
L346:
	;
	v2705 = int32(0)
	v2706 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1889)), 2811, 1))))
	if v2706&int32(2) == v2705 {
		v2916 = v2705
		v2922 = v2471
		v2930 = v2479
		goto L291
	} else {
		goto L377
	}
L347:
	;
	v2506 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1889)), 2811, 1))))
	if v2506&int32(16) != 0 {
		goto L348
	} else {
		goto L349
	}
L348:
	;
	v2509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2213)), 1200, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1886)), 0, 4))) = v2509 + int32(1)
	F_printf(m, int32(8932050), v1886)
	mBase = m.M
	v2515 = m.ExcPending
	if v2515 != 0 {
		goto L10
	} else {
		goto L351
	}
L349:
	;
	goto L350
L350:
	;
	v2517 = v2213 + int32(328)
	v2519 = F_my_b_flush_io_cache(m, v2517, int32(1))
	mBase = m.M
	v2520 = m.ExcPending
	if v2520 != 0 {
		goto L10
	} else {
		goto L353
	}
L351:
	;
	goto L350
L352:
	;
	v2916 = int32(1)
	v2922 = v2471
	v2930 = v2479
	goto L291
L353:
	;
	if v2519 != 0 {
		goto L352
	} else {
		goto L354
	}
L354:
	;
	v2524 = F_reinit_io_cache(m, v2517, int32(1), int64(0), int32(0))
	mBase = m.M
	v2525 = m.ExcPending
	if v2525 != 0 {
		goto L10
	} else {
		goto L355
	}
L355:
	;
	if v2524 != 0 {
		goto L352
	} else {
		goto L356
	}
L356:
	;
	goto L357
L357:
	;
	v2567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2213)), 344, 4)))
	v2569 = v2567 + int32(2)
	v2570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2213)), 348, 4)))
	if base.Ui32(v2569) <= base.Ui32(v2570) {
		goto L360
	} else {
		goto L361
	}
L358:
	;
	goto L352
L359:
	;
	v2583 = v2581 & int32(65535)
	if base.Ui32(int32(268)) < base.Ui32(v2583) {
		goto L352
	} else {
		goto L365
	}
L360:
	;
	v2572 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2567)), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2213)), 344, 4))) = v2569
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1886)), 366, 2))) = uint16(v2572)
	v2581 = v2572
	goto L359
L361:
	;
	goto L362
L362:
	;
	v2578 = F__my_b_read(m, v2517, v1886+int32(366), int32(2))
	mBase = m.M
	v2579 = m.ExcPending
	if v2579 != 0 {
		goto L10
	} else {
		goto L363
	}
L363:
	;
	if v2578 != 0 {
		goto L346
	} else {
		goto L364
	}
L364:
	;
	v2580 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1886)), 366, 2))))
	v2581 = v2580
	goto L359
L365:
	;
	v2586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2213)), 344, 4)))
	v2587 = v2586 + v2583
	v2588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2213)), 348, 4)))
	if base.Ui32(v2587) <= base.Ui32(v2588) {
		goto L367
	} else {
		goto L368
	}
L366:
	;
	v2600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1896)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1886)), 92, 4))) = int32(0)
	v2603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2600)), 1372, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1886)), 88, 4))) = v2603
	v2605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2600)), 1120, 4)))
	v2606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2213)), 1200, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1886)), 80, 4))) = v2605 + v2606*int32(116)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1886)), 84, 4))) = v2599 - v2603
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1886)), 76, 4))) = v1886 + int32(96)
	v2618 = F__ma_ck_write(m, v1896, v1886+int32(76))
	mBase = m.M
	v2619 = m.ExcPending
	if v2619 != 0 {
		goto L10
	} else {
		goto L375
	}
L367:
	;
	if v2583 != 0 {
		goto L370
	} else {
		goto L371
	}
L368:
	;
	goto L369
L369:
	;
	v2596 = F__my_b_read(m, v2517, v1886+int32(96), v2583)
	mBase = m.M
	v2597 = m.ExcPending
	if v2597 != 0 {
		goto L10
	} else {
		goto L373
	}
L370:
	;
	base.MemoryCopy(m, v1886+int32(96), v2586, v2583)
	goto L372
L371:
	;
	goto L372
L372:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2213)), 344, 4))) = v2587
	v2599 = v2583
	goto L366
L373:
	;
	if v2596 != 0 {
		goto L352
	} else {
		goto L374
	}
L374:
	;
	v2598 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1886)), 366, 2))))
	v2599 = v2598
	goto L366
L375:
	;
	if v2618 == int32(0) {
		goto L357
	} else {
		goto L376
	}
L376:
	;
	goto L358
L377:
	;
	v2712 = v2213 + int32(624)
	v2716 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1889)), 101548, 4)))
	if v2716 == int32(2) {
		goto L378
	} else {
		goto L379
	}
L378:
	;
	v2719 = v2213 + int32(888)
	goto L380
L379:
	;
	v2719 = int32(0)
	goto L380
L380:
	;
	v2720 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1897)), 24, 8)))
	v2721 = int32(0)
	v2722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2213)), 544, 4)))
	v2723 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2722)), 40, 2))))
	if v2723 == v2721 {
		goto L381
	} else {
		goto L382
	}
L381:
	;
	v2916 = v2705
	v2922 = v2471
	v2930 = v2479
	goto L291
L382:
	;
	if v2719 != 0 {
		goto L383
	} else {
		goto L384
	}
L383:
	;
	v2731 = v2218
	v2739 = int64(0)
	v2741 = v2719
	v2743 = v2712
	v2762 = v2721
	goto L386
L384:
	;
	goto L385
L385:
	;
	v2800 = base.F64_convert_i64_u(v2720)
	v2805 = v2218
	v2813 = int64(0)
	v2815 = int32(0)
	v2817 = v2712
	goto L395
L386:
	;
	v2770 = float64(1)
	v2772 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2741)), 0, 8)))
	v2773 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2743)), 0, 8)))
	v2774 = v2773 + v2739
	v2776 = v2772 + (v2774 + (int64(1) - v2720))
	if v2776 == int64(0) {
		v2785 = v2770
		goto L388
	} else {
		goto L389
	}
L387:
	;
	goto L381
L388:
	;
	if base.F64_lt(v2785, float64(1)) != 0 {
		goto L391
	} else {
		goto L392
	}
L389:
	;
	v2779 = base.F64_convert_i64_u(v2772)
	if v2774 == int64(0) {
		v2785 = v2779
		goto L388
	} else {
		goto L390
	}
L390:
	;
	v2785 = base.F64_div(v2779, base.F64_convert_i64_u(v2776))
	goto L388
L391:
	;
	v2788 = v2770
	goto L393
L392:
	;
	v2788 = v2785
	goto L393
L393:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2731)), 0, 8))) = v2788
	v2790 = int32(8)
	v2797 = v2762 + int32(1)
	v2798 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2722)), 40, 2))))
	if base.Ui32(v2797) < base.Ui32(v2798) {
		v2731 = v2731 + v2790
		v2739 = v2774
		v2741 = v2741 + v2790
		v2743 = v2743 + v2790
		v2762 = v2797
		goto L386
	} else {
		goto L394
	}
L394:
	;
	goto L387
L395:
	;
	v2844 = float64(1)
	v2846 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2817)), 0, 8)))
	v2847 = v2846 + v2813
	v2849 = v2847 + int64(1)
	if v2849 == int64(0) {
		v2857 = v2844
		goto L397
	} else {
		goto L398
	}
L396:
	;
	goto L381
L397:
	;
	if base.F64_lt(v2857, float64(1)) != 0 {
		goto L400
	} else {
		goto L401
	}
L398:
	;
	if v2847 == int64(0) {
		v2857 = v2800
		goto L397
	} else {
		goto L399
	}
L399:
	;
	v2857 = base.F64_div(v2800, base.F64_convert_i64_u(v2849))
	goto L397
L400:
	;
	v2860 = v2844
	goto L402
L401:
	;
	v2860 = v2857
	goto L402
L402:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2805)), 0, 8))) = v2860
	v2862 = int32(8)
	v2867 = v2815 + int32(1)
	v2868 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2722)), 40, 2))))
	if base.Ui32(v2867) < base.Ui32(v2868) {
		v2805 = v2805 + v2862
		v2813 = v2847
		v2815 = v2867
		v2817 = v2817 + v2862
		goto L395
	} else {
		goto L403
	}
L403:
	;
	goto L396
L404:
	;
	F_close_cached_file(m, v2213+int32(168))
	mBase = m.M
	v2959 = m.ExcPending
	if v2959 != 0 {
		goto L10
	} else {
		goto L405
	}
L405:
	;
	F_close_cached_file(m, v2213+int32(328))
	mBase = m.M
	v2963 = m.ExcPending
	if v2963 != 0 {
		goto L10
	} else {
		goto L406
	}
L406:
	;
	v2966 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2213)), 544, 4)))
	v2967 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2966)), 40, 2))))
	v2972 = v2226 + int32(1)
	v2973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1888)), 156, 4)))
	if base.Ui32(v2972) < base.Ui32(v2973) {
		v2213 = v2213 + int32(1264)
		v2216 = v2916
		v2218 = v2218 + v2967<<(uint(int32(3))%32)
		v2222 = v2922
		v2226 = v2972
		v2230 = v2930
		goto L289
	} else {
		goto L407
	}
L407:
	;
	goto L290
L408:
	;
	m.G0 = v1886 + int32(368)
	if v2980 != 0 {
		goto L409
	} else {
		goto L410
	}
L409:
	;
	v3021 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100864, 1))) = uint8(v3021)
	v3243 = v2980
	v3254 = v1011
	v3258 = v735
	v3269 = v1002
	v3277 = v93
	goto L14
L410:
	;
	goto L411
L411:
	;
	v3023 = F__ma_flush_table_files_before_swap(m, l0, l1)
	mBase = m.M
	v3024 = m.ExcPending
	if v3024 != 0 {
		goto L10
	} else {
		goto L412
	}
L412:
	;
	if v3023 != 0 {
		goto L413
	} else {
		goto L414
	}
L413:
	;
	v3243 = int32(1)
	v3254 = v1011
	v3258 = v735
	v3269 = v1002
	v3277 = v93
	goto L14
L414:
	;
	goto L415
L415:
	;
	v3026 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1011)), 1228, 1))))
	if v3026 != 0 {
		goto L417
	} else {
		goto L418
	}
L416:
	;
	if l3 == int32(0) {
		goto L433
	} else {
		goto L434
	}
L417:
	;
	v3027 = int32(1)
	v3031 = F_maria_write_data_suffix(m, v44+int32(2352), v3027)
	mBase = m.M
	v3032 = m.ExcPending
	if v3032 != 0 {
		goto L10
	} else {
		goto L420
	}
L418:
	;
	goto L419
L419:
	;
	v3085 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1011)), 1168, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 64, 8))) = v3085
	goto L416
L420:
	;
	if v3031 != 0 {
		v3243 = v3027
		v3254 = v1011
		v3258 = v735
		v3269 = v1002
		v3277 = v93
		goto L14
	} else {
		goto L421
	}
L421:
	;
	v3033 = F_end_io_cache(m, v474)
	mBase = m.M
	v3034 = m.ExcPending
	if v3034 != 0 {
		goto L10
	} else {
		goto L422
	}
L422:
	;
	if v3033 != 0 {
		v3243 = v3027
		v3254 = v1011
		v3258 = v735
		v3269 = v1002
		v3277 = v93
		goto L14
	} else {
		goto L423
	}
L423:
	;
	v3035 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2810, 1))))
	if v3035&int32(32) == int32(0) {
		goto L424
	} else {
		goto L425
	}
L424:
	;
	v3055 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1011)), 1176, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 64, 8))) = v3055
	v3060 = m.G0
	v3062 = v3060 - int32(16)
	m.G0 = v3062
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3062)), 8, 8))) = int64(0)
	v3067 = int64(1000000000)
	v3070 = F___wasi_clock_time_get(m, int32(0), v3067, v3062+int32(8))
	mBase = m.M
	v3071 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3062)), 8, 8)))
	v3073 = base.I64_div_u_s(v3071, v3067)
	goto L430
L425:
	;
	v3040 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2436, 4)))
	v3041 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3040)), 0, 4)))
	v3042 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3041)), 24, 8)))
	if base.Ui64(v54) <= base.Ui64(v3042+int64(1)) {
		goto L424
	} else {
		goto L426
	}
L426:
	;
	v3046 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1022)), 0, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 116, 4))) = uint32(v54)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 112, 4))) = uint32(v3046)
	F__ma_check_print_error(m, l0, int32(8670157), v44+int32(112))
	mBase = m.M
	v3053 = m.ExcPending
	if v3053 != 0 {
		goto L10
	} else {
		goto L427
	}
L427:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1022)), 0, 8))) = v54
	v3243 = v3027
	v3254 = v1011
	v3258 = v735
	v3269 = v1002
	v3277 = v93
	goto L14
L428:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 296, 4))) = uint32(v3073)
	v3079 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 776, 4)))
	v3081 = F_my_close(m, v3079, int32(0))
	mBase = m.M
	v3082 = m.ExcPending
	if v3082 != 0 {
		goto L10
	} else {
		goto L432
	}
L430:
	;
	goto L431
L431:
	;
	m.G0 = v3062 + int32(16)
	goto L428
L432:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 776, 4))) = v735
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1136, 4))) = v103
	goto L416
L433:
	;
	v3143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2808, 1))))
	if v3143&int32(8) != 0 {
		goto L449
	} else {
		goto L450
	}
L434:
	;
	v3090 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 32, 8)))
	v3091 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2472, 8)))
	if v3090 != v3091+v1003 {
		goto L435
	} else {
		goto L436
	}
L435:
	;
	F__ma_check_print_error(m, l0, int32(8499667), int32(0))
	mBase = m.M
	v3097 = m.ExcPending
	if v3097 != 0 {
		goto L10
	} else {
		goto L438
	}
L436:
	;
	goto L437
L437:
	;
	v3109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2809, 1))))
	if v3109&int32(16) == int32(0) {
		goto L433
	} else {
		goto L440
	}
L438:
	;
	F__ma_check_print_error(m, l0, int32(8537675), int32(0))
	mBase = m.M
	v3101 = m.ExcPending
	if v3101 != 0 {
		goto L10
	} else {
		goto L439
	}
L439:
	;
	v3102 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100864, 1))) = uint8(v3102)
	v3105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2808, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2808, 8))) = v3105 | int64(1048576)
	v3243 = v3102
	v3254 = v1011
	v3258 = v735
	v3269 = v1002
	v3277 = v93
	goto L14
L440:
	;
	v3114 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 64, 8)))
	v3117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2528, 4)))
	if v3117 == int32(2) {
		goto L441
	} else {
		goto L442
	}
L441:
	;
	v3120 = int64(7)
	goto L443
L442:
	;
	v3120 = int64(0)
	goto L443
L443:
	;
	v3121 = v3114 + v3120
	v3122 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2464, 8)))
	if v3121 == v3122 {
		goto L433
	} else {
		goto L444
	}
L444:
	;
	v3124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 776, 4)))
	v3125 = int32(0)
	v3127 = F_my_chsize(m, v3124, v3121, v3125, v3125)
	mBase = m.M
	v3128 = m.ExcPending
	if v3128 != 0 {
		goto L10
	} else {
		goto L445
	}
L445:
	;
	if v3127 <= int32(0) {
		goto L433
	} else {
		goto L446
	}
L446:
	;
	v3131 = m.G1
	v3134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3131+int32(368))), 0, 4)))
	goto L447
L447:
	;
	v3135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3134)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 96, 4))) = v3135
	F__ma_check_print_warning(m, l0, int32(8697434), v44+int32(96))
	mBase = m.M
	v3141 = m.ExcPending
	if v3141 != 0 {
		goto L10
	} else {
		goto L448
	}
L448:
	;
	goto L433
L449:
	;
	v3146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 72, 4))) = v3146
	goto L451
L450:
	;
	goto L451
L451:
	;
	v3148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1538, 1))))
	if v3148 != 0 {
		goto L452
	} else {
		goto L453
	}
L452:
	;
	v3168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2810, 1))))
	if v3168&int32(64) != 0 {
		goto L458
	} else {
		goto L459
	}
L453:
	;
	v3149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1396, 4)))
	v3150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 56, 8)))
	v3151 = int32(0)
	v3153 = F_my_chsize(m, v3149, v3150, v3151, v3151)
	mBase = m.M
	v3154 = m.ExcPending
	if v3154 != 0 {
		goto L10
	} else {
		goto L454
	}
L454:
	;
	if v3153 <= int32(0) {
		goto L452
	} else {
		goto L455
	}
L455:
	;
	v3157 = m.G1
	v3160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3157+int32(368))), 0, 4)))
	goto L456
L456:
	;
	v3161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3160)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 80, 4))) = v3161
	F__ma_check_print_warning(m, l0, int32(8697342), v44+int32(80))
	mBase = m.M
	v3167 = m.ExcPending
	if v3167 != 0 {
		goto L10
	} else {
		goto L457
	}
L457:
	;
	goto L452
L458:
	;
	v3184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2472, 8)))
	if v3184 != int64(0) {
		goto L463
	} else {
		goto L464
	}
L459:
	;
	v3171 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1022)), 0, 8)))
	if v54 == v3171 {
		goto L458
	} else {
		goto L460
	}
L460:
	;
	v3174 = v44 + int32(2864)
	v3176 = F_longlong10_to_str(m, v3171, v3174, int32(-10))
	mBase = m.M
	goto L461
L461:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 64, 4))) = v3174
	F_printf(m, int32(8933738), v44-int32(-64))
	mBase = m.M
	v3182 = m.ExcPending
	if v3182 != 0 {
		goto L10
	} else {
		goto L462
	}
L462:
	;
	goto L458
L463:
	;
	v3188 = v44 + int32(2864)
	v3190 = F_longlong10_to_str(m, v3184, v3188, int32(-10))
	mBase = m.M
	goto L466
L464:
	;
	goto L465
L465:
	;
	v3197 = int32(0)
	v3198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v1022 == v3198 {
		v3243 = v3197
		v3254 = v1011
		v3258 = v735
		v3269 = v1002
		v3277 = v93
		goto L14
	} else {
		goto L468
	}
L466:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 48, 4))) = v3188
	F__ma_check_print_warning(m, l0, int32(8669114), v44+int32(48))
	mBase = m.M
	v3196 = m.ExcPending
	if v3196 != 0 {
		goto L10
	} else {
		goto L467
	}
L467:
	;
	goto L465
L468:
	;
	v3200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	v3201 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1022)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3200)), 48, 8))) = v3201
	v3203 = int32(32)
	v3207 = int32(16)
	v3211 = int32(0)
	v3216, v3216__h, v3218, v3218__h, v3220, v3220__h = base.Simd_p_fx105(m, v1022, v3200)
	v3221 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1022)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3198)), 48, 8))) = v3221
	base.Simd_p_v128_store(m, v3198, v3203, v3220, v3220__h)
	base.Simd_p_v128_store(m, v3198, v3207, v3218, v3218__h)
	base.Simd_p_v128_store(m, v3198, v3211, v3216, v3216__h)
	v3243 = v3197
	v3254 = v1011
	v3258 = v735
	v3269 = v1002
	v3277 = v93
	goto L14
L469:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2448, 4))) = int32(0)
	v3243 = v83
	v3254 = v5
	v3258 = v84
	v3269 = v11
	v3277 = v93
	goto L14
L470:
	;
	v3284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2436, 4)))
	if v3284 != 0 {
		goto L471
	} else {
		goto L472
	}
L471:
	;
	v3287 = F_end_io_cache(m, v3284+int32(808))
	mBase = m.M
	v3288 = m.ExcPending
	if v3288 != 0 {
		goto L10
	} else {
		goto L474
	}
L472:
	;
	goto L473
L473:
	;
	v3297 = F_end_io_cache(m, l0+int32(101384))
	mBase = m.M
	v3298 = m.ExcPending
	if v3298 != 0 {
		goto L10
	} else {
		goto L475
	}
L474:
	;
	v3289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2436, 4)))
	v3290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3289)), 1024, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3289)), 1024, 4))) = v3290 & int32(-19)
	goto L473
L475:
	;
	v3299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1024, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1024, 4))) = v3299 & int32(-19)
	if l3 != 0 {
		goto L476
	} else {
		goto L477
	}
L476:
	;
	if v3258 < int32(0) {
		goto L483
	} else {
		goto L484
	}
L477:
	;
	v3303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2728, 4)))
	if v3303 == int32(0) {
		goto L476
	} else {
		goto L478
	}
L478:
	;
	v3308 = F_end_io_cache(m, v44+int32(2704))
	mBase = m.M
	v3309 = m.ExcPending
	if v3309 != 0 {
		goto L10
	} else {
		goto L479
	}
L479:
	;
	goto L476
L480:
	;
	v3431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 336, 4)))
	v3433 = v3431 | int32(32)
	if l3 != 0 {
		goto L512
	} else {
		goto L513
	}
L481:
	;
	v3418 = int32(0)
	v3419 = int32(1)
	v3420 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 288, 8)))
	if v3269 != v3420 {
		v3426 = v3418
		v3428 = v3419
		goto L480
	} else {
		goto L511
	}
L482:
	;
	v3355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100812, 4)))
	if v3355 == int32(0) {
		goto L494
	} else {
		goto L495
	}
L483:
	;
	if v3243 == int32(0) {
		goto L481
	} else {
		goto L493
	}
L484:
	;
	if v3243 != 0 {
		goto L483
	} else {
		goto L485
	}
L485:
	;
	v3313 = F_my_close(m, v3258, int32(0))
	mBase = m.M
	v3314 = m.ExcPending
	if v3314 != 0 {
		goto L10
	} else {
		goto L486
	}
L486:
	;
	v3315 = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 776, 4))) = v3315
	v3318 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2880, 8)))
	v3319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2808, 4)))
	v3322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1164, 4)))
	v3326 = F_fn_format(m, v44+int32(4672), v3322, int32(8951523), int32(8794460), int32(38))
	mBase = m.M
	v3327 = m.ExcPending
	if v3327 != 0 {
		goto L10
	} else {
		goto L487
	}
L487:
	;
	v3328 = int32(1)
	v3330 = v44 + int32(4672)
	v3338 = F_fn_format(m, v44+int32(4160), v3330, int32(8951523), int32(8786350), int32(6))
	mBase = m.M
	v3339 = m.ExcPending
	if v3339 != 0 {
		goto L10
	} else {
		goto L488
	}
L488:
	;
	v3345 = F_my_redel(m, v3330, v3338, v3318, v53|v3319<<(uint(int32(6))%32)&int32(256))
	mBase = m.M
	v3346 = m.ExcPending
	if v3346 != 0 {
		goto L10
	} else {
		goto L489
	}
L489:
	;
	if v3345 != 0 {
		v3351 = v3328
		v3354 = v3315
		goto L482
	} else {
		goto L490
	}
L490:
	;
	v3347 = F__ma_open_datafile(m, l1, v46)
	mBase = m.M
	v3348 = m.ExcPending
	if v3348 != 0 {
		goto L10
	} else {
		goto L491
	}
L491:
	;
	if v3347 != 0 {
		v3351 = v3328
		v3354 = v3315
		goto L482
	} else {
		goto L492
	}
L492:
	;
	goto L481
L493:
	;
	v3351 = v3243
	v3354 = v3258
	goto L482
L494:
	;
	v3358 = m.G1
	v3361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3358+int32(368))), 0, 4)))
	goto L497
L495:
	;
	goto L496
L496:
	;
	v3370 = int32(1)
	v3372 = F__ma_flush_table_files(m, l1, int32(3), v3370, v3370)
	mBase = m.M
	v3373 = m.ExcPending
	if v3373 != 0 {
		goto L10
	} else {
		goto L499
	}
L497:
	;
	v3362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3361)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 4))) = v3362
	F__ma_check_print_error(m, l0, int32(8526290), v44+int32(16))
	mBase = m.M
	v3368 = m.ExcPending
	if v3368 != 0 {
		goto L10
	} else {
		goto L498
	}
L498:
	;
	goto L496
L499:
	;
	if v3372 != 0 {
		goto L500
	} else {
		goto L501
	}
L500:
	;
	v3374 = m.G1
	v3377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3374+int32(368))), 0, 4)))
	goto L503
L501:
	;
	goto L502
L502:
	;
	v3383 = int32(0)
	if v3354 < v3383 {
		goto L505
	} else {
		goto L506
	}
L503:
	;
	v3378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3377)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4))) = v3378
	F__ma_check_print_error(m, l0, int32(8467976), v44)
	mBase = m.M
	v3382 = m.ExcPending
	if v3382 != 0 {
		goto L10
	} else {
		goto L504
	}
L504:
	;
	goto L502
L505:
	;
	v3398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v3399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3398)), 336, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3398)), 336, 4))) = v3399 | int32(6)
	v3403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1032, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1032, 4))) = v3403 | int32(1)
	v3407 = m.G1
	v3410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3407+int32(368))), 0, 4)))
	goto L510
L506:
	;
	v3387 = F_my_close(m, v3354, int32(0))
	mBase = m.M
	v3388 = m.ExcPending
	if v3388 != 0 {
		goto L10
	} else {
		goto L507
	}
L507:
	;
	v3392 = F_my_delete(m, l0+int32(100868), int32(16))
	mBase = m.M
	v3393 = m.ExcPending
	if v3393 != 0 {
		goto L10
	} else {
		goto L508
	}
L508:
	;
	v3394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 776, 4)))
	if v3394 != v3354 {
		goto L505
	} else {
		goto L509
	}
L509:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 776, 4))) = int32(-1)
	goto L505
L510:
	;
	v3411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v3412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3410)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3411)), 1204, 4))) = v3412
	v3426 = v3351
	v3428 = v3383
	goto L480
L511:
	;
	v3422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 336, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 336, 4))) = v3422 & int32(-17)
	v3426 = v3418
	v3428 = v3419
	goto L480
L512:
	;
	v3436 = v3433
	goto L514
L513:
	;
	v3436 = v3433 & int32(-449)
	goto L514
L514:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 336, 4))) = v3436
	v3439 = v44 + int32(2380)
	v3442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3439)), 0, 4)))
	if v3442 == int32(0) {
		goto L516
	} else {
		goto L517
	}
L515:
	;
	v3493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+int32(2352))), 0, 4)))
	goto L530
L516:
	;
	goto L515
L517:
	;
	v3445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3439)), 12, 4)))
	if v3445 == int32(0) {
		goto L516
	} else {
		goto L518
	}
L518:
	;
	v3449 = v44 + int32(2392)
	goto L519
L519:
	;
	v3453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3449)), 0, 4)))
	v3457 = base.AtomicRmwCmpxchg32(m, v3449, int32(0), v3453, v3453|int32(-2147483648))
	if v3453 != v3457 {
		goto L519
	} else {
		goto L521
	}
L520:
	;
	v3460 = v44 + int32(2388)
	goto L522
L521:
	;
	goto L520
L522:
	;
	v3464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3460)), 0, 4)))
	v3468 = base.AtomicRmwCmpxchg32(m, v3460, int32(0), v3464, v3464+int32(1))
	if v3464 != v3468 {
		goto L522
	} else {
		goto L524
	}
L523:
	;
	v3470 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v3460, v3470)
	mBase = m.M
	v3472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3449)), 0, 4)))
	if v3472&v3470 == int32(0) {
		goto L516
	} else {
		goto L525
	}
L524:
	;
	goto L523
L525:
	;
	v3478 = v3472
	goto L526
L526:
	;
	F___wait(m, v3449, int32(0), v3478)
	mBase = m.M
	v3482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3449)), 0, 4)))
	if v3482&int32(2147483647) != 0 {
		v3478 = v3482
		goto L526
	} else {
		goto L528
	}
L527:
	;
	goto L516
L528:
	;
	goto L527
L529:
	;
	if v3277 != 0 {
		goto L533
	} else {
		goto L534
	}
L530:
	;
	goto L532
L532:
	;
	goto L529
L533:
	;
	v3498 = F__ma_reenable_logging_for_table(m, l1, int32(0))
	mBase = m.M
	v3499 = m.ExcPending
	if v3499 != 0 {
		goto L10
	} else {
		goto L536
	}
L534:
	;
	goto L535
L535:
	;
	v3500 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 1739, 1))))
	v3501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v3502 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3501)), 1544, 1))))
	v3508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v3509 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3508)), 1544, 1))))
	if v3509 != 0 {
		goto L538
	} else {
		goto L539
	}
L536:
	;
	goto L535
L537:
	;
	v3543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3543)), 1539, 1))) = uint8(v3500)
	v3545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2456, 4)))
	F_my_free(m, v3545)
	mBase = m.M
	v3547 = m.ExcPending
	if v3547 != 0 {
		goto L10
	} else {
		goto L549
	}
L538:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3508)), 1539, 1))) = uint8(v3502)
	v3511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1156, 4)))
	if v3502 != 0 {
		goto L541
	} else {
		goto L542
	}
L539:
	;
	goto L540
L540:
	;
	goto L537
L541:
	;
	v3514 = int32(8)
	goto L543
L542:
	;
	v3514 = int32(13)
	goto L543
L543:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1156, 4))) = v3514
	v3516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v3517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3516)), 1472, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1016, 4))) = v3517
	v3519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3516)), 940, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1020, 4))) = v3519
	if v3502 == int32(0) {
		goto L545
	} else {
		goto L546
	}
L544:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1156, 4))) = v3511
	v3535 = v3533 + v3508
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4))) = v3535
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v3535
	goto L540
L545:
	;
	v3524 = int32(24)
	v3525 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1120, 1))))
	if v3525 != 0 {
		v3533 = v3524
		goto L544
	} else {
		goto L548
	}
L546:
	;
	v3526 = int32(80)
	goto L547
L547:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1016, 4))) = v3517 + int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1020, 4))) = v3519 | int32(1)
	v3533 = v3526
	goto L544
L548:
	;
	v3526 = v3524
	goto L547
L549:
	;
	v3548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2448, 4)))
	F_my_free(m, v3548)
	mBase = m.M
	v3550 = m.ExcPending
	if v3550 != 0 {
		goto L10
	} else {
		goto L550
	}
L550:
	;
	F_my_free(m, v3254)
	mBase = m.M
	v3552 = m.ExcPending
	if v3552 != 0 {
		goto L10
	} else {
		goto L551
	}
L551:
	;
	v3553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2444, 4)))
	F_my_free(m, v3553)
	mBase = m.M
	v3555 = m.ExcPending
	if v3555 != 0 {
		goto L10
	} else {
		goto L552
	}
L552:
	;
	if v3428 == int32(0) {
		goto L553
	} else {
		goto L554
	}
L553:
	;
	m.G0 = v44 + int32(6832)
	return v3426
L554:
	;
	v3558 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2811, 1))))
	if v3558&int32(4) == int32(0) {
		goto L553
	} else {
		goto L555
	}
L555:
	;
	v3563 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1136, 4))) = v3563
	v3565 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 23, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1480, 4))) = v3565
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 22, 1))) = uint8(v3565)
	v3568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1356, 4)))
	v3570 = v3568 & int32(-5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 5, 1))) = uint8(v3570)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1356, 4))) = v3570
	v3574 = int32(base.Ui32(v3568) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 1))) = uint8(v3574)
	v3577 = v44 + int32(4672)
	base.MemoryCopy(m, v3577, v46, int32(2152))
	v3584 = int32(1287)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1308, 4))) = v3584
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1304, 4))) = v3584
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1272, 4))) = int32(1288)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1264, 4))) = int32(1289)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1260, 4))) = int32(1290)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1256, 4))) = int32(1291)
	v3596 = int32(1292)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1252, 4))) = v3596
	v3598 = int32(1293)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1244, 4))) = v3598
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1236, 4))) = v3596
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1232, 4))) = v3598
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1228, 4))) = int32(1294)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1224, 4))) = int32(1295)
	v3608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1480, 4)))
	switch v3608 {
	case 0:
		goto L560
	case 1:
		goto L561
	case 2:
		goto L562
	case 3:
		goto L558
	case 4:
		goto L559
	default:
		goto L563
	}
L556:
	;
	v3757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 5976, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1304, 4))) = v3757
	v3759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 5980, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1308, 4))) = v3759
	goto L553
L557:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1320, 4))) = int32(1210)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1316, 4))) = int32(1211)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1296, 4))) = v3744
	if v3608 == int32(2) {
		goto L575
	} else {
		goto L576
	}
L558:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1272, 4))) = int32(1326)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1264, 4))) = int32(1327)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1236, 4))) = int32(1328)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1232, 4))) = int32(1329)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1228, 4))) = int32(1330)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1224, 4))) = int32(1331)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1252, 4))) = int32(1332)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1244, 4))) = int32(1333)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1260, 4))) = int32(1334)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1256, 4))) = int32(1335)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1248, 4))) = int32(1336)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1284, 4))) = int32(1337)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1280, 4))) = int32(1338)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1240, 4))) = int32(1339)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1276, 4))) = int32(1340)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1300, 4))) = int32(1341)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1268, 4))) = int32(1342)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1308, 4))) = int32(1343)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1304, 4))) = int32(1344)
	v3739 = int32(1301)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1288, 4))) = v3739
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1292, 4))) = int32(0)
	v3744 = v3739
	goto L557
L559:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1280, 4))) = int32(1320)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1248, 4))) = int32(1321)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1240, 4))) = int32(1322)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1276, 4))) = int32(1323)
	v3691 = int32(1324)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1308, 4))) = v3691
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1268, 4))) = int32(1325)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1304, 4))) = v3691
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1300, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1284, 8))) = int64(0)
	v3744 = v3563
	goto L557
L560:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1284, 4))) = int32(1311)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1280, 4))) = int32(1312)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1248, 4))) = int32(1313)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1240, 4))) = int32(1314)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1276, 4))) = int32(1315)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1308, 4))) = int32(1316)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1304, 4))) = int32(1317)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1300, 4))) = int32(1318)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1268, 4))) = int32(1319)
	v3673 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 23, 1))))
	if v3673 != 0 {
		goto L572
	} else {
		goto L573
	}
L561:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1300, 4))) = int32(1302)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1284, 4))) = int32(1303)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1280, 4))) = int32(1304)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1248, 4))) = int32(1305)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1240, 4))) = int32(1306)
	v3641 = int32(1301)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1292, 4))) = v3641
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1288, 4))) = v3641
	v3646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 900, 4)))
	if v3646 != 0 {
		goto L569
	} else {
		goto L570
	}
L562:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1248, 4))) = int32(1296)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1240, 4))) = int32(1297)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1228, 4))) = int32(1298)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1224, 4))) = int32(1299)
	v3618 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 23, 1))))
	if v3618 == int32(0) {
		goto L565
	} else {
		goto L566
	}
L563:
	;
	v3609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1288, 4)))
	v3744 = v3609
	goto L557
L564:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1292, 4))) = v3628
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1288, 4))) = v3628
	v3744 = v3628
	goto L557
L565:
	;
	v3622 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1357, 1))))
	if v3622&int32(4) == int32(0) {
		v3628 = int32(1300)
		goto L564
	} else {
		goto L568
	}
L566:
	;
	goto L567
L567:
	;
	v3628 = int32(1301)
	goto L564
L568:
	;
	goto L567
L569:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1268, 4))) = int32(1307)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1276, 4))) = int32(1308)
	v3744 = v3641
	goto L557
L570:
	;
	goto L571
L571:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1276, 4))) = int32(1309)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1268, 4))) = int32(1310)
	v3744 = v3641
	goto L557
L572:
	;
	v3680 = int32(1301)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1288, 4))) = v3680
	v3744 = v3680
	goto L557
L573:
	;
	v3674 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1357, 1))))
	if v3674&int32(4) != 0 {
		goto L572
	} else {
		goto L574
	}
L574:
	;
	v3677 = int32(1300)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1288, 4))) = v3677
	v3744 = v3677
	goto L557
L575:
	;
	goto L556
L576:
	;
	v3752 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1356, 4)))
	if v3752&int32(32) != 0 {
		goto L575
	} else {
		goto L577
	}
L577:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3577)), 1288, 8))) = int64(0)
	goto L575
}
func F_maria_rrnd(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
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
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v4 & int32(1025)
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 1))))
	if v8&int32(16) == int32(0) {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8))) = l2
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1240, 4)))
		v31 = m.T0[v30].(func(*base.Module, int32, int32, int64) int32)(m, l0, l1, l2)
		mBase = m.M
		v32 = m.ExcPending
		if v32 != 0 {
			return int32(0)
		} else {
			return v31
		}
	} else {
		v16 = F_my_b_flush_io_cache(m, l0+int32(808), int32(1))
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			if v16 == int32(0) {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8))) = l2
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1240, 4)))
				v31 = m.T0[v30].(func(*base.Module, int32, int32, int64) int32)(m, l0, l1, l2)
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					return int32(0)
				} else {
					return v31
				}
			} else {
				v22 = m.G1
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(368))), 0, 4)))
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
				return v26
			}
		}
	}
}
func F_maria_rtree_get_req(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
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
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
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
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v95 int32
	_ = v95
	var v108 int32
	_ = v108
	var v113 int64
	_ = v113
	var v114 int64
	_ = v114
	var v123 int64
	_ = v123
	var v131 int64
	_ = v131
	var v137 int64
	_ = v137
	var v145 int64
	_ = v145
	var v146 int64
	_ = v146
	var v156 int64
	_ = v156
	var v167 int64
	_ = v167
	var v181 int64
	_ = v181
	var v182 int64
	_ = v182
	var v187 int32
	_ = v187
	var v193 int32
	_ = v193
	var v202 int64
	_ = v202
	var v203 int64
	_ = v203
	var v204 int64
	_ = v204
	var v208 int64
	_ = v208
	var v212 int64
	_ = v212
	var v218 int64
	_ = v218
	var v219 int64
	_ = v219
	var v220 int64
	_ = v220
	var v224 int64
	_ = v224
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v243 int64
	_ = v243
	var v246 int64
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v257 int32
	_ = v257
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v284 int32
	_ = v284
	var v290 int64
	_ = v290
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v315 int32
	_ = v315
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v354 int32
	_ = v354
	var v358 int32
	_ = v358
	v16 = m.G0
	v18 = v16 - int32(80)
	m.G0 = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1168, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v26 = v18 + int32(76) - v25
	v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 46, 2))))
	if base.Ui32(v26) <= base.Ui32(v27+int32(32768)) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v18 + int32(80)
	return v358
L2:
	;
	v61 = F__ma_fetch_keypage(m, v18+int32(24), l0, l1, l2, int32(0), v56)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L6
	} else {
		goto L11
	}
L3:
	;
	v45 = F_my_malloc(m, v27, int32(65552))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	if base.B2i32(base.Ui32(v26) <= base.Ui32(v27|int32(65536)))&base.B2i32(base.Ui32(int32(4097)) <= base.Ui32(v27)) != 0 {
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v41 = v18 - (v27+int32(15))&int32(131056)
	m.G0 = v41
	v56 = v41
	v57 = int32(1)
	goto L2
L6:
	;
	return int32(0)
L7:
	;
	if v45 != 0 {
		v56 = v45
		v57 = int32(0)
		goto L2
	} else {
		goto L8
	}
L8:
	;
	v49 = m.G1
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(368))), 0, 4)))
	goto L9
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4))) = int32(128)
	v358 = int32(-1)
	goto L1
L10:
	;
	if v57 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L11:
	;
	if v61 != 0 {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v65 = v20 + l3<<(uint(int32(2))%32)
	v66 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 50, 2))))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 56, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1180, 4)))
	if l3 <= v69 {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	if v57 != 0 {
		v358 = v333
		goto L1
	} else {
		goto L53
	}
L14:
	;
	v284 = v66 - v83
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = v284
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = v79
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = l1
	v290 = F__ma_row_pos_from_key(m, v18+int32(4))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4))) = v284
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8))) = v290
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 884, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 4))) = v293
	v295 = v293 + v284
	if v295 != 0 {
		goto L44
	} else {
		goto L45
	}
L15:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 48, 4)))
	v81 = v67 + v80
	if base.Ui32(v79) < base.Ui32(v81) {
		goto L22
	} else {
		goto L23
	}
L16:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	if v68 != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L18
L18:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1380, 4)))
	v79 = v67 + v76 + v68
	goto L15
L19:
	;
	v74 = int32(0)
	goto L21
L20:
	;
	v74 = v66
	goto L21
L21:
	;
	v79 = v67 + v71 + v74
	goto L15
L22:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 884, 4)))
	if v68 == int32(0) {
		goto L14
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8))) = int64(-1)
	v277 = m.G1
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277+int32(368))), 0, 4)))
	goto L43
L25:
	;
	v95 = int32(0)
	goto L26
L26:
	;
	v108 = v95 + v79 - v68
	switch v68 - int32(1) {
	case 0:
		goto L30
	case 1:
		goto L31
	case 2:
		goto L32
	case 3:
		goto L33
	case 4:
		goto L34
	case 5:
		goto L35
	case 6:
		goto L36
	default:
		v243 = int64(-1)
		goto L29
	}
L27:
	;
	goto L24
L28:
	;
	v247 = F_maria_rtree_get_req(m, l0, l1, v246, l3+int32(1))
	mBase = m.M
	v248 = m.ExcPending
	if v248 != 0 {
		goto L6
	} else {
		goto L37
	}
L29:
	;
	v246 = v243
	goto L28
L30:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18543072, 0, 4)))
	v240 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 1))))
	v243 = base.I64_extend_i32_u(v239 * v240)
	goto L29
L31:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18543072, 0, 4)))
	v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 1, 1))))
	v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 1))))
	v246 = base.I64_extend_i32_u(v230 * (v231 | v232<<(uint(int32(8))%32)))
	goto L28
L32:
	;
	v218 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18543072, 0, 4))))
	v219 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 2, 1))))
	v220 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 1, 1))))
	v224 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 1))))
	v246 = v218 * (v219 | v220<<(uint(int64(8))%64) | v224<<(uint(int64(16))%64))
	goto L28
L33:
	;
	v202 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18543072, 0, 4))))
	v203 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 3, 1))))
	v204 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 2, 1))))
	v208 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 1, 1))))
	v212 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 1))))
	v246 = v202 * (v203 | v204<<(uint(int64(8))%64) | v208<<(uint(int64(16))%64) | v212<<(uint(int64(24))%64))
	goto L28
L34:
	;
	v181 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18543072, 0, 4))))
	v182 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 1))))
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+int32(1))), 0, 4)))
	v193 = int32(8)
	v246 = v181 * (v182<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v187^base.I32_rotr(v187, int32(16)))&int32(-16711936))>>(uint(v193)%32))^base.I32_rotr(v187, v193)))
	goto L28
L35:
	;
	v145 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18543072, 0, 4))))
	v146 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4))))
	v156 = int64(8)
	v167 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+int32(4))), 0, 2))))
	v246 = v145 * (v146<<(uint(int64(40))%64)&int64(280375465082880) | v146<<(uint(int64(24))%64)&int64(1095216660480) | (v146<<(uint(v156)%64)&int64(4278190080) | int64(base.Ui64(v146)>>(uint(v156)%64))&int64(16711680) | (v167<<(uint(v156)%64)&int64(65280) | int64(base.Ui64(v167<<(uint(int64(48))%64))>>(uint(int64(56))%64)))))
	goto L28
L36:
	;
	v113 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18543072, 0, 4))))
	v114 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4))))
	v123 = int64(16)
	v131 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 4, 2))))
	v137 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 6, 1))))
	v246 = v113 * (v114<<(uint(int64(48))%64)&int64(71776119061217280) | (v114<<(uint(int64(32))%64)&int64(280375465082880) | v114<<(uint(v123)%64)&int64(1095216660480)) | (v114&int64(4278190080) | v131<<(uint(v123)%64)&int64(16711680) | (v137 | v131&int64(65280))))
	goto L28
L37:
	;
	if v247 != int32(1) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	if v247 != 0 {
		goto L10
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1180, 4))) = l3
	v257 = v95 + (v68 + v66 - v83)
	if base.Ui32(v79+v257) < base.Ui32(v81) {
		v95 = v257
		goto L26
	} else {
		goto L42
	}
L41:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = v79 - v251 + v95
	v333 = int32(0)
	goto L13
L42:
	;
	goto L27
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 4))) = int32(120)
	v333 = int32(1)
	goto L13
L44:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4)))
	base.MemoryCopy(m, v296, v79, v295)
	goto L46
L45:
	;
	goto L46
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1180, 4))) = l3
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = v79 - v299
	if base.Ui32(v79+v66) < base.Ui32(v81) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048, 4))) = v65
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 600, 4)))
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 48, 4)))
	if v307 != 0 {
		goto L50
	} else {
		goto L51
	}
L48:
	;
	v315 = int32(1)
	goto L49
L49:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1117, 1))) = uint8(v315)
	v333 = int32(0)
	goto L13
L50:
	;
	base.MemoryCopy(m, v306, v299, v307)
	goto L52
L51:
	;
	goto L52
L52:
	;
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 628, 4))) = v306 + v309
	v315 = int32(0)
	goto L49
L53:
	;
	F_my_free(m, v56)
	mBase = m.M
	v335 = m.ExcPending
	if v335 != 0 {
		goto L6
	} else {
		goto L54
	}
L54:
	;
	v358 = v333
	goto L1
L55:
	;
	F_my_free(m, v56)
	mBase = m.M
	v354 = m.ExcPending
	if v354 != 0 {
		goto L6
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8))) = int64(-1)
	v358 = int32(-1)
	goto L1
L58:
	;
	goto L57
}
func F_maria_status(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int64
	_ = v15
	var v24 int32
	_ = v24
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
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int64
	_ = v44
	var v46 int64
	_ = v46
	var v48 int64
	_ = v48
	var v50 int64
	_ = v50
	var v52 int64
	_ = v52
	var v54 int32
	_ = v54
	var v56 int64
	_ = v56
	var v61 int64
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v73 int64
	_ = v73
	var v77 int32
	_ = v77
	var v79 int64
	_ = v79
	var v81 int32
	_ = v81
	var v82 int64
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int64
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v104 int64
	_ = v104
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v113 int64
	_ = v113
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int64
	_ = v120
	var v121 int64
	_ = v121
	var v128 int64
	_ = v128
	var v130 int64
	_ = v130
	var v133 int64
	_ = v133
	v10 = m.G0
	v12 = v10 - int32(144)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v15
	if l2 == int32(1) {
		m.G0 = v12 + int32(144)
		return
	} else {
		if l2&int32(2) == int32(0) {
			v24 = v14 + int32(1672)
			v25 = F___pthread_mutex_lock(m, v24)
			mBase = m.M
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1460, 4)))
			if v27 == int32(0) {
				v31 = F__ma_writeinfo(m, l0, int32(0))
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					return
				} else {
					v33 = F___pthread_mutex_unlock(m, v24)
					mBase = m.M
					if l2&int32(16) != 0 {
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1084, 4)))
						if v37 == int32(2) {
							v43 = v14 + int32(24)
						} else {
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							v43 = v42
						}
						v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v44
						v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = v46
						v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 8))) = v48
						v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8))) = v50
						v52 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 56, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 8))) = v52
						v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 18, 1))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4))) = v54
						v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 320, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 8))) = v56
						if v44 != int64(0) {
							v61 = base.I64_div_u_s(v50-v48, v44)
							v64 = base.I32_wrap_i64(v61)
						} else {
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1360, 4)))
							v64 = v63
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4))) = v64
					} else {
					}
					if l2&int32(32) != 0 {
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1080, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 4))) = v71
						v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 712, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8))) = v73
					} else {
					}
					if l2&int32(8) != 0 {
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 836, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4))) = v77
						v79 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 792, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8))) = v79
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 800, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 8))) = v82
						v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4))) = v84
						v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1356, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4))) = v86
						v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 304, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 8))) = v88
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 884, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 156, 4))) = v90
						v92 = int32(0)
						v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 1480, 4)))
						if v94 == v92 {
							v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 840, 4)))
							v98 = v97
						} else {
							v98 = v92
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 164, 4))) = int32(-1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 4))) = v98
						v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 248, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 124, 4))) = v102
						v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 288, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8))) = v104
						v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1164, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 4))) = v106
						v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1172, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 140, 4))) = v108
						v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1480, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 144, 4))) = v110
					} else {
					}
					v113 = int64(0)
					if l2&int32(4) == int32(0) {
						v121 = v113
					} else {
						v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
						v119 = F_fstat(m, v118, v12)
						mBase = m.M
						if v119 != 0 {
							v121 = v113
						} else {
							v120 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 8)))
							v121 = v120
						}
					}
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 8))) = v121
					if l2&int32(64) == int32(0) {
					} else {
						v128 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 216, 8)))
						v130 = v128 + int64(1)
						if v130 == int64(0) {
							v133 = int64(-1)
						} else {
							v133 = v130
						}
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 8))) = v133
					}
					m.G0 = v12 + int32(144)
					return
				}
			} else {
				v33 = F___pthread_mutex_unlock(m, v24)
				mBase = m.M
				if l2&int32(16) != 0 {
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1084, 4)))
					if v37 == int32(2) {
						v43 = v14 + int32(24)
					} else {
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						v43 = v42
					}
					v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v44
					v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = v46
					v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 8))) = v48
					v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8))) = v50
					v52 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 56, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 8))) = v52
					v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 18, 1))))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4))) = v54
					v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 320, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 8))) = v56
					if v44 != int64(0) {
						v61 = base.I64_div_u_s(v50-v48, v44)
						v64 = base.I32_wrap_i64(v61)
					} else {
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1360, 4)))
						v64 = v63
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4))) = v64
				} else {
				}
				if l2&int32(32) != 0 {
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1080, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 4))) = v71
					v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 712, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8))) = v73
				} else {
				}
				if l2&int32(8) != 0 {
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 836, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4))) = v77
					v79 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 792, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8))) = v79
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 800, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 8))) = v82
					v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4))) = v84
					v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1356, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4))) = v86
					v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 304, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 8))) = v88
					v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 884, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 156, 4))) = v90
					v92 = int32(0)
					v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 1480, 4)))
					if v94 == v92 {
						v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 840, 4)))
						v98 = v97
					} else {
						v98 = v92
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 164, 4))) = int32(-1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 4))) = v98
					v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 248, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 124, 4))) = v102
					v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 288, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8))) = v104
					v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1164, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 4))) = v106
					v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1172, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 140, 4))) = v108
					v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1480, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 144, 4))) = v110
				} else {
				}
				v113 = int64(0)
				if l2&int32(4) == int32(0) {
					v121 = v113
				} else {
					v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
					v119 = F_fstat(m, v118, v12)
					mBase = m.M
					if v119 != 0 {
						v121 = v113
					} else {
						v120 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 8)))
						v121 = v120
					}
				}
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 8))) = v121
				if l2&int32(64) == int32(0) {
				} else {
					v128 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 216, 8)))
					v130 = v128 + int64(1)
					if v130 == int64(0) {
						v133 = int64(-1)
					} else {
						v133 = v130
					}
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 8))) = v133
				}
				m.G0 = v12 + int32(144)
				return
			}
		} else {
			if l2&int32(16) != 0 {
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1084, 4)))
				if v37 == int32(2) {
					v43 = v14 + int32(24)
				} else {
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					v43 = v42
				}
				v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v44
				v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = v46
				v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 8))) = v48
				v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8))) = v50
				v52 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 56, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 8))) = v52
				v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 18, 1))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4))) = v54
				v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 320, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 8))) = v56
				if v44 != int64(0) {
					v61 = base.I64_div_u_s(v50-v48, v44)
					v64 = base.I32_wrap_i64(v61)
				} else {
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1360, 4)))
					v64 = v63
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4))) = v64
			} else {
			}
			if l2&int32(32) != 0 {
				v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1080, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 4))) = v71
				v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 712, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8))) = v73
			} else {
			}
			if l2&int32(8) != 0 {
				v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 836, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4))) = v77
				v79 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 792, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8))) = v79
				v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 800, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 8))) = v82
				v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4))) = v84
				v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1356, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4))) = v86
				v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 304, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 8))) = v88
				v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 884, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 156, 4))) = v90
				v92 = int32(0)
				v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 1480, 4)))
				if v94 == v92 {
					v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 840, 4)))
					v98 = v97
				} else {
					v98 = v92
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 164, 4))) = int32(-1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 4))) = v98
				v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 248, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 124, 4))) = v102
				v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 288, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8))) = v104
				v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1164, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 4))) = v106
				v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1172, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 140, 4))) = v108
				v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1480, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 144, 4))) = v110
			} else {
			}
			v113 = int64(0)
			if l2&int32(4) == int32(0) {
				v121 = v113
			} else {
				v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
				v119 = F_fstat(m, v118, v12)
				mBase = m.M
				if v119 != 0 {
					v121 = v113
				} else {
					v120 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 8)))
					v121 = v120
				}
			}
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 8))) = v121
			if l2&int32(64) == int32(0) {
			} else {
				v128 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 216, 8)))
				v130 = v128 + int64(1)
				if v130 == int64(0) {
					v133 = int64(-1)
				} else {
					v133 = v130
				}
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 8))) = v133
			}
			m.G0 = v12 + int32(144)
			return
		}
	}
}
