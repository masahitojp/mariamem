package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN13Binary_string10real_allocEm(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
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
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	v7 = int32(1)
	v11 = l1&int32(-8) + int32(8)
	if base.Ui32(v11) <= base.Ui32(l1) {
		v50 = v7
		return v50
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if base.Ui32(v11) <= base.Ui32(v15) {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v43 = v17
			v46 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))) = uint8(v46)
			v50 = v46
			return v50
		} else {
			v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
			if v18 == int32(1) {
				v21 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v21)
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				F_my_free(m, v23)
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					return int32(0)
				} else {
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
					v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 17, 1))))
					v31 = int32(16)
					v35 = F_my_malloc(m, v11, v30<<(uint(v31)%32)|v31)
					mBase = m.M
					v36 = m.ExcPending
					if v36 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v35
						if v35 == int32(0) {
							v50 = v7
						} else {
							v40 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v40)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v11
							v43 = v35
							v46 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))) = uint8(v46)
							v50 = v46
						}
						return v50
					}
				}
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
				v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 17, 1))))
				v31 = int32(16)
				v35 = F_my_malloc(m, v11, v30<<(uint(v31)%32)|v31)
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v35
					if v35 == int32(0) {
						v50 = v7
					} else {
						v40 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v40)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v11
						v43 = v35
						v46 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))) = uint8(v46)
						v50 = v46
					}
					return v50
				}
			}
		}
	}
}
func F__ZN13Binary_string15append_longlongEx(m *base.Module, l0 int32, l1 int64) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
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
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v66 int32
	_ = v66
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v102 int32
	_ = v102
	var v106 int64
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v114 int64
	_ = v114
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v124 int64
	_ = v124
	var v129 int32
	_ = v129
	var v135 int64
	_ = v135
	var v138 int32
	_ = v138
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v159 int32
	_ = v159
	var v166 int32
	_ = v166
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v187 int32
	_ = v187
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v13 = v11 + int32(23)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v13) <= base.Ui32(v14) {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v66 = v16
		v73 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v11+int32(22))), 0, 1))) = uint8(v73)
		v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v81 = v79 + v80
		v87 = m.G0
		v89 = v87 - int32(80)
		if int64(0) <= l1 {
			if l1 != int64(0) {
				v106 = l1
				v107 = v81
				v108 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 64, 1))) = uint8(v108)
				v111 = v89 - int32(-64)
				if base.Ui64(int64(2147483648)) <= base.Ui64(v106) {
					v114 = v106
					v117 = v111
					for {
						v122 = v117 - int32(1)
						v124 = base.I64_div_u_s(v114, int64(10))
						v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v114+v124*int64(4294967286)))), 9690384, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))) = uint8(v129)
						if base.Ui64(int64(21474836479)) < base.Ui64(v114) {
							v114 = v124
							v117 = v122
							continue
						} else {
							break
						}
						break
					}
					if base.Ui64(v114) < base.Ui64(int64(10)) {
						v166 = v122
					} else {
						v135 = v124
						v138 = v122
						v145 = base.I32_wrap_i64(v135)
						v146 = v138
						for {
							v151 = v146 - int32(1)
							v153 = base.I32_div_u_s(v145, int32(10))
							v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v153*int32(246)+v145)&int32(255))), 9690384, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 1))) = uint8(v159)
							if base.Ui32(int32(9)) < base.Ui32(v145) {
								v145 = v153
								v146 = v151
								continue
							} else {
								break
							}
							break
						}
						v166 = v151
					}
				} else {
					v135 = v106
					v138 = v111
					v145 = base.I32_wrap_i64(v135)
					v146 = v138
					for {
						v151 = v146 - int32(1)
						v153 = base.I32_div_u_s(v145, int32(10))
						v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v153*int32(246)+v145)&int32(255))), 9690384, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 1))) = uint8(v159)
						if base.Ui32(int32(9)) < base.Ui32(v145) {
							v145 = v153
							v146 = v151
							continue
						} else {
							break
						}
						break
					}
					v166 = v151
				}
				v174 = v107 - int32(1)
				v175 = v166
				for {
					v179 = int32(1)
					v180 = v174 + v179
					v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 1))) = uint8(v181)
					if v181 != 0 {
						v174 = v180
						v175 = v175 + v179
						continue
					} else {
						break
					}
					break
				}
				v187 = v180
			} else {
				v102 = int32(48)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 2))) = uint16(v102)
				v187 = v81 + int32(1)
			}
		} else {
			v94 = int32(45)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))) = uint8(v94)
			v106 = int64(0) - l1
			v107 = v81 + int32(1)
			v108 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 64, 1))) = uint8(v108)
			v111 = v89 - int32(-64)
			if base.Ui64(int64(2147483648)) <= base.Ui64(v106) {
				v114 = v106
				v117 = v111
				for {
					v122 = v117 - int32(1)
					v124 = base.I64_div_u_s(v114, int64(10))
					v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v114+v124*int64(4294967286)))), 9690384, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))) = uint8(v129)
					if base.Ui64(int64(21474836479)) < base.Ui64(v114) {
						v114 = v124
						v117 = v122
						continue
					} else {
						break
					}
					break
				}
				if base.Ui64(v114) < base.Ui64(int64(10)) {
					v166 = v122
				} else {
					v135 = v124
					v138 = v122
					v145 = base.I32_wrap_i64(v135)
					v146 = v138
					for {
						v151 = v146 - int32(1)
						v153 = base.I32_div_u_s(v145, int32(10))
						v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v153*int32(246)+v145)&int32(255))), 9690384, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 1))) = uint8(v159)
						if base.Ui32(int32(9)) < base.Ui32(v145) {
							v145 = v153
							v146 = v151
							continue
						} else {
							break
						}
						break
					}
					v166 = v151
				}
			} else {
				v135 = v106
				v138 = v111
				v145 = base.I32_wrap_i64(v135)
				v146 = v138
				for {
					v151 = v146 - int32(1)
					v153 = base.I32_div_u_s(v145, int32(10))
					v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v153*int32(246)+v145)&int32(255))), 9690384, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 1))) = uint8(v159)
					if base.Ui32(int32(9)) < base.Ui32(v145) {
						v145 = v153
						v146 = v151
						continue
					} else {
						break
					}
					break
				}
				v166 = v151
			}
			v174 = v107 - int32(1)
			v175 = v166
			for {
				v179 = int32(1)
				v180 = v174 + v179
				v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 1))) = uint8(v181)
				if v181 != 0 {
					v174 = v180
					v175 = v175 + v179
					continue
				} else {
					break
				}
				break
			}
			v187 = v180
		}
		v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v187 - v192
		v196 = v73
		return v196
	} else {
		v17 = int32(1)
		v21 = v13&int32(-8) + int32(8)
		if base.Ui32(v21) <= base.Ui32(v13) {
			v196 = v17
			return v196
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
			v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
			if v25 == int32(1) {
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 17, 1))))
				v30 = int32(16)
				v34 = F_my_realloc(m, v28, v21, v29<<(uint(v30)%32)|v30)
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return int32(0)
				} else {
					if v34 != 0 {
						v58 = v34
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v21
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v58
						v66 = v58
						v73 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v11+int32(22))), 0, 1))) = uint8(v73)
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v81 = v79 + v80
						v87 = m.G0
						v89 = v87 - int32(80)
						if int64(0) <= l1 {
							if l1 != int64(0) {
								v106 = l1
								v107 = v81
								v108 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 64, 1))) = uint8(v108)
								v111 = v89 - int32(-64)
								if base.Ui64(int64(2147483648)) <= base.Ui64(v106) {
									v114 = v106
									v117 = v111
									for {
										v122 = v117 - int32(1)
										v124 = base.I64_div_u_s(v114, int64(10))
										v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v114+v124*int64(4294967286)))), 9690384, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))) = uint8(v129)
										if base.Ui64(int64(21474836479)) < base.Ui64(v114) {
											v114 = v124
											v117 = v122
											continue
										} else {
											break
										}
										break
									}
									if base.Ui64(v114) < base.Ui64(int64(10)) {
										v166 = v122
									} else {
										v135 = v124
										v138 = v122
										v145 = base.I32_wrap_i64(v135)
										v146 = v138
										for {
											v151 = v146 - int32(1)
											v153 = base.I32_div_u_s(v145, int32(10))
											v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v153*int32(246)+v145)&int32(255))), 9690384, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 1))) = uint8(v159)
											if base.Ui32(int32(9)) < base.Ui32(v145) {
												v145 = v153
												v146 = v151
												continue
											} else {
												break
											}
											break
										}
										v166 = v151
									}
								} else {
									v135 = v106
									v138 = v111
									v145 = base.I32_wrap_i64(v135)
									v146 = v138
									for {
										v151 = v146 - int32(1)
										v153 = base.I32_div_u_s(v145, int32(10))
										v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v153*int32(246)+v145)&int32(255))), 9690384, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 1))) = uint8(v159)
										if base.Ui32(int32(9)) < base.Ui32(v145) {
											v145 = v153
											v146 = v151
											continue
										} else {
											break
										}
										break
									}
									v166 = v151
								}
								v174 = v107 - int32(1)
								v175 = v166
								for {
									v179 = int32(1)
									v180 = v174 + v179
									v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 1))) = uint8(v181)
									if v181 != 0 {
										v174 = v180
										v175 = v175 + v179
										continue
									} else {
										break
									}
									break
								}
								v187 = v180
							} else {
								v102 = int32(48)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 2))) = uint16(v102)
								v187 = v81 + int32(1)
							}
						} else {
							v94 = int32(45)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))) = uint8(v94)
							v106 = int64(0) - l1
							v107 = v81 + int32(1)
							v108 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 64, 1))) = uint8(v108)
							v111 = v89 - int32(-64)
							if base.Ui64(int64(2147483648)) <= base.Ui64(v106) {
								v114 = v106
								v117 = v111
								for {
									v122 = v117 - int32(1)
									v124 = base.I64_div_u_s(v114, int64(10))
									v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v114+v124*int64(4294967286)))), 9690384, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))) = uint8(v129)
									if base.Ui64(int64(21474836479)) < base.Ui64(v114) {
										v114 = v124
										v117 = v122
										continue
									} else {
										break
									}
									break
								}
								if base.Ui64(v114) < base.Ui64(int64(10)) {
									v166 = v122
								} else {
									v135 = v124
									v138 = v122
									v145 = base.I32_wrap_i64(v135)
									v146 = v138
									for {
										v151 = v146 - int32(1)
										v153 = base.I32_div_u_s(v145, int32(10))
										v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v153*int32(246)+v145)&int32(255))), 9690384, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 1))) = uint8(v159)
										if base.Ui32(int32(9)) < base.Ui32(v145) {
											v145 = v153
											v146 = v151
											continue
										} else {
											break
										}
										break
									}
									v166 = v151
								}
							} else {
								v135 = v106
								v138 = v111
								v145 = base.I32_wrap_i64(v135)
								v146 = v138
								for {
									v151 = v146 - int32(1)
									v153 = base.I32_div_u_s(v145, int32(10))
									v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v153*int32(246)+v145)&int32(255))), 9690384, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 1))) = uint8(v159)
									if base.Ui32(int32(9)) < base.Ui32(v145) {
										v145 = v153
										v146 = v151
										continue
									} else {
										break
									}
									break
								}
								v166 = v151
							}
							v174 = v107 - int32(1)
							v175 = v166
							for {
								v179 = int32(1)
								v180 = v174 + v179
								v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 1))) = uint8(v181)
								if v181 != 0 {
									v174 = v180
									v175 = v175 + v179
									continue
								} else {
									break
								}
								break
							}
							v187 = v180
						}
						v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v187 - v192
						v196 = v73
					} else {
						v196 = v17
					}
					return v196
				}
			} else {
				v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 17, 1))))
				v39 = int32(16)
				v43 = F_my_malloc(m, v21, v38<<(uint(v39)%32)|v39)
				mBase = m.M
				v44 = m.ExcPending
				if v44 != 0 {
					return int32(0)
				} else {
					if v43 == int32(0) {
						v196 = v17
					} else {
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if v48 != 0 {
							if v48 != 0 {
								v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								base.MemoryCopy(m, v43, v49, v48)
							} else {
							}
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v52 = v51
						} else {
							v52 = int32(0)
						}
						v54 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+v43)), 0, 1))) = uint8(v54)
						v56 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v56)
						v58 = v43
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v21
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v58
						v66 = v58
						v73 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v11+int32(22))), 0, 1))) = uint8(v73)
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v81 = v79 + v80
						v87 = m.G0
						v89 = v87 - int32(80)
						if int64(0) <= l1 {
							if l1 != int64(0) {
								v106 = l1
								v107 = v81
								v108 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 64, 1))) = uint8(v108)
								v111 = v89 - int32(-64)
								if base.Ui64(int64(2147483648)) <= base.Ui64(v106) {
									v114 = v106
									v117 = v111
									for {
										v122 = v117 - int32(1)
										v124 = base.I64_div_u_s(v114, int64(10))
										v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v114+v124*int64(4294967286)))), 9690384, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))) = uint8(v129)
										if base.Ui64(int64(21474836479)) < base.Ui64(v114) {
											v114 = v124
											v117 = v122
											continue
										} else {
											break
										}
										break
									}
									if base.Ui64(v114) < base.Ui64(int64(10)) {
										v166 = v122
									} else {
										v135 = v124
										v138 = v122
										v145 = base.I32_wrap_i64(v135)
										v146 = v138
										for {
											v151 = v146 - int32(1)
											v153 = base.I32_div_u_s(v145, int32(10))
											v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v153*int32(246)+v145)&int32(255))), 9690384, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 1))) = uint8(v159)
											if base.Ui32(int32(9)) < base.Ui32(v145) {
												v145 = v153
												v146 = v151
												continue
											} else {
												break
											}
											break
										}
										v166 = v151
									}
								} else {
									v135 = v106
									v138 = v111
									v145 = base.I32_wrap_i64(v135)
									v146 = v138
									for {
										v151 = v146 - int32(1)
										v153 = base.I32_div_u_s(v145, int32(10))
										v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v153*int32(246)+v145)&int32(255))), 9690384, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 1))) = uint8(v159)
										if base.Ui32(int32(9)) < base.Ui32(v145) {
											v145 = v153
											v146 = v151
											continue
										} else {
											break
										}
										break
									}
									v166 = v151
								}
								v174 = v107 - int32(1)
								v175 = v166
								for {
									v179 = int32(1)
									v180 = v174 + v179
									v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 1))) = uint8(v181)
									if v181 != 0 {
										v174 = v180
										v175 = v175 + v179
										continue
									} else {
										break
									}
									break
								}
								v187 = v180
							} else {
								v102 = int32(48)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 2))) = uint16(v102)
								v187 = v81 + int32(1)
							}
						} else {
							v94 = int32(45)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))) = uint8(v94)
							v106 = int64(0) - l1
							v107 = v81 + int32(1)
							v108 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 64, 1))) = uint8(v108)
							v111 = v89 - int32(-64)
							if base.Ui64(int64(2147483648)) <= base.Ui64(v106) {
								v114 = v106
								v117 = v111
								for {
									v122 = v117 - int32(1)
									v124 = base.I64_div_u_s(v114, int64(10))
									v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v114+v124*int64(4294967286)))), 9690384, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))) = uint8(v129)
									if base.Ui64(int64(21474836479)) < base.Ui64(v114) {
										v114 = v124
										v117 = v122
										continue
									} else {
										break
									}
									break
								}
								if base.Ui64(v114) < base.Ui64(int64(10)) {
									v166 = v122
								} else {
									v135 = v124
									v138 = v122
									v145 = base.I32_wrap_i64(v135)
									v146 = v138
									for {
										v151 = v146 - int32(1)
										v153 = base.I32_div_u_s(v145, int32(10))
										v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v153*int32(246)+v145)&int32(255))), 9690384, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 1))) = uint8(v159)
										if base.Ui32(int32(9)) < base.Ui32(v145) {
											v145 = v153
											v146 = v151
											continue
										} else {
											break
										}
										break
									}
									v166 = v151
								}
							} else {
								v135 = v106
								v138 = v111
								v145 = base.I32_wrap_i64(v135)
								v146 = v138
								for {
									v151 = v146 - int32(1)
									v153 = base.I32_div_u_s(v145, int32(10))
									v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v153*int32(246)+v145)&int32(255))), 9690384, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 1))) = uint8(v159)
									if base.Ui32(int32(9)) < base.Ui32(v145) {
										v145 = v153
										v146 = v151
										continue
									} else {
										break
									}
									break
								}
								v166 = v151
							}
							v174 = v107 - int32(1)
							v175 = v166
							for {
								v179 = int32(1)
								v180 = v174 + v179
								v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 1))) = uint8(v181)
								if v181 != 0 {
									v174 = v180
									v175 = v175 + v179
									continue
								} else {
									break
								}
								break
							}
							v187 = v180
						}
						v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v187 - v192
						v196 = v73
					}
					return v196
				}
			}
		}
	}
}
func F__ZN13Binary_string6shrinkEm(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
	if v7 != int32(1) {
		return
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if base.Ui32(v10) <= base.Ui32(l1&int32(-8)+int32(8)) {
			return
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 17, 1))))
			v22 = F_my_realloc(m, v18, l1, v19<<(uint(int32(16))%32))
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v22
				return
			}
		}
	}
}
func F__ZN13Binary_string7set_hexEy(m *base.Module, l0 int32, l1 int64) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v107 int64
	_ = v107
	var v108 int64
	_ = v108
	var v110 int32
	_ = v110
	var v119 int32
	_ = v119
	var v120 int64
	_ = v120
	var v125 int32
	_ = v125
	var v129 int64
	_ = v129
	var v131 int32
	_ = v131
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v154 int32
	_ = v154
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v169 int32
	_ = v169
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v196 int32
	_ = v196
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v215 int32
	_ = v215
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v7) <= base.Ui32(int32(64)) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
		v12 = int32(1)
		v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
		if v13 == v12 {
			v16 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v16)
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			F_my_free(m, v18)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return int32(0)
			} else {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
				v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 17, 1))))
				v26 = int32(16)
				v31 = F_my_malloc(m, int32(72), v25<<(uint(v26)%32)|v26)
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v31
					if v31 == int32(0) {
						v215 = v12
					} else {
						v36 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v36)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(72)
						v40 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))) = uint8(v40)
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v48 = int32(16)
						v56 = m.G0
						v58 = v56 - int32(80)
						if l1 == int64(0) {
							v88 = int32(48)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 2))) = uint16(v88)
							v207 = v47 + int32(1)
						} else {
							v93 = int32(9690384)
							v101 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 64, 1))) = uint8(v101)
							v104 = v58 - int32(-64)
							if base.Ui64(int64(2147483648)) <= base.Ui64(l1) {
								v107 = base.I64_extend_i32_u(v48)
								v108 = l1
								v110 = v104
								for {
									v119 = v110 - int32(1)
									v120 = base.I64_div_u_s(v108, v107)
									v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+base.I32_wrap_i64(v108-v120*v107))), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 1))) = uint8(v125)
									if base.Ui64(int64(2147483647)) < base.Ui64(v120) {
										v108 = v120
										v110 = v119
										continue
									} else {
										break
									}
									break
								}
								v129 = v120
								v131 = v119
							} else {
								v129 = l1
								v131 = v104
							}
							v144 = base.I32_wrap_i64(v129)
							v146 = v131 + int32(1)
							for {
								v154 = base.I32_div_u_s(v144, v48)
								v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+(v144-v154*v48)&int32(255))), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146-int32(2))), 0, 1))) = uint8(v160)
								v163 = v146 - int32(1)
								if base.Ui32(v48) <= base.Ui32(v144) {
									v144 = v154
									v146 = v163
									continue
								} else {
									break
								}
								break
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))) = uint8(v160)
							if v160 != 0 {
								v169 = int32(0)
								for {
									v178 = int32(1)
									v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169+v163)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v169+v178)), 0, 1))) = uint8(v181)
									v184 = v169 + v178
									if v181 != 0 {
										v169 = v184
										continue
									} else {
										break
									}
									break
								}
								v196 = v47 + v184
							} else {
								v196 = v47
							}
							v207 = v196
						}
						if v207 == int32(0) {
							v215 = int32(1)
						} else {
							v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v207 - v210
							v215 = int32(0)
						}
					}
					return v215
				}
			}
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
			v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 17, 1))))
			v26 = int32(16)
			v31 = F_my_malloc(m, int32(72), v25<<(uint(v26)%32)|v26)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v31
				if v31 == int32(0) {
					v215 = v12
				} else {
					v36 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v36)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(72)
					v40 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))) = uint8(v40)
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v48 = int32(16)
					v56 = m.G0
					v58 = v56 - int32(80)
					if l1 == int64(0) {
						v88 = int32(48)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 2))) = uint16(v88)
						v207 = v47 + int32(1)
					} else {
						v93 = int32(9690384)
						v101 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 64, 1))) = uint8(v101)
						v104 = v58 - int32(-64)
						if base.Ui64(int64(2147483648)) <= base.Ui64(l1) {
							v107 = base.I64_extend_i32_u(v48)
							v108 = l1
							v110 = v104
							for {
								v119 = v110 - int32(1)
								v120 = base.I64_div_u_s(v108, v107)
								v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+base.I32_wrap_i64(v108-v120*v107))), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 1))) = uint8(v125)
								if base.Ui64(int64(2147483647)) < base.Ui64(v120) {
									v108 = v120
									v110 = v119
									continue
								} else {
									break
								}
								break
							}
							v129 = v120
							v131 = v119
						} else {
							v129 = l1
							v131 = v104
						}
						v144 = base.I32_wrap_i64(v129)
						v146 = v131 + int32(1)
						for {
							v154 = base.I32_div_u_s(v144, v48)
							v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+(v144-v154*v48)&int32(255))), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146-int32(2))), 0, 1))) = uint8(v160)
							v163 = v146 - int32(1)
							if base.Ui32(v48) <= base.Ui32(v144) {
								v144 = v154
								v146 = v163
								continue
							} else {
								break
							}
							break
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))) = uint8(v160)
						if v160 != 0 {
							v169 = int32(0)
							for {
								v178 = int32(1)
								v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169+v163)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v169+v178)), 0, 1))) = uint8(v181)
								v184 = v169 + v178
								if v181 != 0 {
									v169 = v184
									continue
								} else {
									break
								}
								break
							}
							v196 = v47 + v184
						} else {
							v196 = v47
						}
						v207 = v196
					}
					if v207 == int32(0) {
						v215 = int32(1)
					} else {
						v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v207 - v210
						v215 = int32(0)
					}
				}
				return v215
			}
		}
	} else {
		v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v48 = int32(16)
		v56 = m.G0
		v58 = v56 - int32(80)
		if l1 == int64(0) {
			v88 = int32(48)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 2))) = uint16(v88)
			v207 = v47 + int32(1)
		} else {
			v93 = int32(9690384)
			v101 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 64, 1))) = uint8(v101)
			v104 = v58 - int32(-64)
			if base.Ui64(int64(2147483648)) <= base.Ui64(l1) {
				v107 = base.I64_extend_i32_u(v48)
				v108 = l1
				v110 = v104
				for {
					v119 = v110 - int32(1)
					v120 = base.I64_div_u_s(v108, v107)
					v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+base.I32_wrap_i64(v108-v120*v107))), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 1))) = uint8(v125)
					if base.Ui64(int64(2147483647)) < base.Ui64(v120) {
						v108 = v120
						v110 = v119
						continue
					} else {
						break
					}
					break
				}
				v129 = v120
				v131 = v119
			} else {
				v129 = l1
				v131 = v104
			}
			v144 = base.I32_wrap_i64(v129)
			v146 = v131 + int32(1)
			for {
				v154 = base.I32_div_u_s(v144, v48)
				v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+(v144-v154*v48)&int32(255))), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146-int32(2))), 0, 1))) = uint8(v160)
				v163 = v146 - int32(1)
				if base.Ui32(v48) <= base.Ui32(v144) {
					v144 = v154
					v146 = v163
					continue
				} else {
					break
				}
				break
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))) = uint8(v160)
			if v160 != 0 {
				v169 = int32(0)
				for {
					v178 = int32(1)
					v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169+v163)), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v169+v178)), 0, 1))) = uint8(v181)
					v184 = v169 + v178
					if v181 != 0 {
						v169 = v184
						continue
					} else {
						break
					}
					break
				}
				v196 = v47 + v184
			} else {
				v196 = v47
			}
			v207 = v196
		}
		if v207 == int32(0) {
			v215 = int32(1)
		} else {
			v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v207 - v210
			v215 = int32(0)
		}
		return v215
	}
}
