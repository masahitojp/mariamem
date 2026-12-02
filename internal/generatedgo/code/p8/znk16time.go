package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK16Time_zone_offset15TIME_to_gmt_secEPK13st_mysql_timePj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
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
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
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
	var v73 int32
	_ = v73
	var v79 int64
	_ = v79
	var v81 int64
	_ = v81
	var v92 int64
	_ = v92
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v118 int64
	_ = v118
	var v123 int64
	_ = v123
	v4 = int32(0)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if base.Ui32(v13-int32(2039)) < base.Ui32(int32(-70)) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1264)
		return int32(0)
	} else {
		if v13 != int32(1969) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			if v33 == int32(2038) {
				v36 = int32(1)
				if v32 == v36 {
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
					v43 = base.B2i32(base.Ui32(v41) < base.Ui32(int32(5)))
					if base.Ui32(v41) < base.Ui32(int32(5)) {
						v44 = int32(0)
					} else {
						v44 = int32(2)
					}
					v45 = v44
					v46 = v43
				} else {
					v45 = v4
					v46 = v36
				}
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				v67 = v50
				v68 = v45
				v69 = v46
				v70 = v4
				v71 = v47
				v72 = v48
				v73 = v49
			} else {
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
				v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				v55 = int32(1)
				if v33&int32(3) != 0 {
					v67 = v54
					v68 = v4
					v69 = v55
					v70 = v4
					v71 = v51
					v72 = v52
					v73 = v53
				} else {
					v59 = base.I32_rem_s(v33, int32(100))
					if v59 != 0 {
						v67 = v54
						v68 = v4
						v69 = v55
						v70 = int32(1)
						v71 = v51
						v72 = v52
						v73 = v53
					} else {
						if v33 != 0 {
							v62 = base.I32_rem_s(v33, int32(400))
							v64 = v62
						} else {
							v64 = int32(1)
						}
						v67 = v54
						v68 = v4
						v69 = v55
						v70 = base.B2i32(v64 == int32(0))
						v71 = v51
						v72 = v52
						v73 = v53
					}
				}
			}
			if v69 != 0 {
				v79 = int64(0)
			} else {
				v79 = base.I64_extend_i32_u(v68 * int32(86400))
			}
			v81 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))))
			v92 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70*int32(48)+v32<<(uint(int32(2))%32)+int32(16843036))), 0, 4))))
			v100 = v33 - int32(1)
			v102 = base.I32_div_s(v100, int32(4))
			v105 = base.I32_div_s(v100, int32(-100))
			v108 = base.I32_div_s(v100, int32(400))
			v118 = int64(60)
			v123 = base.I64_extend_i32_s(v71) + v79 - v81 + (base.I64_extend_i32_s(v72)+(base.I64_extend_i32_s(v73)+(v92+(base.I64_extend_i32_s(v67+(v68^int32(-1)))+base.I64_extend_i32_s(v33*int32(365)+v102+v105+v108-int32(719527))))*int64(24))*v118)*v118
			if base.Ui64(v123) <= base.Ui64(int64(2147483647)) {
				return base.I32_wrap_i64(v123)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1264)
				return int32(0)
			}
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			if base.Ui32(v20) < base.Ui32(int32(12)) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1264)
				return int32(0)
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				if base.Ui32(int32(30)) < base.Ui32(v23) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					if v33 == int32(2038) {
						v36 = int32(1)
						if v32 == v36 {
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							v43 = base.B2i32(base.Ui32(v41) < base.Ui32(int32(5)))
							if base.Ui32(v41) < base.Ui32(int32(5)) {
								v44 = int32(0)
							} else {
								v44 = int32(2)
							}
							v45 = v44
							v46 = v43
						} else {
							v45 = v4
							v46 = v36
						}
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						v67 = v50
						v68 = v45
						v69 = v46
						v70 = v4
						v71 = v47
						v72 = v48
						v73 = v49
					} else {
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						v55 = int32(1)
						if v33&int32(3) != 0 {
							v67 = v54
							v68 = v4
							v69 = v55
							v70 = v4
							v71 = v51
							v72 = v52
							v73 = v53
						} else {
							v59 = base.I32_rem_s(v33, int32(100))
							if v59 != 0 {
								v67 = v54
								v68 = v4
								v69 = v55
								v70 = int32(1)
								v71 = v51
								v72 = v52
								v73 = v53
							} else {
								if v33 != 0 {
									v62 = base.I32_rem_s(v33, int32(400))
									v64 = v62
								} else {
									v64 = int32(1)
								}
								v67 = v54
								v68 = v4
								v69 = v55
								v70 = base.B2i32(v64 == int32(0))
								v71 = v51
								v72 = v52
								v73 = v53
							}
						}
					}
					if v69 != 0 {
						v79 = int64(0)
					} else {
						v79 = base.I64_extend_i32_u(v68 * int32(86400))
					}
					v81 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))))
					v92 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70*int32(48)+v32<<(uint(int32(2))%32)+int32(16843036))), 0, 4))))
					v100 = v33 - int32(1)
					v102 = base.I32_div_s(v100, int32(4))
					v105 = base.I32_div_s(v100, int32(-100))
					v108 = base.I32_div_s(v100, int32(400))
					v118 = int64(60)
					v123 = base.I64_extend_i32_s(v71) + v79 - v81 + (base.I64_extend_i32_s(v72)+(base.I64_extend_i32_s(v73)+(v92+(base.I64_extend_i32_s(v67+(v68^int32(-1)))+base.I64_extend_i32_s(v33*int32(365)+v102+v105+v108-int32(719527))))*int64(24))*v118)*v118
					if base.Ui64(v123) <= base.Ui64(int64(2147483647)) {
						return base.I32_wrap_i64(v123)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1264)
						return int32(0)
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1264)
					return int32(0)
				}
			}
		}
	}
}
func F__ZNK16Time_zone_offset15gmt_sec_to_TIMEEP13st_mysql_timel(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v34 int32
	_ = v34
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
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v7 = int32(86400)
	v8 = base.I32_div_s(l2, v7)
	v12 = l2 - v8*v7 + v4
	if v12 < int32(0) {
		v15 = int32(-86400)
		if base.Ui32(v12) <= base.Ui32(v15) {
			v18 = v15
		} else {
			v18 = v12
		}
		v20 = base.B2i32(base.Ui32(v12) < base.Ui32(int32(-86400)))
		v23 = int32(86400)
		v24 = base.I32_div_u_s(v18-(v12+v20), v23)
		v25 = v24 + v20
		v34 = v12 + v25*v23 + v23
		v36 = v8 + (v25 ^ int32(-1))
	} else {
		v34 = v12
		v36 = v8
	}
	if base.Ui32(int32(86400)) <= base.Ui32(v34) {
		v39 = int32(172799)
		if v39 <= v34 {
			v42 = v39
		} else {
			v42 = v34
		}
		v46 = int32(86400)
		v47 = base.I32_div_u_s(v34-v42+int32(86399), v46)
		v56 = v34 + v47*int32(-86400) - v46
		v58 = v36 + v47 + int32(1)
	} else {
		v56 = v34
		v58 = v36
	}
	v59 = int32(3600)
	v60 = base.I32_div_u_s(v56, v59)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v60
	v64 = v56 - v60*v59
	v65 = int32(65535)
	v67 = int32(60)
	v68 = base.I32_div_u_s(v64&v65, v67)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v68
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = (v64 - v68*v67) & v65
	v78 = int32(1970)
	v80 = v58
	for {
		if int32(0) <= v80 {
		} else {
			v102 = int32(1)
			v103 = v78 - v102
			v105 = base.I32_div_s(v103, int32(4))
			v108 = base.I32_div_s(v103, int32(-100))
			v111 = base.I32_div_s(v103, int32(400))
			v114 = base.I32_div_s(v80, int32(365))
			v117 = v80 >> (uint(int32(31)) % 32)
			v118 = v114 + v78 + v117
			v120 = v118 - v102
			v122 = base.I32_div_s(v120, int32(-4))
			v125 = base.I32_div_s(v120, int32(100))
			v128 = base.I32_div_s(v120, int32(-400))
			v78 = v118
			v80 = v105 + v80 + v108 + v111 + v122 + v125 + v128 + (v117+v114)*int32(-365)
			continue
		}
		if v78&int32(3) != 0 {
			v96 = int32(0)
		} else {
			v89 = base.I32_rem_s(v78, int32(100))
			if v89 != 0 {
				v96 = int32(1)
			} else {
				if v78 != 0 {
					v91 = base.I32_rem_s(v78, int32(400))
					v93 = v91
				} else {
					v93 = int32(1)
				}
				v96 = base.B2i32(v93 == int32(0))
			}
		}
		v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96<<(uint(int32(2))%32))), 16843136, 4)))
		if v80 < v99 {
			break
		} else {
			v102 = int32(1)
			v103 = v78 - v102
			v105 = base.I32_div_s(v103, int32(4))
			v108 = base.I32_div_s(v103, int32(-100))
			v111 = base.I32_div_s(v103, int32(400))
			v114 = base.I32_div_s(v80, int32(365))
			v117 = v80 >> (uint(int32(31)) % 32)
			v118 = v114 + v78 + v117
			v120 = v118 - v102
			v122 = base.I32_div_s(v120, int32(-4))
			v125 = base.I32_div_s(v120, int32(100))
			v128 = base.I32_div_s(v120, int32(-400))
			v78 = v118
			v80 = v105 + v80 + v108 + v111 + v122 + v125 + v128 + (v117+v114)*int32(-365)
			continue
		}
		break
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v78
	v136 = v96 * int32(48)
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 16843152, 4)))
	if v80 < v137 {
		v158 = v80
		v159 = int32(1)
	} else {
		v144 = v137
		v145 = v136 + int32(16843156)
		v146 = v80
		v147 = int32(1)
		for {
			v149 = v147 + int32(1)
			v150 = v146 - v144
			v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4)))
			if v151 <= v150 {
				v144 = v151
				v145 = v145 + int32(4)
				v146 = v150
				v147 = v149
				continue
			} else {
				break
			}
			break
		}
		v158 = v150
		v159 = v149
	}
	v160 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 1))) = uint8(v160)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v159
	v163 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v163
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v160
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v158 + v163
	return
}
