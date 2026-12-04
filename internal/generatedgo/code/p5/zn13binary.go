package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN13Binary_string12copy_or_moveEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	v8 = l2 + int32(1)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v9 != 0 {
		v12 = base.B2i32(base.Ui32(v8) <= base.Ui32(v9))
	} else {
		v12 = int32(0)
	}
	if v12 == int32(0) {
		v18 = v8&int32(-8) + int32(8)
		if base.Ui32(v18) <= base.Ui32(v8) {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
			if base.Ui32(v18) <= base.Ui32(v9) {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v47 = v23
				v48 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))) = uint8(v48)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l2
				if l2 == int32(0) {
				} else {
					if l2 == int32(0) {
					} else {
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						base.MemoryCopy(m, v57, l1, l2)
					}
				}
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v61 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+l2)), 0, 1))) = uint8(v61)
				return
			} else {
				v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
				if v24 == int32(1) {
					v27 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v27)
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					F_my_free(m, v29)
					mBase = m.M
					v31 = m.ExcPending
					if v31 != 0 {
						return
					} else {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414904, 0, 4)))
						v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 17, 1))))
						v35 = int32(16)
						v39 = F_my_malloc(m, v18, v34<<(uint(v35)%32)|v35)
						mBase = m.M
						v40 = m.ExcPending
						if v40 != 0 {
							return
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v39
							if v39 == int32(0) {
							} else {
								v44 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v44)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v18
								v47 = v39
								v48 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))) = uint8(v48)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l2
								if l2 == int32(0) {
								} else {
									if l2 == int32(0) {
									} else {
										v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										base.MemoryCopy(m, v57, l1, l2)
									}
								}
								v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v61 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+l2)), 0, 1))) = uint8(v61)
							}
							return
						}
					}
				} else {
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414904, 0, 4)))
					v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 17, 1))))
					v35 = int32(16)
					v39 = F_my_malloc(m, v18, v34<<(uint(v35)%32)|v35)
					mBase = m.M
					v40 = m.ExcPending
					if v40 != 0 {
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v39
						if v39 == int32(0) {
						} else {
							v44 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v44)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v18
							v47 = v39
							v48 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))) = uint8(v48)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l2
							if l2 == int32(0) {
							} else {
								if l2 == int32(0) {
								} else {
									v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									base.MemoryCopy(m, v57, l1, l2)
								}
							}
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v61 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+l2)), 0, 1))) = uint8(v61)
						}
						return
					}
				}
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l2
		if l2 == int32(0) {
		} else {
			if l2 == int32(0) {
			} else {
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				base.MemoryCopy(m, v57, l1, l2)
			}
		}
		v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v61 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+l2)), 0, 1))) = uint8(v61)
		return
	}
}
func F__ZN13Binary_string16append_ulonglongEy(m *base.Module, l0 int32, l1 int64) int32 {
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
	var v102 int32
	_ = v102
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
		} else {
		}
		if l1 != int64(0) {
			v108 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 64, 1))) = uint8(v108)
			v111 = v89 - int32(-64)
			if base.Ui64(int64(2147483648)) <= base.Ui64(l1) {
				v114 = l1
				v117 = v111
				for {
					v122 = v117 - int32(1)
					v124 = base.I64_div_u_s(v114, int64(10))
					v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v114+v124*int64(4294967286)))), 9692512, 1))))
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
						v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v153*int32(246)+v145)&int32(255))), 9692512, 1))))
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
				v135 = l1
				v138 = v111
				v145 = base.I32_wrap_i64(v135)
				v146 = v138
				for {
					v151 = v146 - int32(1)
					v153 = base.I32_div_u_s(v145, int32(10))
					v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v153*int32(246)+v145)&int32(255))), 9692512, 1))))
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
			v174 = v81 - int32(1)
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
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414904, 0, 4)))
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
						} else {
						}
						if l1 != int64(0) {
							v108 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 64, 1))) = uint8(v108)
							v111 = v89 - int32(-64)
							if base.Ui64(int64(2147483648)) <= base.Ui64(l1) {
								v114 = l1
								v117 = v111
								for {
									v122 = v117 - int32(1)
									v124 = base.I64_div_u_s(v114, int64(10))
									v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v114+v124*int64(4294967286)))), 9692512, 1))))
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
										v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v153*int32(246)+v145)&int32(255))), 9692512, 1))))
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
								v135 = l1
								v138 = v111
								v145 = base.I32_wrap_i64(v135)
								v146 = v138
								for {
									v151 = v146 - int32(1)
									v153 = base.I32_div_u_s(v145, int32(10))
									v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v153*int32(246)+v145)&int32(255))), 9692512, 1))))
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
							v174 = v81 - int32(1)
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
						} else {
						}
						if l1 != int64(0) {
							v108 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 64, 1))) = uint8(v108)
							v111 = v89 - int32(-64)
							if base.Ui64(int64(2147483648)) <= base.Ui64(l1) {
								v114 = l1
								v117 = v111
								for {
									v122 = v117 - int32(1)
									v124 = base.I64_div_u_s(v114, int64(10))
									v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v114+v124*int64(4294967286)))), 9692512, 1))))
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
										v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v153*int32(246)+v145)&int32(255))), 9692512, 1))))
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
								v135 = l1
								v138 = v111
								v145 = base.I32_wrap_i64(v135)
								v146 = v138
								for {
									v151 = v146 - int32(1)
									v153 = base.I32_div_u_s(v145, int32(10))
									v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v153*int32(246)+v145)&int32(255))), 9692512, 1))))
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
							v174 = v81 - int32(1)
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
