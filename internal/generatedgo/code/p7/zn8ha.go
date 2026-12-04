package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN8ha_maria12rename_tableEPKcS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	v4 = m.G1
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(372))), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 64, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 68, 4)))
	v10 = F_maria_rename(m, l1, l2)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		return v10
	}
}
func F__ZN8ha_maria13external_lockEP3THDi(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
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
	var v29 int32
	_ = v29
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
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
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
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
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v157 int32
	_ = v157
	v4 = int32(0)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 592, 4))) = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 992, 1))))
	if v13 == v4 {
		v120 = v4
		v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
		v124 = int32(2)
		if l2 == v124 {
			v128 = v124
		} else {
			v128 = int32(-1)
		}
		v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
		v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 552, 4)))
		if v131 != 0 {
			v132 = v128
		} else {
			v132 = l2
		}
		v133 = F_maria_lock_database(m, v123, v132)
		mBase = m.M
		v134 = m.ExcPending
		if v134 != 0 {
			return int32(0)
		} else {
			v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
			v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
			v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 992, 1))))
			if v137 == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 16, 4))) = v136 + int32(24)
			} else {
			}
			if v133 != 0 {
				v143 = v133
			} else {
				v143 = v120
			}
			v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			if v144 != 0 {
				v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 32, 4)))
				if v145 != 0 {
					v148 = v145
				} else {
					v147 = F__current_thd(m)
					mBase = m.M
					v148 = v147
				}
			} else {
				v147 = F__current_thd(m)
				mBase = m.M
				v148 = v147
			}
			v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
			v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 7396, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 92, 4))) = v150 + int32(108)
			v157 = v143
			return v157
		}
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
		if l2 != int32(2) {
			if v16 != 0 {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4))) = v19 + int32(1)
			} else {
			}
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
			v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 36, 1))))
			if v24 == int32(0) {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
				v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1543, 1))))
				if v29 == int32(0) {
					v47 = int32(0)
					v48 = v27
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 1120, 1))) = uint8(v47)
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
					v51 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 1120, 1))) = uint8(v51)
					v120 = v4
					v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
					v124 = int32(2)
					if l2 == v124 {
						v128 = v124
					} else {
						v128 = int32(-1)
					}
					v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
					v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 552, 4)))
					if v131 != 0 {
						v132 = v128
					} else {
						v132 = l2
					}
					v133 = F_maria_lock_database(m, v123, v132)
					mBase = m.M
					v134 = m.ExcPending
					if v134 != 0 {
						return int32(0)
					} else {
						v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
						v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
						v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 992, 1))))
						if v137 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 16, 4))) = v136 + int32(24)
						} else {
						}
						if v133 != 0 {
							v143 = v133
						} else {
							v143 = v120
						}
						v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						if v144 != 0 {
							v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 32, 4)))
							if v145 != 0 {
								v148 = v145
							} else {
								v147 = F__current_thd(m)
								mBase = m.M
								v148 = v147
							}
						} else {
							v147 = F__current_thd(m)
							mBase = m.M
							v148 = v147
						}
						v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
						v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 7396, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 92, 4))) = v150 + int32(108)
						v157 = v143
						return v157
					}
				} else {
					F__ma_tmp_disable_logging_for_table(m, v27, int32(1))
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						v45 = int32(0)
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
						v47 = v45
						v48 = v46
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 1120, 1))) = uint8(v47)
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
						v51 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 1120, 1))) = uint8(v51)
						v120 = v4
						v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
						v124 = int32(2)
						if l2 == v124 {
							v128 = v124
						} else {
							v128 = int32(-1)
						}
						v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
						v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 552, 4)))
						if v131 != 0 {
							v132 = v128
						} else {
							v132 = l2
						}
						v133 = F_maria_lock_database(m, v123, v132)
						mBase = m.M
						v134 = m.ExcPending
						if v134 != 0 {
							return int32(0)
						} else {
							v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
							v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
							v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 992, 1))))
							if v137 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 16, 4))) = v136 + int32(24)
							} else {
							}
							if v133 != 0 {
								v143 = v133
							} else {
								v143 = v120
							}
							v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							if v144 != 0 {
								v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 32, 4)))
								if v145 != 0 {
									v148 = v145
								} else {
									v147 = F__current_thd(m)
									mBase = m.M
									v148 = v147
								}
							} else {
								v147 = F__current_thd(m)
								mBase = m.M
								v148 = v147
							}
							v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
							v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 7396, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 92, 4))) = v150 + int32(108)
							v157 = v143
							return v157
						}
					}
				}
			} else {
				v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1906, 1))))
				v45 = base.B2i32(v39&int32(24) == int32(0))
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
				v47 = v45
				v48 = v46
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 1120, 1))) = uint8(v47)
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
				v51 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 1120, 1))) = uint8(v51)
				v120 = v4
				v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
				v124 = int32(2)
				if l2 == v124 {
					v128 = v124
				} else {
					v128 = int32(-1)
				}
				v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
				v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 552, 4)))
				if v131 != 0 {
					v132 = v128
				} else {
					v132 = l2
				}
				v133 = F_maria_lock_database(m, v123, v132)
				mBase = m.M
				v134 = m.ExcPending
				if v134 != 0 {
					return int32(0)
				} else {
					v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
					v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
					v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 992, 1))))
					if v137 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 16, 4))) = v136 + int32(24)
					} else {
					}
					if v133 != 0 {
						v143 = v133
					} else {
						v143 = v120
					}
					v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					if v144 != 0 {
						v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 32, 4)))
						if v145 != 0 {
							v148 = v145
						} else {
							v147 = F__current_thd(m)
							mBase = m.M
							v148 = v147
						}
					} else {
						v147 = F__current_thd(m)
						mBase = m.M
						v148 = v147
					}
					v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
					v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 7396, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 92, 4))) = v150 + int32(108)
					v157 = v143
					return v157
				}
			}
		} else {
			if v16 == int32(27396200) {
				v66 = v11
				v68 = v4
			} else {
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396656, 0, 4)))
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v57<<(uint(int32(5))%32))), 7552, 4)))
				v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
				if v61 == int32(0) {
					v66 = v62
					v68 = v4
				} else {
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
					v66 = v62
					v68 = v65
				}
			}
			v69 = int32(1)
			v71 = F__ma_reenable_logging_for_table(m, v66, v69)
			mBase = m.M
			v72 = m.ExcPending
			if v72 != 0 {
				return int32(0)
			} else {
				if v71 != 0 {
					v157 = v69
					return v157
				} else {
					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 12, 4)))
					if v74 != 0 {
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 8, 4)))
						if v75 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 12, 4))) = v74
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 12, 4)))
							v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 8, 4)))
							v80 = v77
							v81 = v78
						} else {
							v80 = v74
							v81 = int32(0)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4))) = v81
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 8, 8))) = int64(0)
					} else {
					}
					v87 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 4, 4))) = v87
					v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
					v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 16, 4))) = v91 + int32(24)
					if v68 == v87 {
						v120 = v87
						v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
						v124 = int32(2)
						if l2 == v124 {
							v128 = v124
						} else {
							v128 = int32(-1)
						}
						v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
						v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 552, 4)))
						if v131 != 0 {
							v132 = v128
						} else {
							v132 = l2
						}
						v133 = F_maria_lock_database(m, v123, v132)
						mBase = m.M
						v134 = m.ExcPending
						if v134 != 0 {
							return int32(0)
						} else {
							v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
							v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
							v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 992, 1))))
							if v137 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 16, 4))) = v136 + int32(24)
							} else {
							}
							if v133 != 0 {
								v143 = v133
							} else {
								v143 = v120
							}
							v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							if v144 != 0 {
								v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 32, 4)))
								if v145 != 0 {
									v148 = v145
								} else {
									v147 = F__current_thd(m)
									mBase = m.M
									v148 = v147
								}
							} else {
								v147 = F__current_thd(m)
								mBase = m.M
								v148 = v147
							}
							v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
							v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 7396, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 92, 4))) = v150 + int32(108)
							v157 = v143
							return v157
						}
					} else {
						v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 104, 4)))
						if v97 == int32(0) {
							v120 = v87
							v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
							v124 = int32(2)
							if l2 == v124 {
								v128 = v124
							} else {
								v128 = int32(-1)
							}
							v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
							v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 552, 4)))
							if v131 != 0 {
								v132 = v128
							} else {
								v132 = l2
							}
							v133 = F_maria_lock_database(m, v123, v132)
							mBase = m.M
							v134 = m.ExcPending
							if v134 != 0 {
								return int32(0)
							} else {
								v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
								v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
								v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 992, 1))))
								if v137 == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 16, 4))) = v136 + int32(24)
								} else {
								}
								if v133 != 0 {
									v143 = v133
								} else {
									v143 = v120
								}
								v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								if v144 != 0 {
									v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 32, 4)))
									if v145 != 0 {
										v148 = v145
									} else {
										v147 = F__current_thd(m)
										mBase = m.M
										v148 = v147
									}
								} else {
									v147 = F__current_thd(m)
									mBase = m.M
									v148 = v147
								}
								v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
								v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 7396, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 92, 4))) = v150 + int32(108)
								v157 = v143
								return v157
							}
						} else {
							v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 104, 4)))
							v102 = v100 - int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 104, 4))) = v102
							if v102 != 0 {
								v120 = v87
								v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
								v124 = int32(2)
								if l2 == v124 {
									v128 = v124
								} else {
									v128 = int32(-1)
								}
								v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
								v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 552, 4)))
								if v131 != 0 {
									v132 = v128
								} else {
									v132 = l2
								}
								v133 = F_maria_lock_database(m, v123, v132)
								mBase = m.M
								v134 = m.ExcPending
								if v134 != 0 {
									return int32(0)
								} else {
									v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
									v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
									v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 992, 1))))
									if v137 == int32(0) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 16, 4))) = v136 + int32(24)
									} else {
									}
									if v133 != 0 {
										v143 = v133
									} else {
										v143 = v120
									}
									v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									if v144 != 0 {
										v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 32, 4)))
										if v145 != 0 {
											v148 = v145
										} else {
											v147 = F__current_thd(m)
											mBase = m.M
											v148 = v147
										}
									} else {
										v147 = F__current_thd(m)
										mBase = m.M
										v148 = v147
									}
									v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
									v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 7396, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 92, 4))) = v150 + int32(108)
									v157 = v143
									return v157
								}
							} else {
								v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
								v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 1120, 1))))
								if v105 == int32(0) {
									v120 = v87
									v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
									v124 = int32(2)
									if l2 == v124 {
										v128 = v124
									} else {
										v128 = int32(-1)
									}
									v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
									v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 552, 4)))
									if v131 != 0 {
										v132 = v128
									} else {
										v132 = l2
									}
									v133 = F_maria_lock_database(m, v123, v132)
									mBase = m.M
									v134 = m.ExcPending
									if v134 != 0 {
										return int32(0)
									} else {
										v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
										v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
										v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 992, 1))))
										if v137 == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 16, 4))) = v136 + int32(24)
										} else {
										}
										if v133 != 0 {
											v143 = v133
										} else {
											v143 = v120
										}
										v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										if v144 != 0 {
											v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 32, 4)))
											if v145 != 0 {
												v148 = v145
											} else {
												v147 = F__current_thd(m)
												mBase = m.M
												v148 = v147
											}
										} else {
											v147 = F__current_thd(m)
											mBase = m.M
											v148 = v147
										}
										v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
										v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 7396, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 92, 4))) = v150 + int32(108)
										v157 = v143
										return v157
									}
								} else {
									v108 = F_ma_commit(m, v68)
									mBase = m.M
									v109 = m.ExcPending
									if v109 != 0 {
										return int32(0)
									} else {
										v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396656, 0, 4)))
										F_thd_set_ha_data(m, l1, v111, int32(0))
										mBase = m.M
										v114 = m.ExcPending
										if v114 != 0 {
											return int32(0)
										} else {
											if v108 != 0 {
												v117 = int32(197)
											} else {
												v117 = int32(0)
											}
											v120 = v117
											v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
											v124 = int32(2)
											if l2 == v124 {
												v128 = v124
											} else {
												v128 = int32(-1)
											}
											v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
											v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 552, 4)))
											if v131 != 0 {
												v132 = v128
											} else {
												v132 = l2
											}
											v133 = F_maria_lock_database(m, v123, v132)
											mBase = m.M
											v134 = m.ExcPending
											if v134 != 0 {
												return int32(0)
											} else {
												v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
												v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
												v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 992, 1))))
												if v137 == int32(0) {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 16, 4))) = v136 + int32(24)
												} else {
												}
												if v133 != 0 {
													v143 = v133
												} else {
													v143 = v120
												}
												v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
												if v144 != 0 {
													v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 32, 4)))
													if v145 != 0 {
														v148 = v145
													} else {
														v147 = F__current_thd(m)
														mBase = m.M
														v148 = v147
													}
												} else {
													v147 = F__current_thd(m)
													mBase = m.M
													v148 = v147
												}
												v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
												v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 7396, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 92, 4))) = v150 + int32(108)
												v157 = v143
												return v157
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
func F__ZN8ha_maria14enable_indexesE6BitmapILj64EEb(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int64
	_ = v16
	var v17 int64
	_ = v17
	var v19 int64
	_ = v19
	var v25 int64
	_ = v25
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v65 int64
	_ = v65
	var v69 int32
	_ = v69
	var v85 int32
	_ = v85
	var v93 int64
	_ = v93
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int64
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v115 int64
	_ = v115
	var v119 int32
	_ = v119
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int64
	_ = v130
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
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v175 int32
	_ = v175
	var v176 int64
	_ = v176
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 288, 8)))
	v17 = int64(-1)
	v19 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 892, 4))))
	if base.Ui64(int64(64)) <= base.Ui64(v19) {
		v25 = v17
	} else {
		v25 = v17<<(uint(v19)%64) ^ v17
	}
	if v16 == v25 {
		v206 = int32(0)
		m.G0 = v12 + int32(16)
		return v206
	} else {
		if l2 == int32(0) {
			v30 = F_maria_enable_indexes(m, v14)
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				return int32(0)
			} else {
				v206 = v30
				m.G0 = v12 + int32(16)
				return v206
			}
		} else {
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
			v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 8)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 32, 4)))
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 20, 4)))
			v40 = F_alloc_root(m, v38, int32(101632))
			mBase = m.M
			v41 = m.ExcPending
			if v41 != 0 {
				return int32(0)
			} else {
				if v40 == int32(0) {
					v206 = int32(-4)
					m.G0 = v12 + int32(16)
					return v206
				} else {
					if v37 == int32(0) {
						v51 = F__current_thd(m)
						mBase = m.M
						v52 = v51
					} else {
						v52 = v37
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 7168, 4))) = int32(0)
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 7164, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 7164, 4))) = int32(8420365)
					base.MemoryFill(m, v40, int32(0), int32(101632))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 2864, 8))) = int64(1121501860592640)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 2856, 8))) = int64(268427264)
					v65 = int64(-1)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 592, 8))) = v65
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 40, 8))) = v65
					v69 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 100863, 1))) = uint8(v69)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 100852, 4))) = int32(52)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 100844, 4))) = int32(335593472)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 2872, 4))) = int32(16)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 2848, 8))) = int64(268434432)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 101556, 4))) = v69
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 100836, 4))) = int32(1024)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 48, 8))) = int64(9223372036854775807)
					v85 = F__my_thread_var(m)
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 101628, 4))) = int32(65536)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 584, 8))) = v65
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 101544, 4))) = v85 + int32(108)
					v93 = int64(6586432)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 2808, 8))) = v93
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 20, 4))) = int32(8419675)
					v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
					v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1084, 4)))
					if v100 == int32(2) {
						v103 = v93
					} else {
						v103 = int64(34366324800)
					}
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 2808, 8))) = v103
					v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
					v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 1184, 1))))
					if v106 != 0 {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 2808, 8))) = v103 | int64(68719476736)
					} else {
					}
					v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1277, 1))))
					if v110 == int32(2) {
						v113 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1277, 1))) = uint8(v113)
						v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 2808, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 2808, 8))) = v115 | int64(17179869184)
					} else {
					}
					v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 100852, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 100852, 4))) = v119 & int32(-33)
					v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545748, 0, 4)))
					v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545784, 0, 4)))
					v128 = m.T0[v127].(func(*base.Module, int32, int32) int32)(m, v37, v125)
					mBase = m.M
					v129 = m.ExcPending
					if v129 != 0 {
						return int32(0)
					} else {
						v130 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 2848, 8))) = v130
						v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545708, 0, 4)))
						v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545716, 0, 4)))
						v136 = m.T0[v135].(func(*base.Module, int32, int32) int32)(m, v37, v133)
						mBase = m.M
						v137 = m.ExcPending
						if v137 != 0 {
							return int32(0)
						} else {
							v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4))) = int32(27405984)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 101548, 4))) = v138
							v143 = F__ZN8ha_maria6repairEP3THDP22st_handler_check_paramb(m, l0, v37, v40, int32(0))
							mBase = m.M
							v144 = m.ExcPending
							if v144 != 0 {
								return int32(0)
							} else {
								if v143 == int32(0) {
									v189 = int32(0)
									v192 = F__ZN8ha_maria4infoEj(m, l0, int32(8))
									mBase = m.M
									v193 = m.ExcPending
									if v193 != 0 {
										return int32(0)
									} else {
										if v37 == int32(0) {
											v199 = F__current_thd(m)
											mBase = m.M
											v200 = v199
										} else {
											v200 = v37
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 7168, 4))) = int32(0)
										v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 7164, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 7164, 4))) = v55
										v206 = v189
										m.G0 = v12 + int32(16)
										return v206
									}
								} else {
									v147 = int32(1)
									v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 100864, 1))))
									if v148 == int32(0) {
										v189 = v147
										v192 = F__ZN8ha_maria4infoEj(m, l0, int32(8))
										mBase = m.M
										v193 = m.ExcPending
										if v193 != 0 {
											return int32(0)
										} else {
											if v37 == int32(0) {
												v199 = F__current_thd(m)
												mBase = m.M
												v200 = v199
											} else {
												v200 = v37
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 7168, 4))) = int32(0)
											v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 7164, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 7164, 4))) = v55
											v206 = v189
											m.G0 = v12 + int32(16)
											return v206
										}
									} else {
										v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
										v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4)))
										v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 1538, 1))))
										if v153 != 0 {
											v189 = v147
											v192 = F__ZN8ha_maria4infoEj(m, l0, int32(8))
											mBase = m.M
											v193 = m.ExcPending
											if v193 != 0 {
												return int32(0)
											} else {
												if v37 == int32(0) {
													v199 = F__current_thd(m)
													mBase = m.M
													v200 = v199
												} else {
													v200 = v37
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 7168, 4))) = int32(0)
												v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 7164, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 7164, 4))) = v55
												v206 = v189
												m.G0 = v12 + int32(16)
												return v206
											}
										} else {
											v154 = m.G1
											v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+int32(368))), 0, 4)))
											v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4)))
											if v158 == int32(121) {
												v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
												v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 1184, 1))))
												if v162 != 0 {
													v189 = v147
													v192 = F__ZN8ha_maria4infoEj(m, l0, int32(8))
													mBase = m.M
													v193 = m.ExcPending
													if v193 != 0 {
														return int32(0)
													} else {
														if v37 == int32(0) {
															v199 = F__current_thd(m)
															mBase = m.M
															v200 = v199
														} else {
															v200 = v37
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 7168, 4))) = int32(0)
														v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 7164, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 7164, 4))) = v55
														v206 = v189
														m.G0 = v12 + int32(16)
														return v206
													}
												} else {
													v163 = m.G1
													v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163+int32(368))), 0, 4)))
													v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
													v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
													v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
													v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 1180, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v170
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v167
													F__Z17sql_print_warningPKcz(m, int32(8599780), v12)
													mBase = m.M
													v175 = m.ExcPending
													if v175 != 0 {
														return int32(0)
													} else {
														v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 2808, 8)))
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 2808, 8))) = v176 & int64(4294705151)
														v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
														v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 16, 4)))
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 8))) = v35
														v184 = F__ZN8ha_maria6repairEP3THDP22st_handler_check_paramb(m, l0, v37, v40, int32(0))
														mBase = m.M
														v185 = m.ExcPending
														if v185 != 0 {
															return int32(0)
														} else {
															if v184 != 0 {
																v189 = v147
																v192 = F__ZN8ha_maria4infoEj(m, l0, int32(8))
																mBase = m.M
																v193 = m.ExcPending
																if v193 != 0 {
																	return int32(0)
																} else {
																	if v37 == int32(0) {
																		v199 = F__current_thd(m)
																		mBase = m.M
																		v200 = v199
																	} else {
																		v200 = v37
																	}
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 7168, 4))) = int32(0)
																	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 7164, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 7164, 4))) = v55
																	v206 = v189
																	m.G0 = v12 + int32(16)
																	return v206
																}
															} else {
																F__ZN3THD11clear_errorEb(m, v37)
																mBase = m.M
																v187 = m.ExcPending
																if v187 != 0 {
																	return int32(0)
																} else {
																	v189 = int32(0)
																	v192 = F__ZN8ha_maria4infoEj(m, l0, int32(8))
																	mBase = m.M
																	v193 = m.ExcPending
																	if v193 != 0 {
																		return int32(0)
																	} else {
																		if v37 == int32(0) {
																			v199 = F__current_thd(m)
																			mBase = m.M
																			v200 = v199
																		} else {
																			v200 = v37
																		}
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 7168, 4))) = int32(0)
																		v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 7164, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 7164, 4))) = v55
																		v206 = v189
																		m.G0 = v12 + int32(16)
																		return v206
																	}
																}
															}
														}
													}
												}
											} else {
												v163 = m.G1
												v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163+int32(368))), 0, 4)))
												v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
												v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
												v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
												v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 1180, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v170
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v167
												F__Z17sql_print_warningPKcz(m, int32(8599780), v12)
												mBase = m.M
												v175 = m.ExcPending
												if v175 != 0 {
													return int32(0)
												} else {
													v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 2808, 8)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 2808, 8))) = v176 & int64(4294705151)
													v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
													v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 16, 4)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 8))) = v35
													v184 = F__ZN8ha_maria6repairEP3THDP22st_handler_check_paramb(m, l0, v37, v40, int32(0))
													mBase = m.M
													v185 = m.ExcPending
													if v185 != 0 {
														return int32(0)
													} else {
														if v184 != 0 {
															v189 = v147
															v192 = F__ZN8ha_maria4infoEj(m, l0, int32(8))
															mBase = m.M
															v193 = m.ExcPending
															if v193 != 0 {
																return int32(0)
															} else {
																if v37 == int32(0) {
																	v199 = F__current_thd(m)
																	mBase = m.M
																	v200 = v199
																} else {
																	v200 = v37
																}
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 7168, 4))) = int32(0)
																v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 7164, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 7164, 4))) = v55
																v206 = v189
																m.G0 = v12 + int32(16)
																return v206
															}
														} else {
															F__ZN3THD11clear_errorEb(m, v37)
															mBase = m.M
															v187 = m.ExcPending
															if v187 != 0 {
																return int32(0)
															} else {
																v189 = int32(0)
																v192 = F__ZN8ha_maria4infoEj(m, l0, int32(8))
																mBase = m.M
																v193 = m.ExcPending
																if v193 != 0 {
																	return int32(0)
																} else {
																	if v37 == int32(0) {
																		v199 = F__current_thd(m)
																		mBase = m.M
																		v200 = v199
																	} else {
																		v200 = v37
																	}
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 7168, 4))) = int32(0)
																	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 7164, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 7164, 4))) = v55
																	v206 = v189
																	m.G0 = v12 + int32(16)
																	return v206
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
func F__ZN8ha_maria14index_read_mapEPhPKhj16ha_rkey_function(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 852, 4)))
	m.T0[v8].(func(*base.Module, int32, int32))(m, l0, v6)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
		v15 = F_maria_rkey(m, v13, l1, v14, l2, l3, l4)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			return v15
		}
	}
}
func F__ZN8ha_maria16restart_rnd_nextEPh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int64
	_ = v12
	var v13 int32
	_ = v13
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
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 852, 4)))
	m.T0[v6].(func(*base.Module, int32, int32))(m, l0, v4)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
		v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1256, 8)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1260, 4)))
		v15 = m.T0[v14].(func(*base.Module, int32, int64) int32)(m, v11, v12)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			if v15 != 0 {
				v25 = v15
				return v25
			} else {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 852, 4)))
				m.T0[v19].(func(*base.Module, int32, int32))(m, l0, v17)
				mBase = m.M
				v21 = m.ExcPending
				if v21 != 0 {
					return int32(0)
				} else {
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
					v23 = F_maria_scan(m, v22, l1)
					mBase = m.M
					v24 = m.ExcPending
					if v24 != 0 {
						return int32(0)
					} else {
						v25 = v23
						return v25
					}
				}
			}
		}
	}
}
func F__ZN8ha_maria7analyzeEP3THDP15st_ha_check_opt(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v29 int64
	_ = v29
	var v33 int32
	_ = v33
	var v49 int32
	_ = v49
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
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
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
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
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v147, v147__h uint64
	_, _ = v147, v147__h
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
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
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v210 int32
	_ = v210
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v11 = F_alloc_root(m, v9, int32(101632))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		if v11 == int32(0) {
			return int32(-4)
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
			base.MemoryFill(m, v11, int32(0), int32(101632))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2864, 8))) = int64(1121501860592640)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2856, 8))) = int64(268427264)
			v29 = int64(-1)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 592, 8))) = v29
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 8))) = v29
			v33 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 100863, 1))) = uint8(v33)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 100852, 4))) = int32(52)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 100844, 4))) = int32(335593472)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2872, 4))) = int32(16)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2848, 8))) = int64(268434432)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 101556, 4))) = v33
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 100836, 4))) = int32(1024)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 8))) = int64(9223372036854775807)
			v49 = F__my_thread_var(m)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 101628, 4))) = int32(65536)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 584, 8))) = v29
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 101544, 4))) = v49 + int32(108)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = int32(8610328)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = l1
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
			v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 344, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v62
			v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 168, 4)))
			if v65 == int32(0) {
				v91 = int32(8953159)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v91
				v95 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 100861, 1))) = uint8(v95)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2808, 8))) = int64(37750032)
				v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545708, 0, 4)))
				v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545716, 0, 4)))
				v104 = m.T0[v103].(func(*base.Module, int32, int32) int32)(m, l1, v101)
				mBase = m.M
				v105 = m.ExcPending
				if v105 != 0 {
					return int32(0)
				} else {
					v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 101548, 4))) = v106
					v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 336, 1))))
					if v108&int32(8) != 0 {
						if l1 == int32(0) {
							v117 = F__current_thd(m)
							mBase = m.M
							v118 = v117
						} else {
							v118 = l1
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 7168, 4))) = int32(0)
						v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 7164, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 7164, 4))) = int32(8604129)
						v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4)))
						if v125 == int32(0) {
							v128 = int32(0)
							v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7196, 1))))
							if v129&int32(1) == v128 {
								v141 = v128
							} else {
								v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7480, 1))))
								if v135 != int32(1) {
									v141 = int32(0)
								} else {
									v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7536, 4)))
									v141 = base.B2i32(v138 == int32(0))
								}
							}
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7496, 8))) = int64(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7484, 4))) = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7481, 1))) = uint8(v141)
							v147, v147__h = 0x0, 0x0
							base.Simd_p_v128_store(m, l1, int32(7504), v147, v147__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7488, 4))) = int32(1)
							v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4))) = v151
						} else {
						}
						v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
						v155 = F_maria_chk_key(m, v11, v154)
						mBase = m.M
						v156 = m.ExcPending
						if v156 != 0 {
							return int32(0)
						} else {
							if v155 == int32(0) {
								v160 = v20 + int32(1672)
								v161 = F___pthread_mutex_lock(m, v160)
								mBase = m.M
								v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
								v164 = F_maria_update_state_info(m, v11, v162, int32(2))
								mBase = m.M
								v165 = m.ExcPending
								if v165 != 0 {
									return int32(0)
								} else {
									v166 = F___pthread_mutex_unlock(m, v160)
									mBase = m.M
									if v164 != 0 {
										v169 = int32(-3)
									} else {
										v169 = int32(0)
									}
									v189 = v169
									if l1 == int32(0) {
										v196 = F__current_thd(m)
										mBase = m.M
										v197 = v196
									} else {
										v197 = l1
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 7168, 4))) = int32(0)
									v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 7164, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 7164, 4))) = v121
									v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
									v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4)))
									if v202 == v203 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4))) = int32(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7504, 8))) = int64(0)
									} else {
									}
									v210 = v189
									return v210
								}
							} else {
								v170 = int32(-3)
								v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
								v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
								v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 336, 4)))
								if v173&int32(2) != 0 {
									v189 = v170
								} else {
									v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10404, 4)))
									if v176 != 0 {
										v189 = v170
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 336, 4))) = v173 | int32(2)
										v180 = m.G1
										v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+int32(368))), 0, 4)))
										v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
										v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4)))
										v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 1204, 4))) = v186
										v189 = v170
									}
								}
								if l1 == int32(0) {
									v196 = F__current_thd(m)
									mBase = m.M
									v197 = v196
								} else {
									v197 = l1
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 7168, 4))) = int32(0)
								v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 7164, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 7164, 4))) = v121
								v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
								v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4)))
								if v202 == v203 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4))) = int32(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7504, 8))) = int64(0)
								} else {
								}
								v210 = v189
								return v210
							}
						}
					} else {
						v210 = v95
						return v210
					}
				}
			} else {
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 172, 4)))
				v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 184, 1))))
				if v70 == int32(0) {
					v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v69)), 0, 1))))
					if v74 == int32(0) {
						v91 = v65
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v91
						v95 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 100861, 1))) = uint8(v95)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2808, 8))) = int64(37750032)
						v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545708, 0, 4)))
						v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545716, 0, 4)))
						v104 = m.T0[v103].(func(*base.Module, int32, int32) int32)(m, l1, v101)
						mBase = m.M
						v105 = m.ExcPending
						if v105 != 0 {
							return int32(0)
						} else {
							v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 101548, 4))) = v106
							v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 336, 1))))
							if v108&int32(8) != 0 {
								if l1 == int32(0) {
									v117 = F__current_thd(m)
									mBase = m.M
									v118 = v117
								} else {
									v118 = l1
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 7168, 4))) = int32(0)
								v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 7164, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 7164, 4))) = int32(8604129)
								v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4)))
								if v125 == int32(0) {
									v128 = int32(0)
									v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7196, 1))))
									if v129&int32(1) == v128 {
										v141 = v128
									} else {
										v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7480, 1))))
										if v135 != int32(1) {
											v141 = int32(0)
										} else {
											v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7536, 4)))
											v141 = base.B2i32(v138 == int32(0))
										}
									}
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7496, 8))) = int64(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7484, 4))) = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7481, 1))) = uint8(v141)
									v147, v147__h = 0x0, 0x0
									base.Simd_p_v128_store(m, l1, int32(7504), v147, v147__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7488, 4))) = int32(1)
									v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4))) = v151
								} else {
								}
								v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
								v155 = F_maria_chk_key(m, v11, v154)
								mBase = m.M
								v156 = m.ExcPending
								if v156 != 0 {
									return int32(0)
								} else {
									if v155 == int32(0) {
										v160 = v20 + int32(1672)
										v161 = F___pthread_mutex_lock(m, v160)
										mBase = m.M
										v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
										v164 = F_maria_update_state_info(m, v11, v162, int32(2))
										mBase = m.M
										v165 = m.ExcPending
										if v165 != 0 {
											return int32(0)
										} else {
											v166 = F___pthread_mutex_unlock(m, v160)
											mBase = m.M
											if v164 != 0 {
												v169 = int32(-3)
											} else {
												v169 = int32(0)
											}
											v189 = v169
											if l1 == int32(0) {
												v196 = F__current_thd(m)
												mBase = m.M
												v197 = v196
											} else {
												v197 = l1
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 7168, 4))) = int32(0)
											v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 7164, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 7164, 4))) = v121
											v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
											v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4)))
											if v202 == v203 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4))) = int32(0)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7504, 8))) = int64(0)
											} else {
											}
											v210 = v189
											return v210
										}
									} else {
										v170 = int32(-3)
										v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
										v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
										v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 336, 4)))
										if v173&int32(2) != 0 {
											v189 = v170
										} else {
											v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10404, 4)))
											if v176 != 0 {
												v189 = v170
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 336, 4))) = v173 | int32(2)
												v180 = m.G1
												v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+int32(368))), 0, 4)))
												v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
												v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4)))
												v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 1204, 4))) = v186
												v189 = v170
											}
										}
										if l1 == int32(0) {
											v196 = F__current_thd(m)
											mBase = m.M
											v197 = v196
										} else {
											v197 = l1
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 7168, 4))) = int32(0)
										v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 7164, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 7164, 4))) = v121
										v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
										v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4)))
										if v202 == v203 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4))) = int32(0)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7504, 8))) = int64(0)
										} else {
										}
										v210 = v189
										return v210
									}
								}
							} else {
								v210 = v95
								return v210
							}
						}
					} else {
						v78 = v64 + int32(168)
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 176, 4)))
						if base.Ui32(v79) <= base.Ui32(v69) {
							v83 = F__ZN13Binary_string11realloc_rawEm(m, v78, v69+int32(1))
							mBase = m.M
							v84 = m.ExcPending
							if v84 != 0 {
								return int32(0)
							} else {
								if v83 != 0 {
								} else {
									v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
									v86 = v85
									v88 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+v69)), 0, 1))) = uint8(v88)
								}
								v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
								v91 = v90
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v91
								v95 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 100861, 1))) = uint8(v95)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2808, 8))) = int64(37750032)
								v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545708, 0, 4)))
								v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545716, 0, 4)))
								v104 = m.T0[v103].(func(*base.Module, int32, int32) int32)(m, l1, v101)
								mBase = m.M
								v105 = m.ExcPending
								if v105 != 0 {
									return int32(0)
								} else {
									v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 101548, 4))) = v106
									v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 336, 1))))
									if v108&int32(8) != 0 {
										if l1 == int32(0) {
											v117 = F__current_thd(m)
											mBase = m.M
											v118 = v117
										} else {
											v118 = l1
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 7168, 4))) = int32(0)
										v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 7164, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 7164, 4))) = int32(8604129)
										v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4)))
										if v125 == int32(0) {
											v128 = int32(0)
											v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7196, 1))))
											if v129&int32(1) == v128 {
												v141 = v128
											} else {
												v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7480, 1))))
												if v135 != int32(1) {
													v141 = int32(0)
												} else {
													v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7536, 4)))
													v141 = base.B2i32(v138 == int32(0))
												}
											}
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7496, 8))) = int64(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7484, 4))) = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7481, 1))) = uint8(v141)
											v147, v147__h = 0x0, 0x0
											base.Simd_p_v128_store(m, l1, int32(7504), v147, v147__h)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7488, 4))) = int32(1)
											v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4))) = v151
										} else {
										}
										v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
										v155 = F_maria_chk_key(m, v11, v154)
										mBase = m.M
										v156 = m.ExcPending
										if v156 != 0 {
											return int32(0)
										} else {
											if v155 == int32(0) {
												v160 = v20 + int32(1672)
												v161 = F___pthread_mutex_lock(m, v160)
												mBase = m.M
												v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
												v164 = F_maria_update_state_info(m, v11, v162, int32(2))
												mBase = m.M
												v165 = m.ExcPending
												if v165 != 0 {
													return int32(0)
												} else {
													v166 = F___pthread_mutex_unlock(m, v160)
													mBase = m.M
													if v164 != 0 {
														v169 = int32(-3)
													} else {
														v169 = int32(0)
													}
													v189 = v169
													if l1 == int32(0) {
														v196 = F__current_thd(m)
														mBase = m.M
														v197 = v196
													} else {
														v197 = l1
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 7168, 4))) = int32(0)
													v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 7164, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 7164, 4))) = v121
													v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
													v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4)))
													if v202 == v203 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4))) = int32(0)
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7504, 8))) = int64(0)
													} else {
													}
													v210 = v189
													return v210
												}
											} else {
												v170 = int32(-3)
												v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
												v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
												v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 336, 4)))
												if v173&int32(2) != 0 {
													v189 = v170
												} else {
													v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10404, 4)))
													if v176 != 0 {
														v189 = v170
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 336, 4))) = v173 | int32(2)
														v180 = m.G1
														v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+int32(368))), 0, 4)))
														v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
														v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4)))
														v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 1204, 4))) = v186
														v189 = v170
													}
												}
												if l1 == int32(0) {
													v196 = F__current_thd(m)
													mBase = m.M
													v197 = v196
												} else {
													v197 = l1
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 7168, 4))) = int32(0)
												v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 7164, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 7164, 4))) = v121
												v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
												v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4)))
												if v202 == v203 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4))) = int32(0)
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7504, 8))) = int64(0)
												} else {
												}
												v210 = v189
												return v210
											}
										}
									} else {
										v210 = v95
										return v210
									}
								}
							}
						} else {
							v86 = v65
							v88 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+v69)), 0, 1))) = uint8(v88)
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
							v91 = v90
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v91
							v95 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 100861, 1))) = uint8(v95)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2808, 8))) = int64(37750032)
							v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545708, 0, 4)))
							v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545716, 0, 4)))
							v104 = m.T0[v103].(func(*base.Module, int32, int32) int32)(m, l1, v101)
							mBase = m.M
							v105 = m.ExcPending
							if v105 != 0 {
								return int32(0)
							} else {
								v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 101548, 4))) = v106
								v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 336, 1))))
								if v108&int32(8) != 0 {
									if l1 == int32(0) {
										v117 = F__current_thd(m)
										mBase = m.M
										v118 = v117
									} else {
										v118 = l1
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 7168, 4))) = int32(0)
									v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 7164, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 7164, 4))) = int32(8604129)
									v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4)))
									if v125 == int32(0) {
										v128 = int32(0)
										v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7196, 1))))
										if v129&int32(1) == v128 {
											v141 = v128
										} else {
											v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7480, 1))))
											if v135 != int32(1) {
												v141 = int32(0)
											} else {
												v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7536, 4)))
												v141 = base.B2i32(v138 == int32(0))
											}
										}
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7496, 8))) = int64(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7484, 4))) = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7481, 1))) = uint8(v141)
										v147, v147__h = 0x0, 0x0
										base.Simd_p_v128_store(m, l1, int32(7504), v147, v147__h)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7488, 4))) = int32(1)
										v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4))) = v151
									} else {
									}
									v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
									v155 = F_maria_chk_key(m, v11, v154)
									mBase = m.M
									v156 = m.ExcPending
									if v156 != 0 {
										return int32(0)
									} else {
										if v155 == int32(0) {
											v160 = v20 + int32(1672)
											v161 = F___pthread_mutex_lock(m, v160)
											mBase = m.M
											v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
											v164 = F_maria_update_state_info(m, v11, v162, int32(2))
											mBase = m.M
											v165 = m.ExcPending
											if v165 != 0 {
												return int32(0)
											} else {
												v166 = F___pthread_mutex_unlock(m, v160)
												mBase = m.M
												if v164 != 0 {
													v169 = int32(-3)
												} else {
													v169 = int32(0)
												}
												v189 = v169
												if l1 == int32(0) {
													v196 = F__current_thd(m)
													mBase = m.M
													v197 = v196
												} else {
													v197 = l1
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 7168, 4))) = int32(0)
												v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 7164, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 7164, 4))) = v121
												v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
												v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4)))
												if v202 == v203 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4))) = int32(0)
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7504, 8))) = int64(0)
												} else {
												}
												v210 = v189
												return v210
											}
										} else {
											v170 = int32(-3)
											v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
											v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
											v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 336, 4)))
											if v173&int32(2) != 0 {
												v189 = v170
											} else {
												v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10404, 4)))
												if v176 != 0 {
													v189 = v170
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 336, 4))) = v173 | int32(2)
													v180 = m.G1
													v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+int32(368))), 0, 4)))
													v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
													v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4)))
													v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 1204, 4))) = v186
													v189 = v170
												}
											}
											if l1 == int32(0) {
												v196 = F__current_thd(m)
												mBase = m.M
												v197 = v196
											} else {
												v197 = l1
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 7168, 4))) = int32(0)
											v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 7164, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 7164, 4))) = v121
											v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
											v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4)))
											if v202 == v203 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4))) = int32(0)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7504, 8))) = int64(0)
											} else {
											}
											v210 = v189
											return v210
										}
									}
								} else {
									v210 = v95
									return v210
								}
							}
						}
					}
				} else {
					v78 = v64 + int32(168)
					v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 176, 4)))
					if base.Ui32(v79) <= base.Ui32(v69) {
						v83 = F__ZN13Binary_string11realloc_rawEm(m, v78, v69+int32(1))
						mBase = m.M
						v84 = m.ExcPending
						if v84 != 0 {
							return int32(0)
						} else {
							if v83 != 0 {
							} else {
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
								v86 = v85
								v88 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+v69)), 0, 1))) = uint8(v88)
							}
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
							v91 = v90
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v91
							v95 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 100861, 1))) = uint8(v95)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2808, 8))) = int64(37750032)
							v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545708, 0, 4)))
							v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545716, 0, 4)))
							v104 = m.T0[v103].(func(*base.Module, int32, int32) int32)(m, l1, v101)
							mBase = m.M
							v105 = m.ExcPending
							if v105 != 0 {
								return int32(0)
							} else {
								v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 101548, 4))) = v106
								v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 336, 1))))
								if v108&int32(8) != 0 {
									if l1 == int32(0) {
										v117 = F__current_thd(m)
										mBase = m.M
										v118 = v117
									} else {
										v118 = l1
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 7168, 4))) = int32(0)
									v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 7164, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 7164, 4))) = int32(8604129)
									v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4)))
									if v125 == int32(0) {
										v128 = int32(0)
										v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7196, 1))))
										if v129&int32(1) == v128 {
											v141 = v128
										} else {
											v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7480, 1))))
											if v135 != int32(1) {
												v141 = int32(0)
											} else {
												v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7536, 4)))
												v141 = base.B2i32(v138 == int32(0))
											}
										}
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7496, 8))) = int64(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7484, 4))) = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7481, 1))) = uint8(v141)
										v147, v147__h = 0x0, 0x0
										base.Simd_p_v128_store(m, l1, int32(7504), v147, v147__h)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7488, 4))) = int32(1)
										v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4))) = v151
									} else {
									}
									v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
									v155 = F_maria_chk_key(m, v11, v154)
									mBase = m.M
									v156 = m.ExcPending
									if v156 != 0 {
										return int32(0)
									} else {
										if v155 == int32(0) {
											v160 = v20 + int32(1672)
											v161 = F___pthread_mutex_lock(m, v160)
											mBase = m.M
											v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
											v164 = F_maria_update_state_info(m, v11, v162, int32(2))
											mBase = m.M
											v165 = m.ExcPending
											if v165 != 0 {
												return int32(0)
											} else {
												v166 = F___pthread_mutex_unlock(m, v160)
												mBase = m.M
												if v164 != 0 {
													v169 = int32(-3)
												} else {
													v169 = int32(0)
												}
												v189 = v169
												if l1 == int32(0) {
													v196 = F__current_thd(m)
													mBase = m.M
													v197 = v196
												} else {
													v197 = l1
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 7168, 4))) = int32(0)
												v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 7164, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 7164, 4))) = v121
												v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
												v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4)))
												if v202 == v203 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4))) = int32(0)
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7504, 8))) = int64(0)
												} else {
												}
												v210 = v189
												return v210
											}
										} else {
											v170 = int32(-3)
											v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
											v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
											v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 336, 4)))
											if v173&int32(2) != 0 {
												v189 = v170
											} else {
												v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10404, 4)))
												if v176 != 0 {
													v189 = v170
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 336, 4))) = v173 | int32(2)
													v180 = m.G1
													v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+int32(368))), 0, 4)))
													v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
													v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4)))
													v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 1204, 4))) = v186
													v189 = v170
												}
											}
											if l1 == int32(0) {
												v196 = F__current_thd(m)
												mBase = m.M
												v197 = v196
											} else {
												v197 = l1
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 7168, 4))) = int32(0)
											v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 7164, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 7164, 4))) = v121
											v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
											v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4)))
											if v202 == v203 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4))) = int32(0)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7504, 8))) = int64(0)
											} else {
											}
											v210 = v189
											return v210
										}
									}
								} else {
									v210 = v95
									return v210
								}
							}
						}
					} else {
						v86 = v65
						v88 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+v69)), 0, 1))) = uint8(v88)
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
						v91 = v90
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v91
						v95 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 100861, 1))) = uint8(v95)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2808, 8))) = int64(37750032)
						v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545708, 0, 4)))
						v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545716, 0, 4)))
						v104 = m.T0[v103].(func(*base.Module, int32, int32) int32)(m, l1, v101)
						mBase = m.M
						v105 = m.ExcPending
						if v105 != 0 {
							return int32(0)
						} else {
							v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 101548, 4))) = v106
							v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 336, 1))))
							if v108&int32(8) != 0 {
								if l1 == int32(0) {
									v117 = F__current_thd(m)
									mBase = m.M
									v118 = v117
								} else {
									v118 = l1
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 7168, 4))) = int32(0)
								v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 7164, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 7164, 4))) = int32(8604129)
								v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4)))
								if v125 == int32(0) {
									v128 = int32(0)
									v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7196, 1))))
									if v129&int32(1) == v128 {
										v141 = v128
									} else {
										v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7480, 1))))
										if v135 != int32(1) {
											v141 = int32(0)
										} else {
											v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7536, 4)))
											v141 = base.B2i32(v138 == int32(0))
										}
									}
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7496, 8))) = int64(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7484, 4))) = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7481, 1))) = uint8(v141)
									v147, v147__h = 0x0, 0x0
									base.Simd_p_v128_store(m, l1, int32(7504), v147, v147__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7488, 4))) = int32(1)
									v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4))) = v151
								} else {
								}
								v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
								v155 = F_maria_chk_key(m, v11, v154)
								mBase = m.M
								v156 = m.ExcPending
								if v156 != 0 {
									return int32(0)
								} else {
									if v155 == int32(0) {
										v160 = v20 + int32(1672)
										v161 = F___pthread_mutex_lock(m, v160)
										mBase = m.M
										v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
										v164 = F_maria_update_state_info(m, v11, v162, int32(2))
										mBase = m.M
										v165 = m.ExcPending
										if v165 != 0 {
											return int32(0)
										} else {
											v166 = F___pthread_mutex_unlock(m, v160)
											mBase = m.M
											if v164 != 0 {
												v169 = int32(-3)
											} else {
												v169 = int32(0)
											}
											v189 = v169
											if l1 == int32(0) {
												v196 = F__current_thd(m)
												mBase = m.M
												v197 = v196
											} else {
												v197 = l1
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 7168, 4))) = int32(0)
											v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 7164, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 7164, 4))) = v121
											v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
											v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4)))
											if v202 == v203 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4))) = int32(0)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7504, 8))) = int64(0)
											} else {
											}
											v210 = v189
											return v210
										}
									} else {
										v170 = int32(-3)
										v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
										v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
										v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 336, 4)))
										if v173&int32(2) != 0 {
											v189 = v170
										} else {
											v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10404, 4)))
											if v176 != 0 {
												v189 = v170
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 336, 4))) = v173 | int32(2)
												v180 = m.G1
												v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+int32(368))), 0, 4)))
												v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
												v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4)))
												v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 1204, 4))) = v186
												v189 = v170
											}
										}
										if l1 == int32(0) {
											v196 = F__current_thd(m)
											mBase = m.M
											v197 = v196
										} else {
											v197 = l1
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 7168, 4))) = int32(0)
										v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 7164, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 7164, 4))) = v121
										v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
										v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4)))
										if v202 == v203 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4))) = int32(0)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7504, 8))) = int64(0)
										} else {
										}
										v210 = v189
										return v210
									}
								}
							} else {
								v210 = v95
								return v210
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN8ha_maria8rnd_nextEPh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 852, 4)))
	m.T0[v5].(func(*base.Module, int32, int32))(m, l0, v3)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
		v11 = F_maria_scan(m, v10, l1)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			return v11
		}
	}
}
