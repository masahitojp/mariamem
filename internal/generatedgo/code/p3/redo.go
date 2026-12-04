package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_exec_REDO_LOGREC_REDO_FREE_HEAD_OR_TAIL(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int64
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v34 int64
	_ = v34
	var v37 int64
	_ = v37
	var v40 int64
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int64
	_ = v53
	var v57 int64
	_ = v57
	var v60 int64
	_ = v60
	var v63 int64
	_ = v63
	var v67 int64
	_ = v67
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int64
	_ = v76
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v116 int32
	_ = v116
	v2 = int32(0)
	v8 = F_get_MARIA_HA_from_REDO_record(m, l0)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		if v8 == int32(0) {
			v116 = v2
			return v116
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
			v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 336, 1))))
			if v15&int32(2) != 0 {
				v116 = v2
				return v116
			} else {
				v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396600, 0, 8)))
				v20 = m.G0
				v22 = v20 - int32(16)
				m.G0 = v22
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 336, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 336, 4))) = v25 | int32(385)
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1196, 4)))
				v34 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(22))), 0, 4))))
				v37 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(26))), 0, 1))))
				v40 = v34 | v37<<(uint(int64(32))%64)
				v41 = int32(0)
				v45 = F_pagecache_read(m, v29, v8+int32(768), v40, v41, v41, int32(1), int32(4), v22)
				mBase = m.M
				v46 = m.ExcPending
				if v46 != 0 {
					return int32(0)
				} else {
					if v45 == int32(0) {
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1196, 4)))
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
						v53 = int64(0)
						F_pagecache_unlock_by_link(m, v49, v50, int32(6), int32(3), v53, v53, int32(0))
						mBase = m.M
						F__ma_mark_file_crashed(m, v24)
						mBase = m.M
						v104 = m.ExcPending
						if v104 != 0 {
							return int32(0)
						} else {
							v109 = int32(1)
							m.G0 = v22 + int32(16)
							v116 = base.B2i32(v109 != int32(0))
							return v116
						}
					} else {
						v57 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 3, 4))))
						v60 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(2))), 0, 1))))
						v63 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 2))))
						v67 = v57 | (v60<<(uint(int64(48))%64) | v63<<(uint(int64(32))%64))
						if v19 <= v67 {
							F_check_skipped_lsn(m, v8, v67, int32(1), v40)
							mBase = m.M
							v71 = m.ExcPending
							if v71 != 0 {
								return int32(0)
							} else {
								v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1196, 4)))
								v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
								v76 = int64(0)
								F_pagecache_unlock_by_link(m, v72, v73, int32(6), int32(3), v76, v76, int32(0))
								mBase = m.M
								v91 = v24 + int32(1920)
								v92 = F___pthread_mutex_lock(m, v91)
								mBase = m.M
								v96 = F__ma_bitmap_reset_full_page_bits(m, v8, v24+int32(1824), v40, int32(1))
								mBase = m.M
								v97 = m.ExcPending
								if v97 != 0 {
									return int32(0)
								} else {
									v98 = F___pthread_mutex_unlock(m, v91)
									mBase = m.M
									if v96 != 0 {
										F__ma_mark_file_crashed(m, v24)
										mBase = m.M
										v104 = m.ExcPending
										if v104 != 0 {
											return int32(0)
										} else {
											v109 = int32(1)
											m.G0 = v22 + int32(16)
											v116 = base.B2i32(v109 != int32(0))
											return v116
										}
									} else {
										v109 = int32(0)
										m.G0 = v22 + int32(16)
										v116 = base.B2i32(v109 != int32(0))
										return v116
									}
								}
							}
						} else {
							v80 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 7, 1))) = uint8(v80)
							v82 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 1))) = uint8(v82)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4))) = int32(6)
							v88 = F_insert_dynamic(m, v8+int32(512), v22)
							mBase = m.M
							v89 = m.ExcPending
							if v89 != 0 {
								return int32(0)
							} else {
								v91 = v24 + int32(1920)
								v92 = F___pthread_mutex_lock(m, v91)
								mBase = m.M
								v96 = F__ma_bitmap_reset_full_page_bits(m, v8, v24+int32(1824), v40, int32(1))
								mBase = m.M
								v97 = m.ExcPending
								if v97 != 0 {
									return int32(0)
								} else {
									v98 = F___pthread_mutex_unlock(m, v91)
									mBase = m.M
									if v96 != 0 {
										F__ma_mark_file_crashed(m, v24)
										mBase = m.M
										v104 = m.ExcPending
										if v104 != 0 {
											return int32(0)
										} else {
											v109 = int32(1)
											m.G0 = v22 + int32(16)
											v116 = base.B2i32(v109 != int32(0))
											return v116
										}
									} else {
										v109 = int32(0)
										m.G0 = v22 + int32(16)
										v116 = base.B2i32(v109 != int32(0))
										return v116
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
func F_exec_REDO_LOGREC_REDO_INSERT_ROW_TAIL(m *base.Module, l0 int32) int32 {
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
	var v35 int64
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v55 int64
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	v2 = int32(0)
	v6 = F_get_MARIA_HA_from_REDO_record(m, l0)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		if v6 == int32(0) {
			v73 = v2
			return v73
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
			v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 336, 1))))
			if v13&int32(2) != 0 {
				v73 = v2
				return v73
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
						if v33 != 0 {
							v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
							v38 = l0 + int32(16)
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
							v40 = F_translog_read_record(m, v35, int32(0), v39, v33)
							mBase = m.M
							v41 = m.ExcPending
							if v41 != 0 {
								return int32(0)
							} else {
								v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
								if v40 == v42 {
									v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396600, 0, 8)))
									v56 = int32(2)
									v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 4)))
									v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396528, 0, 4)))
									v64 = int32(8)
									v68 = F__ma_apply_redo_insert_row_head_or_tail(m, v6, v55, v56, base.B2i32(v57 == int32(4)), v61+v56, v61+v64, v40-v64)
									mBase = m.M
									v69 = m.ExcPending
									if v69 != 0 {
										return int32(0)
									} else {
										v73 = base.B2i32(v68 != int32(0))
										return v73
									}
								} else {
									v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
									F_eprint(m, v47, int32(8661303), int32(0))
									mBase = m.M
									v51 = m.ExcPending
									if v51 != 0 {
										return int32(0)
									} else {
										return int32(1)
									}
								}
							}
						} else {
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
							F_eprint(m, v47, int32(8661303), int32(0))
							mBase = m.M
							v51 = m.ExcPending
							if v51 != 0 {
								return int32(0)
							} else {
								return int32(1)
							}
						}
					}
				} else {
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396528, 0, 4)))
					v33 = v32
					if v33 != 0 {
						v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
						v38 = l0 + int32(16)
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						v40 = F_translog_read_record(m, v35, int32(0), v39, v33)
						mBase = m.M
						v41 = m.ExcPending
						if v41 != 0 {
							return int32(0)
						} else {
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
							if v40 == v42 {
								v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396600, 0, 8)))
								v56 = int32(2)
								v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 4)))
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396528, 0, 4)))
								v64 = int32(8)
								v68 = F__ma_apply_redo_insert_row_head_or_tail(m, v6, v55, v56, base.B2i32(v57 == int32(4)), v61+v56, v61+v64, v40-v64)
								mBase = m.M
								v69 = m.ExcPending
								if v69 != 0 {
									return int32(0)
								} else {
									v73 = base.B2i32(v68 != int32(0))
									return v73
								}
							} else {
								v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
								F_eprint(m, v47, int32(8661303), int32(0))
								mBase = m.M
								v51 = m.ExcPending
								if v51 != 0 {
									return int32(0)
								} else {
									return int32(1)
								}
							}
						}
					} else {
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
						F_eprint(m, v47, int32(8661303), int32(0))
						mBase = m.M
						v51 = m.ExcPending
						if v51 != 0 {
							return int32(0)
						} else {
							return int32(1)
						}
					}
				}
			}
		}
	}
}
func F_exec_REDO_LOGREC_REDO_PURGE_ROW_TAIL(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int64
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	v2 = int32(0)
	v4 = F_get_MARIA_HA_from_REDO_record(m, l0)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		if v4 == int32(0) {
			v23 = v2
			return v23
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
			v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 336, 1))))
			if v11&int32(2) != 0 {
				v23 = v2
				return v23
			} else {
				v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396600, 0, 8)))
				v19 = F__ma_apply_redo_purge_row_head_or_tail(m, v4, v15, int32(2), l0+int32(22))
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					return int32(0)
				} else {
					v23 = base.B2i32(v19 != int32(0))
					return v23
				}
			}
		}
	}
}
func F_exec_REDO_LOGREC_UNDO_KEY_DELETE_WITH_ROOT(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int64
	_ = v16
	var v19 int64
	_ = v19
	var v21 int64
	_ = v21
	var v26 int64
	_ = v26
	var v27 int32
	_ = v27
	var v28 int64
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int64
	_ = v36
	var v39 int64
	_ = v39
	var v42 int64
	_ = v42
	var v45 int64
	_ = v45
	var v47 int64
	_ = v47
	var v49 int64
	_ = v49
	var v52 int64
	_ = v52
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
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
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int64
	_ = v76
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	v6 = F_get_MARIA_HA_from_UNDO_record(m, l0)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396480, 0, 4)))
		v12 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 2))))
		v15 = v11 + v12<<(uint(int32(5))%32)
		v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 8)))
		if v16 == int64(0) {
		} else {
			v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 8))) = v19
			v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 8)))
			if v21 != int64(0) {
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 8))) = v19
			}
		}
		if v6 != 0 {
			v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
			v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 352, 8)))
			if v28 <= v26 {
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 260, 4)))
				v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 29, 1))))
				v36 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 30, 4))))
				v39 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(34))), 0, 1))))
				v42 = v36 | v39<<(uint(int64(32))%64)
				if v42 != int64(1099511627775) {
					v45 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1464, 4))))
					v47 = v42 * v45
				} else {
					v47 = int64(-1)
				}
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+v32<<(uint(int32(3))%32))), 0, 8))) = v47
				v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
				v52 = v49
			} else {
				v52 = v26
			}
			v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 516, 4)))
			if v56 != 0 {
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 512, 4)))
				v62 = v56 << (uint(int32(4)) % 32)
				for {
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 1196, 4)))
					v67 = v62 + v57
					v68 = int32(16)
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67-v68)), 0, 4)))
					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67-int32(12))), 0, 4)))
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
					v76 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 80, 8)))
					v79 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67-int32(4))), 0, 1))))
					F_pagecache_unlock_by_link(m, v66, v70, v73, int32(3), v76, v52, v79)
					mBase = m.M
					v82 = v62 - v68
					if v82 != 0 {
						v62 = v82
						continue
					} else {
						break
					}
					break
				}
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 516, 4))) = int32(0)
		} else {
		}
		return int32(0)
	}
}
func F_exec_REDO_LOGREC_UNDO_ROW_DELETE(m *base.Module, l0 int32) int32 {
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
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int64
	_ = v21
	var v24 int64
	_ = v24
	var v26 int64
	_ = v26
	var v33 int64
	_ = v33
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int64
	_ = v43
	var v47 int32
	_ = v47
	var v48 int64
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v65 int64
	_ = v65
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int64
	_ = v73
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v97 int64
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = F_get_MARIA_HA_from_UNDO_record(m, l0)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396480, 0, 4)))
		v17 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 2))))
		v20 = v16 + v17<<(uint(int32(5))%32)
		v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 8)))
		if v21 == int64(0) {
		} else {
			v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 8))) = v24
			v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 8)))
			if v26 != int64(0) {
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 8))) = v24
			}
		}
		if v11 == int32(0) {
			v118 = int32(0)
			m.G0 = v9 + int32(16)
			return v118
		} else {
			v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
			v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 352, 8)))
			if v35 <= v33 {
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
				F_tprint(m, v38, int32(8937999), int32(0))
				mBase = m.M
				v42 = m.ExcPending
				if v42 != 0 {
					return int32(0)
				} else {
					v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 24, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 24, 8))) = v43 - int64(1)
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1288, 4)))
					if v47 != 0 {
						v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
						v53 = F_translog_read_record(m, v48, int32(19), int32(4), v9+int32(12))
						mBase = m.M
						v54 = m.ExcPending
						if v54 != 0 {
							return int32(0)
						} else {
							if v53 != int32(4) {
								v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
								F_eprint(m, v112, int32(8661303), int32(0))
								mBase = m.M
								v116 = m.ExcPending
								if v116 != 0 {
									return int32(0)
								} else {
									v118 = int32(1)
									m.G0 = v9 + int32(16)
									return v118
								}
							} else {
								v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 4)))
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 4))) = v57 + v58
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 336, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 336, 4))) = v61 | int32(457)
								v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 24, 8)))
								*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = uint32(v65)
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
								F_tprint(m, v69, int32(8932617), v9)
								mBase = m.M
								v72 = m.ExcPending
								if v72 != 0 {
									return int32(0)
								} else {
									v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
									v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 516, 4)))
									if v77 != 0 {
										v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 512, 4)))
										v83 = v77 << (uint(int32(4)) % 32)
										for {
											v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
											v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 1196, 4)))
											v88 = v83 + v78
											v89 = int32(16)
											v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88-v89)), 0, 4)))
											v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88-int32(12))), 0, 4)))
											v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
											v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 80, 8)))
											v100 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88-int32(4))), 0, 1))))
											F_pagecache_unlock_by_link(m, v87, v91, v94, int32(3), v97, v73, v100)
											mBase = m.M
											v103 = v83 - v89
											if v103 != 0 {
												v83 = v103
												continue
											} else {
												break
											}
											break
										}
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 516, 4))) = int32(0)
									v118 = int32(0)
									m.G0 = v9 + int32(16)
									return v118
								}
							}
						}
					} else {
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 336, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 336, 4))) = v61 | int32(457)
						v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 24, 8)))
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = uint32(v65)
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
						F_tprint(m, v69, int32(8932617), v9)
						mBase = m.M
						v72 = m.ExcPending
						if v72 != 0 {
							return int32(0)
						} else {
							v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 516, 4)))
							if v77 != 0 {
								v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 512, 4)))
								v83 = v77 << (uint(int32(4)) % 32)
								for {
									v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
									v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 1196, 4)))
									v88 = v83 + v78
									v89 = int32(16)
									v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88-v89)), 0, 4)))
									v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88-int32(12))), 0, 4)))
									v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
									v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 80, 8)))
									v100 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88-int32(4))), 0, 1))))
									F_pagecache_unlock_by_link(m, v87, v91, v94, int32(3), v97, v73, v100)
									mBase = m.M
									v103 = v83 - v89
									if v103 != 0 {
										v83 = v103
										continue
									} else {
										break
									}
									break
								}
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 516, 4))) = int32(0)
							v118 = int32(0)
							m.G0 = v9 + int32(16)
							return v118
						}
					}
				}
			} else {
				v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 24, 8)))
				*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = uint32(v65)
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
				F_tprint(m, v69, int32(8932617), v9)
				mBase = m.M
				v72 = m.ExcPending
				if v72 != 0 {
					return int32(0)
				} else {
					v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 516, 4)))
					if v77 != 0 {
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 512, 4)))
						v83 = v77 << (uint(int32(4)) % 32)
						for {
							v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
							v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 1196, 4)))
							v88 = v83 + v78
							v89 = int32(16)
							v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88-v89)), 0, 4)))
							v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88-int32(12))), 0, 4)))
							v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
							v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 80, 8)))
							v100 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88-int32(4))), 0, 1))))
							F_pagecache_unlock_by_link(m, v87, v91, v94, int32(3), v97, v73, v100)
							mBase = m.M
							v103 = v83 - v89
							if v103 != 0 {
								v83 = v103
								continue
							} else {
								break
							}
							break
						}
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 516, 4))) = int32(0)
					v118 = int32(0)
					m.G0 = v9 + int32(16)
					return v118
				}
			}
		}
	}
}
func F_exec_REDO_LOGREC_UNDO_ROW_INSERT(m *base.Module, l0 int32) int32 {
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
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int64
	_ = v21
	var v24 int64
	_ = v24
	var v26 int64
	_ = v26
	var v33 int32
	_ = v33
	var v34 int64
	_ = v34
	var v35 int64
	_ = v35
	var v39 int64
	_ = v39
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v48 int64
	_ = v48
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int64
	_ = v74
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int64
	_ = v82
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int64
	_ = v106
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	v11 = F_get_MARIA_HA_from_UNDO_record(m, l0)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396480, 0, 4)))
		v17 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 2))))
		v20 = v16 + v17<<(uint(int32(5))%32)
		v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 8)))
		if v21 == int64(0) {
		} else {
			v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 8))) = v24
			v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 8)))
			if v26 != int64(0) {
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 8))) = v24
			}
		}
		if v11 == int32(0) {
			v127 = int32(0)
			m.G0 = v9 + int32(32)
			return v127
		} else {
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
			v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 352, 8)))
			v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
			if v34 <= v35 {
				*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = uint32(v34)
				v39 = int64(base.Ui64(v34) >> (uint(int64(32)) % 64))
				*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = uint32(v39)
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
				F_tprint(m, v42, int32(8933206), v9+int32(16))
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					return int32(0)
				} else {
					v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 24, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 24, 8))) = v48 + int64(1)
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 1288, 4)))
					if v52 != 0 {
						v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
						v58 = F_translog_read_record(m, v53, int32(15), int32(4), v9+int32(28))
						mBase = m.M
						v59 = m.ExcPending
						if v59 != 0 {
							return int32(0)
						} else {
							if v58 != int32(4) {
								v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
								F_eprint(m, v121, int32(8661303), int32(0))
								mBase = m.M
								v125 = m.ExcPending
								if v125 != 0 {
									return int32(0)
								} else {
									v127 = int32(1)
									m.G0 = v9 + int32(32)
									return v127
								}
							} else {
								v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 72, 4)))
								v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 72, 4))) = v62 + v63
								v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 336, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 336, 4))) = v67 | int32(393)
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
								v73 = v71
								v74 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 24, 8)))
								*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = uint32(v74)
								v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
								F_tprint(m, v78, int32(8932617), v9)
								mBase = m.M
								v81 = m.ExcPending
								if v81 != 0 {
									return int32(0)
								} else {
									v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
									v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 516, 4)))
									if v86 != 0 {
										v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 512, 4)))
										v92 = v86 << (uint(int32(4)) % 32)
										for {
											v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
											v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 1196, 4)))
											v97 = v92 + v87
											v98 = int32(16)
											v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97-v98)), 0, 4)))
											v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97-int32(12))), 0, 4)))
											v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
											v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 80, 8)))
											v109 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97-int32(4))), 0, 1))))
											F_pagecache_unlock_by_link(m, v96, v100, v103, int32(3), v106, v82, v109)
											mBase = m.M
											v112 = v92 - v98
											if v112 != 0 {
												v92 = v112
												continue
											} else {
												break
											}
											break
										}
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 516, 4))) = int32(0)
									v127 = int32(0)
									m.G0 = v9 + int32(32)
									return v127
								}
							}
						}
					} else {
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 336, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 336, 4))) = v67 | int32(393)
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
						v73 = v71
						v74 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 24, 8)))
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = uint32(v74)
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
						F_tprint(m, v78, int32(8932617), v9)
						mBase = m.M
						v81 = m.ExcPending
						if v81 != 0 {
							return int32(0)
						} else {
							v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
							v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 516, 4)))
							if v86 != 0 {
								v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 512, 4)))
								v92 = v86 << (uint(int32(4)) % 32)
								for {
									v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
									v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 1196, 4)))
									v97 = v92 + v87
									v98 = int32(16)
									v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97-v98)), 0, 4)))
									v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97-int32(12))), 0, 4)))
									v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
									v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 80, 8)))
									v109 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97-int32(4))), 0, 1))))
									F_pagecache_unlock_by_link(m, v96, v100, v103, int32(3), v106, v82, v109)
									mBase = m.M
									v112 = v92 - v98
									if v112 != 0 {
										v92 = v112
										continue
									} else {
										break
									}
									break
								}
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 516, 4))) = int32(0)
							v127 = int32(0)
							m.G0 = v9 + int32(32)
							return v127
						}
					}
				}
			} else {
				v73 = v33
				v74 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 24, 8)))
				*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = uint32(v74)
				v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
				F_tprint(m, v78, int32(8932617), v9)
				mBase = m.M
				v81 = m.ExcPending
				if v81 != 0 {
					return int32(0)
				} else {
					v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
					v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 516, 4)))
					if v86 != 0 {
						v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 512, 4)))
						v92 = v86 << (uint(int32(4)) % 32)
						for {
							v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
							v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 1196, 4)))
							v97 = v92 + v87
							v98 = int32(16)
							v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97-v98)), 0, 4)))
							v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97-int32(12))), 0, 4)))
							v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
							v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 80, 8)))
							v109 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97-int32(4))), 0, 1))))
							F_pagecache_unlock_by_link(m, v96, v100, v103, int32(3), v106, v82, v109)
							mBase = m.M
							v112 = v92 - v98
							if v112 != 0 {
								v92 = v112
								continue
							} else {
								break
							}
							break
						}
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 516, 4))) = int32(0)
					v127 = int32(0)
					m.G0 = v9 + int32(32)
					return v127
				}
			}
		}
	}
}
