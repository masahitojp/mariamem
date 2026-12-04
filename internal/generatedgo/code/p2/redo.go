package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_exec_REDO_LOGREC_DEBUG_INFO(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int64
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	v2 = int32(0)
	v6 = m.G0
	v7 = int32(16)
	v8 = v6 - v7
	m.G0 = v8
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v7)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396532, 0, 4)))
	if base.Ui32(v14) < base.Ui32(v12) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396532, 0, 4))) = v12
		v18 = int32(27396528)
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396528, 0, 4)))
		v22 = F_my_realloc(m, v20, v12, int32(80))
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396528, 0, 4))) = v22
			v29 = v22
			if v29 != 0 {
				v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
				v34 = l0 + int32(16)
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
				v36 = F_translog_read_record(m, v31, int32(0), v35, v29)
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return int32(0)
				} else {
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
					if v36 == v38 {
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396528, 0, 4)))
						v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))))
						if v51 != 0 {
							v65 = v2
							m.G0 = v8 + int32(16)
							return v65
						} else {
							v52 = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v36 - v52
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v50 + v52
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
							F_tprint(m, v59, int32(8935146), v8)
							mBase = m.M
							v62 = m.ExcPending
							if v62 != 0 {
								return int32(0)
							} else {
								v65 = v2
								m.G0 = v8 + int32(16)
								return v65
							}
						}
					} else {
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
						F_eprint(m, v43, int32(8660995), int32(0))
						mBase = m.M
						v47 = m.ExcPending
						if v47 != 0 {
							return int32(0)
						} else {
							v65 = int32(1)
							m.G0 = v8 + int32(16)
							return v65
						}
					}
				}
			} else {
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
				F_eprint(m, v43, int32(8660995), int32(0))
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					return int32(0)
				} else {
					v65 = int32(1)
					m.G0 = v8 + int32(16)
					return v65
				}
			}
		}
	} else {
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396528, 0, 4)))
		v29 = v28
		if v29 != 0 {
			v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
			v34 = l0 + int32(16)
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
			v36 = F_translog_read_record(m, v31, int32(0), v35, v29)
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				return int32(0)
			} else {
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
				if v36 == v38 {
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396528, 0, 4)))
					v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))))
					if v51 != 0 {
						v65 = v2
						m.G0 = v8 + int32(16)
						return v65
					} else {
						v52 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v36 - v52
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v50 + v52
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
						F_tprint(m, v59, int32(8935146), v8)
						mBase = m.M
						v62 = m.ExcPending
						if v62 != 0 {
							return int32(0)
						} else {
							v65 = v2
							m.G0 = v8 + int32(16)
							return v65
						}
					}
				} else {
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
					F_eprint(m, v43, int32(8660995), int32(0))
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						return int32(0)
					} else {
						v65 = int32(1)
						m.G0 = v8 + int32(16)
						return v65
					}
				}
			}
		} else {
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
			F_eprint(m, v43, int32(8660995), int32(0))
			mBase = m.M
			v47 = m.ExcPending
			if v47 != 0 {
				return int32(0)
			} else {
				v65 = int32(1)
				m.G0 = v8 + int32(16)
				return v65
			}
		}
	}
}
func F_exec_REDO_LOGREC_IMPORTED_TABLE(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int64
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	v6 = m.G0
	v7 = int32(16)
	v8 = v6 - v7
	m.G0 = v8
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v7)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396532, 0, 4)))
	if base.Ui32(v14) < base.Ui32(v12) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396532, 0, 4))) = v12
		v18 = int32(27396528)
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396528, 0, 4)))
		v22 = F_my_realloc(m, v20, v12, int32(80))
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396528, 0, 4))) = v22
			v29 = v22
			if v29 != 0 {
				v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
				v34 = l0 + int32(16)
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
				v36 = F_translog_read_record(m, v31, int32(0), v35, v29)
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return int32(0)
				} else {
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
					if v36 == v38 {
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396528, 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v49
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
						F_tprint(m, v52, int32(8937846), v8)
						mBase = m.M
						v55 = m.ExcPending
						if v55 != 0 {
							return int32(0)
						} else {
							v57 = int32(0)
							m.G0 = v8 + int32(16)
							return v57
						}
					} else {
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
						F_eprint(m, v42, int32(8661303), int32(0))
						mBase = m.M
						v46 = m.ExcPending
						if v46 != 0 {
							return int32(0)
						} else {
							v57 = int32(1)
							m.G0 = v8 + int32(16)
							return v57
						}
					}
				}
			} else {
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
				F_eprint(m, v42, int32(8661303), int32(0))
				mBase = m.M
				v46 = m.ExcPending
				if v46 != 0 {
					return int32(0)
				} else {
					v57 = int32(1)
					m.G0 = v8 + int32(16)
					return v57
				}
			}
		}
	} else {
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396528, 0, 4)))
		v29 = v28
		if v29 != 0 {
			v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
			v34 = l0 + int32(16)
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
			v36 = F_translog_read_record(m, v31, int32(0), v35, v29)
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				return int32(0)
			} else {
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
				if v36 == v38 {
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396528, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v49
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
					F_tprint(m, v52, int32(8937846), v8)
					mBase = m.M
					v55 = m.ExcPending
					if v55 != 0 {
						return int32(0)
					} else {
						v57 = int32(0)
						m.G0 = v8 + int32(16)
						return v57
					}
				} else {
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
					F_eprint(m, v42, int32(8661303), int32(0))
					mBase = m.M
					v46 = m.ExcPending
					if v46 != 0 {
						return int32(0)
					} else {
						v57 = int32(1)
						m.G0 = v8 + int32(16)
						return v57
					}
				}
			}
		} else {
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
			F_eprint(m, v42, int32(8661303), int32(0))
			mBase = m.M
			v46 = m.ExcPending
			if v46 != 0 {
				return int32(0)
			} else {
				v57 = int32(1)
				m.G0 = v8 + int32(16)
				return v57
			}
		}
	}
}
func F_exec_REDO_LOGREC_INCOMPLETE_LOG(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int64
	_ = v27
	var v28 int64
	_ = v28
	var v30 int32
	_ = v30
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
	var v42 int32
	_ = v42
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = F_get_MARIA_HA_from_REDO_record(m, l0)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27396500, 0, 1))))
		if v14 != 0 {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
			F_tprint(m, v16, int32(8934488), int32(0))
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return int32(0)
			} else {
				m.G0 = v7 + int32(16)
				return int32(0)
			}
		} else {
			if v9 == int32(0) {
				m.G0 = v7 + int32(16)
				return int32(0)
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
				v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 336, 1))))
				if v24&int32(2) != 0 {
					m.G0 = v7 + int32(16)
					return int32(0)
				} else {
					v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 352, 8)))
					v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
					if v28 < v27 {
						m.G0 = v7 + int32(16)
						return int32(0)
					} else {
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1172, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v30
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
						F_eprint(m, v33, int32(8865235), v7)
						mBase = m.M
						v36 = m.ExcPending
						if v36 != 0 {
							return int32(0)
						} else {
							v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
							F__ma_mark_file_crashed(m, v37)
							mBase = m.M
							v39 = m.ExcPending
							if v39 != 0 {
								return int32(0)
							} else {
								v40 = int32(27396476)
								v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396476, 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396476, 0, 4))) = v42 + int32(1)
								m.G0 = v7 + int32(16)
								return int32(0)
							}
						}
					}
				}
			}
		}
	}
}
func F_exec_REDO_LOGREC_REDO_INDEX_FREE_PAGE(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int64
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int64
	_ = v32
	var v35 int64
	_ = v35
	var v36 int64
	_ = v36
	var v37 int64
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int64
	_ = v43
	var v45 int64
	_ = v45
	var v48 int64
	_ = v48
	var v49 int64
	_ = v49
	var v51 int64
	_ = v51
	var v57 int64
	_ = v57
	var v59 int64
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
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
	var v82 int32
	_ = v82
	var v83 int64
	_ = v83
	var v86 int64
	_ = v86
	var v89 int64
	_ = v89
	var v93 int64
	_ = v93
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int64
	_ = v104
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v138 int64
	_ = v138
	var v140 int32
	_ = v140
	var v143 int64
	_ = v143
	var v145 int32
	_ = v145
	var v148 int64
	_ = v148
	var v150 int32
	_ = v150
	var v153 int64
	_ = v153
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v161 int64
	_ = v161
	var v163 int32
	_ = v163
	var v166 int64
	_ = v166
	var v168 int32
	_ = v168
	var v171 int64
	_ = v171
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v196 int32
	_ = v196
	v2 = int32(0)
	v12 = F_get_MARIA_HA_from_REDO_record(m, l0)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		if v12 == int32(0) {
			v196 = v2
			return v196
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
			v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 336, 1))))
			if v19&int32(2) != 0 {
				v196 = v2
				return v196
			} else {
				v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396600, 0, 8)))
				v24 = m.G0
				v26 = v24 - int32(16)
				m.G0 = v26
				v29 = l0 + int32(22)
				v32 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(26))), 0, 1))))
				v35 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(31))), 0, 1))))
				v36 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))))
				v37 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 5, 4))))
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 336, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 336, 4))) = v39 | int32(433)
				v43 = int64(32)
				v45 = v37 | v35<<(uint(v43)%64)
				v48 = v36 | v32<<(uint(v43)%64)
				v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 352, 8)))
				if v49 <= v23 {
					v51 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1464, 4))))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 264, 8))) = v48 * v51
				} else {
				}
				if v45 != int64(1099511627775) {
					v57 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1464, 4))))
					v59 = v45 * v57
				} else {
					v59 = int64(-1)
				}
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1196, 4)))
				v63 = int32(0)
				v67 = F_pagecache_read(m, v60, v38+int32(1388), v48, v63, v63, int32(1), int32(4), v26)
				mBase = m.M
				v68 = m.ExcPending
				if v68 != 0 {
					return int32(0)
				} else {
					if v67 == int32(0) {
						v71 = m.G1
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+int32(368))), 0, 4)))
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
						v76 = m.G1
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+int32(368))), 0, 4)))
						v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
						F__ma_set_fatal_error(m, v12, v80)
						mBase = m.M
						v82 = m.ExcPending
						if v82 != 0 {
							return int32(0)
						} else {
							v99 = v75
							v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1196, 4)))
							v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
							v104 = int64(0)
							F_pagecache_unlock_by_link(m, v100, v101, int32(6), int32(3), v104, v104, int32(0))
							mBase = m.M
							v183 = v99
							m.G0 = v26 + int32(16)
							v196 = base.B2i32(v183 != int32(0))
							return v196
						}
					} else {
						v83 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 3, 4))))
						v86 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+int32(2))), 0, 1))))
						v89 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 2))))
						v93 = v83 | (v86<<(uint(int64(48))%64) | v89<<(uint(int64(32))%64))
						if v93 < v23 {
							v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1380, 4)))
							v110 = v108 - int32(7)
							if v110 != 0 {
								base.MemoryFill(m, v67+int32(7), int32(0), v110)
							} else {
							}
							v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1380, 4)))
							v119 = int32(255)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+v115-int32(4))), 0, 1))) = uint8(v119)
							v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1380, 4)))
							v123 = int32(1)
							v125 = int32(8)
							v126 = v121 + v125
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+v121-v123)), 0, 1))) = uint8(v126)
							v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1380, 4)))
							v133 = int32(base.Ui32(v126) >> (uint(v125) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+v128-int32(2))), 0, 1))) = uint8(v133)
							v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1380, 4)))
							v138 = int64(base.Ui64(v59) >> (uint(int64(32)) % 64))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+v135)), 3, 1))) = uint8(v138)
							v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1380, 4)))
							v143 = int64(base.Ui64(v59) >> (uint(int64(40)) % 64))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+v140)), 2, 1))) = uint8(v143)
							v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1380, 4)))
							v148 = int64(base.Ui64(v59) >> (uint(int64(48)) % 64))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+v145)), 1, 1))) = uint8(v148)
							v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1380, 4)))
							v153 = int64(base.Ui64(v59) >> (uint(int64(56)) % 64))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+v150)), 0, 1))) = uint8(v153)
							v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1380, 4)))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+v155)), 7, 1))) = uint8(v59)
							v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1380, 4)))
							v161 = int64(base.Ui64(v59) >> (uint(int64(8)) % 64))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+v158)), 6, 1))) = uint8(v161)
							v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1380, 4)))
							v166 = int64(base.Ui64(v59) >> (uint(int64(16)) % 64))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+v163)), 5, 1))) = uint8(v166)
							v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1380, 4)))
							v171 = int64(base.Ui64(v59) >> (uint(int64(24)) % 64))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+v168)), 4, 1))) = uint8(v171)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 1))) = uint8(v123)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4))) = int32(6)
							v179 = F_insert_dynamic(m, v12+int32(512), v26)
							mBase = m.M
							v180 = m.ExcPending
							if v180 != 0 {
								return int32(0)
							} else {
								v183 = v2
								m.G0 = v26 + int32(16)
								v196 = base.B2i32(v183 != int32(0))
								return v196
							}
						} else {
							F_check_skipped_lsn(m, v12, v93, int32(0), v48)
							mBase = m.M
							v97 = m.ExcPending
							if v97 != 0 {
								return int32(0)
							} else {
								v99 = v2
								v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1196, 4)))
								v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
								v104 = int64(0)
								F_pagecache_unlock_by_link(m, v100, v101, int32(6), int32(3), v104, v104, int32(0))
								mBase = m.M
								v183 = v99
								m.G0 = v26 + int32(16)
								v196 = base.B2i32(v183 != int32(0))
								return v196
							}
						}
					}
				}
			}
		}
	}
}
func F_exec_REDO_LOGREC_REDO_INSERT_ROW_HEAD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v45 int64
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v63 int64
	_ = v63
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	v2 = int32(0)
	v6 = F_get_MARIA_HA_from_REDO_record(m, l0)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		if v6 == int32(0) {
			v81 = v2
			return v81
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
			v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 336, 1))))
			if v13&int32(2) != 0 {
				v81 = v2
				return v81
			} else {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(16))), 0, 4)))
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396532, 0, 4)))
				if base.Ui32(v20) < base.Ui32(v18) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396532, 0, 4))) = v18
					v24 = int32(27396528)
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396528, 0, 4)))
					v28 = F_my_realloc(m, v26, v18, int32(80))
					mBase = m.M
					v29 = m.ExcPending
					if v29 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396528, 0, 4))) = v28
						v33 = v28
						if v33 == int32(0) {
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
							F_eprint(m, v38, int32(8660929), int32(0))
							mBase = m.M
							v42 = m.ExcPending
							if v42 != 0 {
								return int32(0)
							} else {
								return int32(1)
							}
						} else {
							v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
							v48 = l0 + int32(16)
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
							v50 = F_translog_read_record(m, v45, int32(0), v49, v33)
							mBase = m.M
							v51 = m.ExcPending
							if v51 != 0 {
								return int32(0)
							} else {
								v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
								if v50 != v52 {
									v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
									F_eprint(m, v55, int32(8661303), int32(0))
									mBase = m.M
									v59 = m.ExcPending
									if v59 != 0 {
										return int32(0)
									} else {
										return int32(1)
									}
								} else {
									v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396600, 0, 8)))
									v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 4)))
									v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396528, 0, 4)))
									v72 = int32(8)
									v76 = F__ma_apply_redo_insert_row_head_or_tail(m, v6, v63, int32(1), base.B2i32(v65 == int32(3)), v69+int32(2), v69+v72, v50-v72)
									mBase = m.M
									v77 = m.ExcPending
									if v77 != 0 {
										return int32(0)
									} else {
										v81 = base.B2i32(v76 != int32(0))
										return v81
									}
								}
							}
						}
					}
				} else {
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396528, 0, 4)))
					v33 = v32
					if v33 == int32(0) {
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
						F_eprint(m, v38, int32(8660929), int32(0))
						mBase = m.M
						v42 = m.ExcPending
						if v42 != 0 {
							return int32(0)
						} else {
							return int32(1)
						}
					} else {
						v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
						v48 = l0 + int32(16)
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
						v50 = F_translog_read_record(m, v45, int32(0), v49, v33)
						mBase = m.M
						v51 = m.ExcPending
						if v51 != 0 {
							return int32(0)
						} else {
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
							if v50 != v52 {
								v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
								F_eprint(m, v55, int32(8661303), int32(0))
								mBase = m.M
								v59 = m.ExcPending
								if v59 != 0 {
									return int32(0)
								} else {
									return int32(1)
								}
							} else {
								v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396600, 0, 8)))
								v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 4)))
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396528, 0, 4)))
								v72 = int32(8)
								v76 = F__ma_apply_redo_insert_row_head_or_tail(m, v6, v63, int32(1), base.B2i32(v65 == int32(3)), v69+int32(2), v69+v72, v50-v72)
								mBase = m.M
								v77 = m.ExcPending
								if v77 != 0 {
									return int32(0)
								} else {
									v81 = base.B2i32(v76 != int32(0))
									return v81
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_exec_REDO_LOGREC_UNDO_KEY_INSERT(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int64
	_ = v30
	var v33 int64
	_ = v33
	var v35 int64
	_ = v35
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int64
	_ = v46
	var v47 int32
	_ = v47
	var v48 int64
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int64
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v124 int32
	_ = v124
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v147, v147__h uint64
	_, _ = v147, v147__h
	var v149, v149__h uint64
	_, _ = v149, v149__h
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v181 int32
	_ = v181
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v235 int32
	_ = v235
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v285 int32
	_ = v285
	var v291 int32
	_ = v291
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v311 int32
	_ = v311
	var v327 int32
	_ = v327
	var v333 int64
	_ = v333
	var v334 int64
	_ = v334
	var v335 int64
	_ = v335
	var v336 int64
	_ = v336
	var v337 int64
	_ = v337
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v350 int64
	_ = v350
	var v353 int64
	_ = v353
	var v357 float32
	_ = v357
	var v358 float32
	_ = v358
	var v361 float32
	_ = v361
	var v363 float64
	_ = v363
	var v364 float64
	_ = v364
	var v367 float64
	_ = v367
	var v369 int64
	_ = v369
	var v370 int64
	_ = v370
	var v371 int64
	_ = v371
	var v372 int64
	_ = v372
	var v373 int64
	_ = v373
	var v376 int64
	_ = v376
	var v377 int64
	_ = v377
	var v381 int64
	_ = v381
	var v382 int64
	_ = v382
	var v385 int64
	_ = v385
	var v389 int32
	_ = v389
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v398 int64
	_ = v398
	var v404 int64
	_ = v404
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v427 int32
	_ = v427
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v435 int32
	_ = v435
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v441 int64
	_ = v441
	var v444 int32
	_ = v444
	var v447 int32
	_ = v447
	var v466 int32
	_ = v466
	v2 = int32(0)
	v20 = m.G0
	v22 = v20 - int32(2576)
	m.G0 = v22
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396480, 0, 4)))
	v26 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 2))))
	v29 = v25 + v26<<(uint(int32(5))%32)
	v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 8)))
	if v30 == int64(0) {
	} else {
		v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 8))) = v33
		v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 8)))
		if v35 != int64(0) {
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 8))) = v33
		}
	}
	v40 = F_get_MARIA_HA_from_UNDO_record(m, l0)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		return int32(0)
	} else {
		if v40 == int32(0) {
			v466 = v2
			m.G0 = v22 + int32(2576)
			return v466
		} else {
			v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
			v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 352, 8)))
			if v46 < v48 {
				v404 = v46
				v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 516, 4)))
				if v421 != 0 {
					v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 512, 4)))
					v427 = v421 << (uint(int32(4)) % 32)
					for {
						v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
						v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 1196, 4)))
						v432 = v427 + v422
						v433 = int32(16)
						v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432-v433)), 0, 4)))
						v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432-int32(12))), 0, 4)))
						v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4)))
						v441 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 80, 8)))
						v444 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432-int32(4))), 0, 1))))
						F_pagecache_unlock_by_link(m, v431, v435, v438, int32(3), v441, v404, v444)
						mBase = m.M
						v447 = v427 - v433
						if v447 != 0 {
							v427 = v447
							continue
						} else {
							break
						}
						break
					}
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 516, 4))) = int32(0)
				v466 = v2
				m.G0 = v22 + int32(2576)
				return v466
			} else {
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 896, 4)))
				v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 29, 1))))
				if v50 != v51+int32(1) {
					v404 = v46
					v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 516, 4)))
					if v421 != 0 {
						v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 512, 4)))
						v427 = v421 << (uint(int32(4)) % 32)
						for {
							v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
							v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 1196, 4)))
							v432 = v427 + v422
							v433 = int32(16)
							v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432-v433)), 0, 4)))
							v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432-int32(12))), 0, 4)))
							v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4)))
							v441 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 80, 8)))
							v444 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432-int32(4))), 0, 1))))
							F_pagecache_unlock_by_link(m, v431, v435, v438, int32(3), v441, v404, v444)
							mBase = m.M
							v447 = v427 - v433
							if v447 != 0 {
								v427 = v447
								continue
							} else {
								break
							}
							break
						}
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 516, 4))) = int32(0)
					v466 = v2
					m.G0 = v22 + int32(2576)
					return v466
				} else {
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 1120, 4)))
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+v51*int32(116))), 72, 4)))
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
					F_tprint(m, v61, int32(8937999), int32(0))
					mBase = m.M
					v65 = m.ExcPending
					if v65 != 0 {
						return int32(0)
					} else {
						v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(16))), 0, 4)))
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396532, 0, 4)))
						if base.Ui32(v70) < base.Ui32(v68) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396532, 0, 4))) = v68
							v74 = int32(27396528)
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396528, 0, 4)))
							v78 = F_my_realloc(m, v76, v68, int32(80))
							mBase = m.M
							v79 = m.ExcPending
							if v79 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396528, 0, 4))) = v78
								v83 = v78
								if v83 != 0 {
									v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
									v88 = l0 + int32(16)
									v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
									v90 = F_translog_read_record(m, v85, int32(0), v89, v83)
									mBase = m.M
									v91 = m.ExcPending
									if v91 != 0 {
										return int32(0)
									} else {
										v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
										if v90 == v92 {
											v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396528, 0, 4)))
											v105 = v103 + int32(10)
											v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 14, 1))))
											if v106&int32(64) == int32(0) {
												v311 = v105
											} else {
												v111 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 16, 2))))
												v112 = v105 + v111
												v113 = int32(16)
												v115 = v22 + v113 + v111
												if base.Ui32(v111) < base.Ui32(v113) {
													v162 = v105
													v163 = v115
													v181 = v111 + v103 - v162
													v187 = (v181 + int32(2)) & int32(7)
													if v187 != 0 {
														v189 = v162
														v190 = v163
														v191 = v187
														for {
															v207 = int32(1)
															v208 = v190 - v207
															v209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 1))) = uint8(v209)
															v212 = v189 + v207
															v214 = v191 - v207
															if v214 != 0 {
																v189 = v212
																v190 = v208
																v191 = v214
																continue
															} else {
																break
															}
															break
														}
														v216 = v212
														v217 = v208
													} else {
														v216 = v162
														v217 = v163
													}
													v235 = v22 + int32(16)
													if base.Ui32(v181+int32(9)) < base.Ui32(int32(7)) {
														v311 = v235
													} else {
														v241 = v216
														v242 = v217 - int32(8)
														for {
															v259 = int32(7)
															v261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v259)), 0, 1))) = uint8(v261)
															v263 = int32(6)
															v265 = int32(1)
															v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v265)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v263)), 0, 1))) = uint8(v267)
															v269 = int32(5)
															v271 = int32(2)
															v273 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v271)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v269)), 0, 1))) = uint8(v273)
															v275 = int32(4)
															v277 = int32(3)
															v279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v277)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v275)), 0, 1))) = uint8(v279)
															v285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v275)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v277)), 0, 1))) = uint8(v285)
															v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v269)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v271)), 0, 1))) = uint8(v291)
															v297 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v263)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v265)), 0, 1))) = uint8(v297)
															v301 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v259)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 1))) = uint8(v301)
															v303 = int32(8)
															v306 = v241 + v303
															if v306 != v112 {
																v241 = v306
																v242 = v242 - v303
																continue
															} else {
																break
															}
															break
														}
														v311 = v235
													}
												} else {
													if base.Ui32(v112) <= base.Ui32(v22+int32(16)) {
														v124 = v111 & int32(65520)
														v130 = v105
														v134 = v22 + v111
														v141 = v124
														for {
															v146 = int32(0)
															v147, v147__h, v149, v149__h = base.Simd_p_fx50(m, v130, v146, v134, 0x0, 0x0)
															v152 = int32(16)
															v157 = v141 - v152
															if v157 != 0 {
																v130 = v130 + v152
																v134 = v134 - v152
																v141 = v157
																continue
															} else {
																break
															}
															break
														}
														if v111 == v124 {
															v311 = v22 + int32(16)
														} else {
															v162 = v105 + v124
															v163 = v115 - v124
															v181 = v111 + v103 - v162
															v187 = (v181 + int32(2)) & int32(7)
															if v187 != 0 {
																v189 = v162
																v190 = v163
																v191 = v187
																for {
																	v207 = int32(1)
																	v208 = v190 - v207
																	v209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 1))) = uint8(v209)
																	v212 = v189 + v207
																	v214 = v191 - v207
																	if v214 != 0 {
																		v189 = v212
																		v190 = v208
																		v191 = v214
																		continue
																	} else {
																		break
																	}
																	break
																}
																v216 = v212
																v217 = v208
															} else {
																v216 = v162
																v217 = v163
															}
															v235 = v22 + int32(16)
															if base.Ui32(v181+int32(9)) < base.Ui32(int32(7)) {
																v311 = v235
															} else {
																v241 = v216
																v242 = v217 - int32(8)
																for {
																	v259 = int32(7)
																	v261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v259)), 0, 1))) = uint8(v261)
																	v263 = int32(6)
																	v265 = int32(1)
																	v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v265)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v263)), 0, 1))) = uint8(v267)
																	v269 = int32(5)
																	v271 = int32(2)
																	v273 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v271)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v269)), 0, 1))) = uint8(v273)
																	v275 = int32(4)
																	v277 = int32(3)
																	v279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v277)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v275)), 0, 1))) = uint8(v279)
																	v285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v275)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v277)), 0, 1))) = uint8(v285)
																	v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v269)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v271)), 0, 1))) = uint8(v291)
																	v297 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v263)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v265)), 0, 1))) = uint8(v297)
																	v301 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v259)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 1))) = uint8(v301)
																	v303 = int32(8)
																	v306 = v241 + v303
																	if v306 != v112 {
																		v241 = v306
																		v242 = v242 - v303
																		continue
																	} else {
																		break
																	}
																	break
																}
																v311 = v235
															}
														}
													} else {
														if base.Ui32(v115) <= base.Ui32(v105) {
															v124 = v111 & int32(65520)
															v130 = v105
															v134 = v22 + v111
															v141 = v124
															for {
																v146 = int32(0)
																v147, v147__h, v149, v149__h = base.Simd_p_fx50(m, v130, v146, v134, 0x0, 0x0)
																v152 = int32(16)
																v157 = v141 - v152
																if v157 != 0 {
																	v130 = v130 + v152
																	v134 = v134 - v152
																	v141 = v157
																	continue
																} else {
																	break
																}
																break
															}
															if v111 == v124 {
																v311 = v22 + int32(16)
															} else {
																v162 = v105 + v124
																v163 = v115 - v124
																v181 = v111 + v103 - v162
																v187 = (v181 + int32(2)) & int32(7)
																if v187 != 0 {
																	v189 = v162
																	v190 = v163
																	v191 = v187
																	for {
																		v207 = int32(1)
																		v208 = v190 - v207
																		v209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 1))) = uint8(v209)
																		v212 = v189 + v207
																		v214 = v191 - v207
																		if v214 != 0 {
																			v189 = v212
																			v190 = v208
																			v191 = v214
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v216 = v212
																	v217 = v208
																} else {
																	v216 = v162
																	v217 = v163
																}
																v235 = v22 + int32(16)
																if base.Ui32(v181+int32(9)) < base.Ui32(int32(7)) {
																	v311 = v235
																} else {
																	v241 = v216
																	v242 = v217 - int32(8)
																	for {
																		v259 = int32(7)
																		v261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v259)), 0, 1))) = uint8(v261)
																		v263 = int32(6)
																		v265 = int32(1)
																		v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v265)), 0, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v263)), 0, 1))) = uint8(v267)
																		v269 = int32(5)
																		v271 = int32(2)
																		v273 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v271)), 0, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v269)), 0, 1))) = uint8(v273)
																		v275 = int32(4)
																		v277 = int32(3)
																		v279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v277)), 0, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v275)), 0, 1))) = uint8(v279)
																		v285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v275)), 0, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v277)), 0, 1))) = uint8(v285)
																		v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v269)), 0, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v271)), 0, 1))) = uint8(v291)
																		v297 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v263)), 0, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v265)), 0, 1))) = uint8(v297)
																		v301 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v259)), 0, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 1))) = uint8(v301)
																		v303 = int32(8)
																		v306 = v241 + v303
																		if v306 != v112 {
																			v241 = v306
																			v242 = v242 - v303
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v311 = v235
																}
															}
														} else {
															v162 = v105
															v163 = v115
															v181 = v111 + v103 - v162
															v187 = (v181 + int32(2)) & int32(7)
															if v187 != 0 {
																v189 = v162
																v190 = v163
																v191 = v187
																for {
																	v207 = int32(1)
																	v208 = v190 - v207
																	v209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 1))) = uint8(v209)
																	v212 = v189 + v207
																	v214 = v191 - v207
																	if v214 != 0 {
																		v189 = v212
																		v190 = v208
																		v191 = v214
																		continue
																	} else {
																		break
																	}
																	break
																}
																v216 = v212
																v217 = v208
															} else {
																v216 = v162
																v217 = v163
															}
															v235 = v22 + int32(16)
															if base.Ui32(v181+int32(9)) < base.Ui32(int32(7)) {
																v311 = v235
															} else {
																v241 = v216
																v242 = v217 - int32(8)
																for {
																	v259 = int32(7)
																	v261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v259)), 0, 1))) = uint8(v261)
																	v263 = int32(6)
																	v265 = int32(1)
																	v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v265)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v263)), 0, 1))) = uint8(v267)
																	v269 = int32(5)
																	v271 = int32(2)
																	v273 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v271)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v269)), 0, 1))) = uint8(v273)
																	v275 = int32(4)
																	v277 = int32(3)
																	v279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v277)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v275)), 0, 1))) = uint8(v279)
																	v285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v275)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v277)), 0, 1))) = uint8(v285)
																	v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v269)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v271)), 0, 1))) = uint8(v291)
																	v297 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v263)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v265)), 0, 1))) = uint8(v297)
																	v301 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v259)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 1))) = uint8(v301)
																	v303 = int32(8)
																	v306 = v241 + v303
																	if v306 != v112 {
																		v241 = v306
																		v242 = v242 - v303
																		continue
																	} else {
																		break
																	}
																	break
																}
																v311 = v235
															}
														}
													}
												}
											}
											v327 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 20, 1))))
											switch v327 - int32(2) {
											case 0:
												v333 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 1))))
												v381 = v333
											case 1:
												v334 = int64(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 2))))
												v372 = v334
												v373 = int64(0)
												if v373 < v372 {
													v376 = v372
												} else {
													v376 = v373
												}
												v377 = v376
												v381 = v377
											case 2:
												v336 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 4))))
												v372 = v336
												v373 = int64(0)
												if v373 < v372 {
													v376 = v372
												} else {
													v376 = v373
												}
												v377 = v376
												v381 = v377
											case 3:
												v357 = float32(0)
												v358 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 4)))
												if base.F32_le(v358, v357) != 0 {
													v361 = v357
												} else {
													v361 = v358
												}
												v381 = base.I64_trunc_sat_f32_u(v361)
											case 4:
												v363 = float64(0)
												v364 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 8)))
												if base.F64_le(v364, v363) != 0 {
													v367 = v363
												} else {
													v367 = v364
												}
												v381 = base.I64_trunc_sat_f64_u(v367)
											default:
												v377 = int64(0)
												v381 = v377
											case 6:
												v335 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 2))))
												v381 = v335
											case 7:
												v337 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 4))))
												v381 = v337
											case 8:
												v369 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 8)))
												v372 = v369
												v373 = int64(0)
												if v373 < v372 {
													v376 = v372
												} else {
													v376 = v373
												}
												v377 = v376
												v381 = v377
											case 9:
												v370 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 8)))
												v381 = v370
											case 10:
												v340 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311+int32(2))), 0, 1))))
												v343 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 2))))
												v344 = int32(8)
												v372 = base.I64_extend_i32_s((v340<<(uint(int32(24))%32) | v343<<(uint(v344)%32)) >> (uint(v344) % 32))
												v373 = int64(0)
												if v373 < v372 {
													v376 = v372
												} else {
													v376 = v373
												}
												v377 = v376
												v381 = v377
											case 11:
												v350 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 2))))
												v353 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311+int32(2))), 0, 1))))
												v381 = v350 | v353<<(uint(int64(16))%64)
											case 12:
												v371 = int64(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 1))))
												v372 = v371
												v373 = int64(0)
												if v373 < v372 {
													v376 = v372
												} else {
													v376 = v373
												}
												v377 = v376
												v381 = v377
											}
											v382 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 216, 8)))
											if base.Ui64(v382) < base.Ui64(v381) {
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 216, 8))) = v381
												v385 = v381
											} else {
												v385 = v382
											}
											v389 = F_longlong10_to_str(m, v385, v22+int32(2544), int32(-10))
											mBase = m.M
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = v22 + int32(2544)
											v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
											F_tprint(m, v394, int32(8935296), v22)
											mBase = m.M
											v397 = m.ExcPending
											if v397 != 0 {
												return int32(0)
											} else {
												v398 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
												v404 = v398
												v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 516, 4)))
												if v421 != 0 {
													v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 512, 4)))
													v427 = v421 << (uint(int32(4)) % 32)
													for {
														v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
														v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 1196, 4)))
														v432 = v427 + v422
														v433 = int32(16)
														v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432-v433)), 0, 4)))
														v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432-int32(12))), 0, 4)))
														v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4)))
														v441 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 80, 8)))
														v444 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432-int32(4))), 0, 1))))
														F_pagecache_unlock_by_link(m, v431, v435, v438, int32(3), v441, v404, v444)
														mBase = m.M
														v447 = v427 - v433
														if v447 != 0 {
															v427 = v447
															continue
														} else {
															break
														}
														break
													}
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 516, 4))) = int32(0)
												v466 = v2
												m.G0 = v22 + int32(2576)
												return v466
											}
										} else {
											v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
											F_eprint(m, v96, int32(8661303), int32(0))
											mBase = m.M
											v100 = m.ExcPending
											if v100 != 0 {
												return int32(0)
											} else {
												v466 = int32(1)
												m.G0 = v22 + int32(2576)
												return v466
											}
										}
									}
								} else {
									v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
									F_eprint(m, v96, int32(8661303), int32(0))
									mBase = m.M
									v100 = m.ExcPending
									if v100 != 0 {
										return int32(0)
									} else {
										v466 = int32(1)
										m.G0 = v22 + int32(2576)
										return v466
									}
								}
							}
						} else {
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396528, 0, 4)))
							v83 = v82
							if v83 != 0 {
								v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
								v88 = l0 + int32(16)
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
								v90 = F_translog_read_record(m, v85, int32(0), v89, v83)
								mBase = m.M
								v91 = m.ExcPending
								if v91 != 0 {
									return int32(0)
								} else {
									v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
									if v90 == v92 {
										v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396528, 0, 4)))
										v105 = v103 + int32(10)
										v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 14, 1))))
										if v106&int32(64) == int32(0) {
											v311 = v105
										} else {
											v111 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 16, 2))))
											v112 = v105 + v111
											v113 = int32(16)
											v115 = v22 + v113 + v111
											if base.Ui32(v111) < base.Ui32(v113) {
												v162 = v105
												v163 = v115
												v181 = v111 + v103 - v162
												v187 = (v181 + int32(2)) & int32(7)
												if v187 != 0 {
													v189 = v162
													v190 = v163
													v191 = v187
													for {
														v207 = int32(1)
														v208 = v190 - v207
														v209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 1))) = uint8(v209)
														v212 = v189 + v207
														v214 = v191 - v207
														if v214 != 0 {
															v189 = v212
															v190 = v208
															v191 = v214
															continue
														} else {
															break
														}
														break
													}
													v216 = v212
													v217 = v208
												} else {
													v216 = v162
													v217 = v163
												}
												v235 = v22 + int32(16)
												if base.Ui32(v181+int32(9)) < base.Ui32(int32(7)) {
													v311 = v235
												} else {
													v241 = v216
													v242 = v217 - int32(8)
													for {
														v259 = int32(7)
														v261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v259)), 0, 1))) = uint8(v261)
														v263 = int32(6)
														v265 = int32(1)
														v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v265)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v263)), 0, 1))) = uint8(v267)
														v269 = int32(5)
														v271 = int32(2)
														v273 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v271)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v269)), 0, 1))) = uint8(v273)
														v275 = int32(4)
														v277 = int32(3)
														v279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v277)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v275)), 0, 1))) = uint8(v279)
														v285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v275)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v277)), 0, 1))) = uint8(v285)
														v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v269)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v271)), 0, 1))) = uint8(v291)
														v297 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v263)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v265)), 0, 1))) = uint8(v297)
														v301 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v259)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 1))) = uint8(v301)
														v303 = int32(8)
														v306 = v241 + v303
														if v306 != v112 {
															v241 = v306
															v242 = v242 - v303
															continue
														} else {
															break
														}
														break
													}
													v311 = v235
												}
											} else {
												if base.Ui32(v112) <= base.Ui32(v22+int32(16)) {
													v124 = v111 & int32(65520)
													v130 = v105
													v134 = v22 + v111
													v141 = v124
													for {
														v146 = int32(0)
														v147, v147__h, v149, v149__h = base.Simd_p_fx50(m, v130, v146, v134, 0x0, 0x0)
														v152 = int32(16)
														v157 = v141 - v152
														if v157 != 0 {
															v130 = v130 + v152
															v134 = v134 - v152
															v141 = v157
															continue
														} else {
															break
														}
														break
													}
													if v111 == v124 {
														v311 = v22 + int32(16)
													} else {
														v162 = v105 + v124
														v163 = v115 - v124
														v181 = v111 + v103 - v162
														v187 = (v181 + int32(2)) & int32(7)
														if v187 != 0 {
															v189 = v162
															v190 = v163
															v191 = v187
															for {
																v207 = int32(1)
																v208 = v190 - v207
																v209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 1))) = uint8(v209)
																v212 = v189 + v207
																v214 = v191 - v207
																if v214 != 0 {
																	v189 = v212
																	v190 = v208
																	v191 = v214
																	continue
																} else {
																	break
																}
																break
															}
															v216 = v212
															v217 = v208
														} else {
															v216 = v162
															v217 = v163
														}
														v235 = v22 + int32(16)
														if base.Ui32(v181+int32(9)) < base.Ui32(int32(7)) {
															v311 = v235
														} else {
															v241 = v216
															v242 = v217 - int32(8)
															for {
																v259 = int32(7)
																v261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v259)), 0, 1))) = uint8(v261)
																v263 = int32(6)
																v265 = int32(1)
																v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v265)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v263)), 0, 1))) = uint8(v267)
																v269 = int32(5)
																v271 = int32(2)
																v273 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v271)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v269)), 0, 1))) = uint8(v273)
																v275 = int32(4)
																v277 = int32(3)
																v279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v277)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v275)), 0, 1))) = uint8(v279)
																v285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v275)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v277)), 0, 1))) = uint8(v285)
																v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v269)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v271)), 0, 1))) = uint8(v291)
																v297 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v263)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v265)), 0, 1))) = uint8(v297)
																v301 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v259)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 1))) = uint8(v301)
																v303 = int32(8)
																v306 = v241 + v303
																if v306 != v112 {
																	v241 = v306
																	v242 = v242 - v303
																	continue
																} else {
																	break
																}
																break
															}
															v311 = v235
														}
													}
												} else {
													if base.Ui32(v115) <= base.Ui32(v105) {
														v124 = v111 & int32(65520)
														v130 = v105
														v134 = v22 + v111
														v141 = v124
														for {
															v146 = int32(0)
															v147, v147__h, v149, v149__h = base.Simd_p_fx50(m, v130, v146, v134, 0x0, 0x0)
															v152 = int32(16)
															v157 = v141 - v152
															if v157 != 0 {
																v130 = v130 + v152
																v134 = v134 - v152
																v141 = v157
																continue
															} else {
																break
															}
															break
														}
														if v111 == v124 {
															v311 = v22 + int32(16)
														} else {
															v162 = v105 + v124
															v163 = v115 - v124
															v181 = v111 + v103 - v162
															v187 = (v181 + int32(2)) & int32(7)
															if v187 != 0 {
																v189 = v162
																v190 = v163
																v191 = v187
																for {
																	v207 = int32(1)
																	v208 = v190 - v207
																	v209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 1))) = uint8(v209)
																	v212 = v189 + v207
																	v214 = v191 - v207
																	if v214 != 0 {
																		v189 = v212
																		v190 = v208
																		v191 = v214
																		continue
																	} else {
																		break
																	}
																	break
																}
																v216 = v212
																v217 = v208
															} else {
																v216 = v162
																v217 = v163
															}
															v235 = v22 + int32(16)
															if base.Ui32(v181+int32(9)) < base.Ui32(int32(7)) {
																v311 = v235
															} else {
																v241 = v216
																v242 = v217 - int32(8)
																for {
																	v259 = int32(7)
																	v261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v259)), 0, 1))) = uint8(v261)
																	v263 = int32(6)
																	v265 = int32(1)
																	v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v265)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v263)), 0, 1))) = uint8(v267)
																	v269 = int32(5)
																	v271 = int32(2)
																	v273 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v271)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v269)), 0, 1))) = uint8(v273)
																	v275 = int32(4)
																	v277 = int32(3)
																	v279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v277)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v275)), 0, 1))) = uint8(v279)
																	v285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v275)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v277)), 0, 1))) = uint8(v285)
																	v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v269)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v271)), 0, 1))) = uint8(v291)
																	v297 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v263)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v265)), 0, 1))) = uint8(v297)
																	v301 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v259)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 1))) = uint8(v301)
																	v303 = int32(8)
																	v306 = v241 + v303
																	if v306 != v112 {
																		v241 = v306
																		v242 = v242 - v303
																		continue
																	} else {
																		break
																	}
																	break
																}
																v311 = v235
															}
														}
													} else {
														v162 = v105
														v163 = v115
														v181 = v111 + v103 - v162
														v187 = (v181 + int32(2)) & int32(7)
														if v187 != 0 {
															v189 = v162
															v190 = v163
															v191 = v187
															for {
																v207 = int32(1)
																v208 = v190 - v207
																v209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 1))) = uint8(v209)
																v212 = v189 + v207
																v214 = v191 - v207
																if v214 != 0 {
																	v189 = v212
																	v190 = v208
																	v191 = v214
																	continue
																} else {
																	break
																}
																break
															}
															v216 = v212
															v217 = v208
														} else {
															v216 = v162
															v217 = v163
														}
														v235 = v22 + int32(16)
														if base.Ui32(v181+int32(9)) < base.Ui32(int32(7)) {
															v311 = v235
														} else {
															v241 = v216
															v242 = v217 - int32(8)
															for {
																v259 = int32(7)
																v261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v259)), 0, 1))) = uint8(v261)
																v263 = int32(6)
																v265 = int32(1)
																v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v265)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v263)), 0, 1))) = uint8(v267)
																v269 = int32(5)
																v271 = int32(2)
																v273 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v271)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v269)), 0, 1))) = uint8(v273)
																v275 = int32(4)
																v277 = int32(3)
																v279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v277)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v275)), 0, 1))) = uint8(v279)
																v285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v275)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v277)), 0, 1))) = uint8(v285)
																v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v269)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v271)), 0, 1))) = uint8(v291)
																v297 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v263)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v265)), 0, 1))) = uint8(v297)
																v301 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v259)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 1))) = uint8(v301)
																v303 = int32(8)
																v306 = v241 + v303
																if v306 != v112 {
																	v241 = v306
																	v242 = v242 - v303
																	continue
																} else {
																	break
																}
																break
															}
															v311 = v235
														}
													}
												}
											}
										}
										v327 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 20, 1))))
										switch v327 - int32(2) {
										case 0:
											v333 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 1))))
											v381 = v333
										case 1:
											v334 = int64(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 2))))
											v372 = v334
											v373 = int64(0)
											if v373 < v372 {
												v376 = v372
											} else {
												v376 = v373
											}
											v377 = v376
											v381 = v377
										case 2:
											v336 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 4))))
											v372 = v336
											v373 = int64(0)
											if v373 < v372 {
												v376 = v372
											} else {
												v376 = v373
											}
											v377 = v376
											v381 = v377
										case 3:
											v357 = float32(0)
											v358 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 4)))
											if base.F32_le(v358, v357) != 0 {
												v361 = v357
											} else {
												v361 = v358
											}
											v381 = base.I64_trunc_sat_f32_u(v361)
										case 4:
											v363 = float64(0)
											v364 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 8)))
											if base.F64_le(v364, v363) != 0 {
												v367 = v363
											} else {
												v367 = v364
											}
											v381 = base.I64_trunc_sat_f64_u(v367)
										default:
											v377 = int64(0)
											v381 = v377
										case 6:
											v335 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 2))))
											v381 = v335
										case 7:
											v337 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 4))))
											v381 = v337
										case 8:
											v369 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 8)))
											v372 = v369
											v373 = int64(0)
											if v373 < v372 {
												v376 = v372
											} else {
												v376 = v373
											}
											v377 = v376
											v381 = v377
										case 9:
											v370 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 8)))
											v381 = v370
										case 10:
											v340 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311+int32(2))), 0, 1))))
											v343 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 2))))
											v344 = int32(8)
											v372 = base.I64_extend_i32_s((v340<<(uint(int32(24))%32) | v343<<(uint(v344)%32)) >> (uint(v344) % 32))
											v373 = int64(0)
											if v373 < v372 {
												v376 = v372
											} else {
												v376 = v373
											}
											v377 = v376
											v381 = v377
										case 11:
											v350 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 2))))
											v353 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311+int32(2))), 0, 1))))
											v381 = v350 | v353<<(uint(int64(16))%64)
										case 12:
											v371 = int64(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 1))))
											v372 = v371
											v373 = int64(0)
											if v373 < v372 {
												v376 = v372
											} else {
												v376 = v373
											}
											v377 = v376
											v381 = v377
										}
										v382 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 216, 8)))
										if base.Ui64(v382) < base.Ui64(v381) {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 216, 8))) = v381
											v385 = v381
										} else {
											v385 = v382
										}
										v389 = F_longlong10_to_str(m, v385, v22+int32(2544), int32(-10))
										mBase = m.M
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = v22 + int32(2544)
										v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
										F_tprint(m, v394, int32(8935296), v22)
										mBase = m.M
										v397 = m.ExcPending
										if v397 != 0 {
											return int32(0)
										} else {
											v398 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
											v404 = v398
											v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 516, 4)))
											if v421 != 0 {
												v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 512, 4)))
												v427 = v421 << (uint(int32(4)) % 32)
												for {
													v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
													v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 1196, 4)))
													v432 = v427 + v422
													v433 = int32(16)
													v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432-v433)), 0, 4)))
													v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432-int32(12))), 0, 4)))
													v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4)))
													v441 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 80, 8)))
													v444 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432-int32(4))), 0, 1))))
													F_pagecache_unlock_by_link(m, v431, v435, v438, int32(3), v441, v404, v444)
													mBase = m.M
													v447 = v427 - v433
													if v447 != 0 {
														v427 = v447
														continue
													} else {
														break
													}
													break
												}
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 516, 4))) = int32(0)
											v466 = v2
											m.G0 = v22 + int32(2576)
											return v466
										}
									} else {
										v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
										F_eprint(m, v96, int32(8661303), int32(0))
										mBase = m.M
										v100 = m.ExcPending
										if v100 != 0 {
											return int32(0)
										} else {
											v466 = int32(1)
											m.G0 = v22 + int32(2576)
											return v466
										}
									}
								}
							} else {
								v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
								F_eprint(m, v96, int32(8661303), int32(0))
								mBase = m.M
								v100 = m.ExcPending
								if v100 != 0 {
									return int32(0)
								} else {
									v466 = int32(1)
									m.G0 = v22 + int32(2576)
									return v466
								}
							}
						}
					}
				}
			}
		}
	}
}
