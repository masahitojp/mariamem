package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_TLSX_GetRequestSize(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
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
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v173 int32
	_ = v173
	var v179 int32
	_ = v179
	v4 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))) = uint16(v4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))) = uint8(v4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8))) = int64(0)
	if l0 == v4 {
		v179 = v4
	} else {
		v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
		if v18 == int32(3) {
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
			if v22 != 0 {
				v24 = int32(1)
			} else {
				v24 = int32(0)
			}
		} else {
			v24 = int32(0)
		}
		if v24 == int32(0) {
			v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
			if v27 != int32(254) {
				v179 = v4
			} else {
				if l1 == int32(1) {
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					if v32 != 0 {
						v35 = v32
					} else {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 116, 4)))
						v35 = v34
					}
					v36 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 2, 2))))
					if v36 == int32(0) {
						v39 = int32(32)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 17, 1))) = uint8(v39)
					} else {
					}
					v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
					if v42 == int32(3) {
						v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
						if base.Ui32(int32(2)) < base.Ui32(v46) {
							v50 = int32(1)
						} else {
							v50 = int32(0)
						}
					} else {
						v50 = int32(0)
					}
					if v50 == int32(0) {
						v53 = int32(8)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 21, 1))) = uint8(v53)
						v56 = int32(136)
					} else {
						v56 = int32(128)
					}
					v57 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 14, 2))) = uint16(v57)
					v60 = v8 + int32(14)
					v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
					v62 = int32(3)
					v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 1, 1))))
					if base.B2i32(v61 == v62)&base.B2i32(base.Ui32(v62) < base.Ui32(v64)) == int32(0) {
						v70 = int32(8)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 22, 1))) = uint8(v70)
					} else {
					}
					v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(494))), 0, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 2))) = uint16(v74)
					v77 = v8 + int32(12)
					v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))))
					v79 = int32(3)
					v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 1, 1))))
					if base.B2i32(v78 == v79)&base.B2i32(base.Ui32(v79) < base.Ui32(v81)) == int32(0) {
						v116 = v56
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 21, 1))) = uint8(v116)
					} else {
						v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4532, 4)))
						if v87 != 0 {
						} else {
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 68, 4)))
							if v89 == int32(0) {
								v116 = v56
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 21, 1))) = uint8(v116)
							} else {
							}
						}
					}
				} else {
					if l1 != int32(13) {
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8))) = int64(-1)
						v96 = int32(255)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))) = uint8(v96)
						v98 = int32(223)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 17, 1))) = uint8(v98)
						v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
						if v100&int32(3) == int32(0) {
							v105 = int32(127)
							v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4528, 4)))
							if v106 != 0 {
								v116 = v105
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 21, 1))) = uint8(v116)
							} else {
								v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 64, 4)))
								if v108 != 0 {
									v116 = v105
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 21, 1))) = uint8(v116)
								} else {
									v110 = int32(127)
									v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4532, 4)))
									if v111 != 0 {
										v116 = v110
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 21, 1))) = uint8(v116)
									} else {
										v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 68, 4)))
										if v113 == int32(0) {
										} else {
											v116 = v110
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 21, 1))) = uint8(v116)
										}
									}
								}
							}
						} else {
							v110 = int32(127)
							v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4532, 4)))
							if v111 != 0 {
								v116 = v110
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 21, 1))) = uint8(v116)
							} else {
								v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 68, 4)))
								if v113 == int32(0) {
								} else {
									v116 = v110
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 21, 1))) = uint8(v116)
								}
							}
						}
					}
				}
				v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
				if v119 != 0 {
					v124 = F_TLSX_GetSize(m, v119, v8+int32(16), l1, v8+int32(30))
					mBase = m.M
					if v124 != 0 {
						v179 = v124
					} else {
						v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						if v126 == int32(0) {
							if l1 != int32(1) {
								v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
								v165 = v164
							} else {
								v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 809, 1))))
								if v140&int32(64) == int32(0) {
									v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
									v165 = v164
								} else {
									v145 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 10, 2))) = uint16(v145)
									v148 = v8 + int32(10)
									v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))))
									v150 = int32(3)
									v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 1, 1))))
									if base.B2i32(v149 == v150)&base.B2i32(base.Ui32(v150) < base.Ui32(v152)) != 0 {
										v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
										if v156&int32(64) == int32(0) {
											v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
											v165 = v164
										} else {
											v161 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
											v165 = v161 + int32(4)
										}
									} else {
										v161 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
										v165 = v161 + int32(4)
									}
								}
							}
							v166 = int32(0)
							v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							if v165&int32(65535) != 0 {
								v173 = v165 + int32(2)
							} else {
								v173 = v166
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v167 + v173&int32(65535)
							v179 = v166
						} else {
							v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 344, 4)))
							if v129 == int32(0) {
								if l1 != int32(1) {
									v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
									v165 = v164
								} else {
									v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 809, 1))))
									if v140&int32(64) == int32(0) {
										v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
										v165 = v164
									} else {
										v145 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 10, 2))) = uint16(v145)
										v148 = v8 + int32(10)
										v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))))
										v150 = int32(3)
										v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 1, 1))))
										if base.B2i32(v149 == v150)&base.B2i32(base.Ui32(v150) < base.Ui32(v152)) != 0 {
											v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
											if v156&int32(64) == int32(0) {
												v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
												v165 = v164
											} else {
												v161 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
												v165 = v161 + int32(4)
											}
										} else {
											v161 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
											v165 = v161 + int32(4)
										}
									}
								}
								v166 = int32(0)
								v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
								if v165&int32(65535) != 0 {
									v173 = v165 + int32(2)
								} else {
									v173 = v166
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v167 + v173&int32(65535)
								v179 = v166
							} else {
								v136 = F_TLSX_GetSize(m, v129, v8+int32(16), l1, v8+int32(30))
								mBase = m.M
								if v136 != 0 {
									v179 = v136
								} else {
									if l1 != int32(1) {
										v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
										v165 = v164
									} else {
										v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 809, 1))))
										if v140&int32(64) == int32(0) {
											v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
											v165 = v164
										} else {
											v145 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 10, 2))) = uint16(v145)
											v148 = v8 + int32(10)
											v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))))
											v150 = int32(3)
											v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 1, 1))))
											if base.B2i32(v149 == v150)&base.B2i32(base.Ui32(v150) < base.Ui32(v152)) != 0 {
												v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
												if v156&int32(64) == int32(0) {
													v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
													v165 = v164
												} else {
													v161 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
													v165 = v161 + int32(4)
												}
											} else {
												v161 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
												v165 = v161 + int32(4)
											}
										}
									}
									v166 = int32(0)
									v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
									if v165&int32(65535) != 0 {
										v173 = v165 + int32(2)
									} else {
										v173 = v166
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v167 + v173&int32(65535)
									v179 = v166
								}
							}
						}
					}
				} else {
					v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					if v126 == int32(0) {
						if l1 != int32(1) {
							v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
							v165 = v164
						} else {
							v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 809, 1))))
							if v140&int32(64) == int32(0) {
								v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
								v165 = v164
							} else {
								v145 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 10, 2))) = uint16(v145)
								v148 = v8 + int32(10)
								v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))))
								v150 = int32(3)
								v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 1, 1))))
								if base.B2i32(v149 == v150)&base.B2i32(base.Ui32(v150) < base.Ui32(v152)) != 0 {
									v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
									if v156&int32(64) == int32(0) {
										v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
										v165 = v164
									} else {
										v161 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
										v165 = v161 + int32(4)
									}
								} else {
									v161 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
									v165 = v161 + int32(4)
								}
							}
						}
						v166 = int32(0)
						v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						if v165&int32(65535) != 0 {
							v173 = v165 + int32(2)
						} else {
							v173 = v166
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v167 + v173&int32(65535)
						v179 = v166
					} else {
						v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 344, 4)))
						if v129 == int32(0) {
							if l1 != int32(1) {
								v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
								v165 = v164
							} else {
								v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 809, 1))))
								if v140&int32(64) == int32(0) {
									v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
									v165 = v164
								} else {
									v145 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 10, 2))) = uint16(v145)
									v148 = v8 + int32(10)
									v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))))
									v150 = int32(3)
									v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 1, 1))))
									if base.B2i32(v149 == v150)&base.B2i32(base.Ui32(v150) < base.Ui32(v152)) != 0 {
										v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
										if v156&int32(64) == int32(0) {
											v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
											v165 = v164
										} else {
											v161 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
											v165 = v161 + int32(4)
										}
									} else {
										v161 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
										v165 = v161 + int32(4)
									}
								}
							}
							v166 = int32(0)
							v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							if v165&int32(65535) != 0 {
								v173 = v165 + int32(2)
							} else {
								v173 = v166
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v167 + v173&int32(65535)
							v179 = v166
						} else {
							v136 = F_TLSX_GetSize(m, v129, v8+int32(16), l1, v8+int32(30))
							mBase = m.M
							if v136 != 0 {
								v179 = v136
							} else {
								if l1 != int32(1) {
									v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
									v165 = v164
								} else {
									v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 809, 1))))
									if v140&int32(64) == int32(0) {
										v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
										v165 = v164
									} else {
										v145 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 10, 2))) = uint16(v145)
										v148 = v8 + int32(10)
										v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))))
										v150 = int32(3)
										v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 1, 1))))
										if base.B2i32(v149 == v150)&base.B2i32(base.Ui32(v150) < base.Ui32(v152)) != 0 {
											v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
											if v156&int32(64) == int32(0) {
												v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
												v165 = v164
											} else {
												v161 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
												v165 = v161 + int32(4)
											}
										} else {
											v161 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
											v165 = v161 + int32(4)
										}
									}
								}
								v166 = int32(0)
								v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
								if v165&int32(65535) != 0 {
									v173 = v165 + int32(2)
								} else {
									v173 = v166
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v167 + v173&int32(65535)
								v179 = v166
							}
						}
					}
				}
			}
		} else {
			if l1 == int32(1) {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				if v32 != 0 {
					v35 = v32
				} else {
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 116, 4)))
					v35 = v34
				}
				v36 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 2, 2))))
				if v36 == int32(0) {
					v39 = int32(32)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 17, 1))) = uint8(v39)
				} else {
				}
				v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
				if v42 == int32(3) {
					v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
					if base.Ui32(int32(2)) < base.Ui32(v46) {
						v50 = int32(1)
					} else {
						v50 = int32(0)
					}
				} else {
					v50 = int32(0)
				}
				if v50 == int32(0) {
					v53 = int32(8)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 21, 1))) = uint8(v53)
					v56 = int32(136)
				} else {
					v56 = int32(128)
				}
				v57 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 14, 2))) = uint16(v57)
				v60 = v8 + int32(14)
				v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
				v62 = int32(3)
				v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 1, 1))))
				if base.B2i32(v61 == v62)&base.B2i32(base.Ui32(v62) < base.Ui32(v64)) == int32(0) {
					v70 = int32(8)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 22, 1))) = uint8(v70)
				} else {
				}
				v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(494))), 0, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 2))) = uint16(v74)
				v77 = v8 + int32(12)
				v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))))
				v79 = int32(3)
				v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 1, 1))))
				if base.B2i32(v78 == v79)&base.B2i32(base.Ui32(v79) < base.Ui32(v81)) == int32(0) {
					v116 = v56
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 21, 1))) = uint8(v116)
				} else {
					v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4532, 4)))
					if v87 != 0 {
					} else {
						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 68, 4)))
						if v89 == int32(0) {
							v116 = v56
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 21, 1))) = uint8(v116)
						} else {
						}
					}
				}
			} else {
				if l1 != int32(13) {
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8))) = int64(-1)
					v96 = int32(255)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))) = uint8(v96)
					v98 = int32(223)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 17, 1))) = uint8(v98)
					v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
					if v100&int32(3) == int32(0) {
						v105 = int32(127)
						v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4528, 4)))
						if v106 != 0 {
							v116 = v105
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 21, 1))) = uint8(v116)
						} else {
							v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 64, 4)))
							if v108 != 0 {
								v116 = v105
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 21, 1))) = uint8(v116)
							} else {
								v110 = int32(127)
								v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4532, 4)))
								if v111 != 0 {
									v116 = v110
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 21, 1))) = uint8(v116)
								} else {
									v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 68, 4)))
									if v113 == int32(0) {
									} else {
										v116 = v110
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 21, 1))) = uint8(v116)
									}
								}
							}
						}
					} else {
						v110 = int32(127)
						v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4532, 4)))
						if v111 != 0 {
							v116 = v110
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 21, 1))) = uint8(v116)
						} else {
							v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 68, 4)))
							if v113 == int32(0) {
							} else {
								v116 = v110
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 21, 1))) = uint8(v116)
							}
						}
					}
				}
			}
			v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
			if v119 != 0 {
				v124 = F_TLSX_GetSize(m, v119, v8+int32(16), l1, v8+int32(30))
				mBase = m.M
				if v124 != 0 {
					v179 = v124
				} else {
					v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					if v126 == int32(0) {
						if l1 != int32(1) {
							v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
							v165 = v164
						} else {
							v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 809, 1))))
							if v140&int32(64) == int32(0) {
								v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
								v165 = v164
							} else {
								v145 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 10, 2))) = uint16(v145)
								v148 = v8 + int32(10)
								v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))))
								v150 = int32(3)
								v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 1, 1))))
								if base.B2i32(v149 == v150)&base.B2i32(base.Ui32(v150) < base.Ui32(v152)) != 0 {
									v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
									if v156&int32(64) == int32(0) {
										v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
										v165 = v164
									} else {
										v161 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
										v165 = v161 + int32(4)
									}
								} else {
									v161 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
									v165 = v161 + int32(4)
								}
							}
						}
						v166 = int32(0)
						v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						if v165&int32(65535) != 0 {
							v173 = v165 + int32(2)
						} else {
							v173 = v166
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v167 + v173&int32(65535)
						v179 = v166
					} else {
						v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 344, 4)))
						if v129 == int32(0) {
							if l1 != int32(1) {
								v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
								v165 = v164
							} else {
								v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 809, 1))))
								if v140&int32(64) == int32(0) {
									v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
									v165 = v164
								} else {
									v145 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 10, 2))) = uint16(v145)
									v148 = v8 + int32(10)
									v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))))
									v150 = int32(3)
									v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 1, 1))))
									if base.B2i32(v149 == v150)&base.B2i32(base.Ui32(v150) < base.Ui32(v152)) != 0 {
										v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
										if v156&int32(64) == int32(0) {
											v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
											v165 = v164
										} else {
											v161 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
											v165 = v161 + int32(4)
										}
									} else {
										v161 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
										v165 = v161 + int32(4)
									}
								}
							}
							v166 = int32(0)
							v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							if v165&int32(65535) != 0 {
								v173 = v165 + int32(2)
							} else {
								v173 = v166
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v167 + v173&int32(65535)
							v179 = v166
						} else {
							v136 = F_TLSX_GetSize(m, v129, v8+int32(16), l1, v8+int32(30))
							mBase = m.M
							if v136 != 0 {
								v179 = v136
							} else {
								if l1 != int32(1) {
									v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
									v165 = v164
								} else {
									v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 809, 1))))
									if v140&int32(64) == int32(0) {
										v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
										v165 = v164
									} else {
										v145 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 10, 2))) = uint16(v145)
										v148 = v8 + int32(10)
										v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))))
										v150 = int32(3)
										v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 1, 1))))
										if base.B2i32(v149 == v150)&base.B2i32(base.Ui32(v150) < base.Ui32(v152)) != 0 {
											v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
											if v156&int32(64) == int32(0) {
												v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
												v165 = v164
											} else {
												v161 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
												v165 = v161 + int32(4)
											}
										} else {
											v161 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
											v165 = v161 + int32(4)
										}
									}
								}
								v166 = int32(0)
								v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
								if v165&int32(65535) != 0 {
									v173 = v165 + int32(2)
								} else {
									v173 = v166
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v167 + v173&int32(65535)
								v179 = v166
							}
						}
					}
				}
			} else {
				v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				if v126 == int32(0) {
					if l1 != int32(1) {
						v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
						v165 = v164
					} else {
						v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 809, 1))))
						if v140&int32(64) == int32(0) {
							v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
							v165 = v164
						} else {
							v145 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 10, 2))) = uint16(v145)
							v148 = v8 + int32(10)
							v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))))
							v150 = int32(3)
							v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 1, 1))))
							if base.B2i32(v149 == v150)&base.B2i32(base.Ui32(v150) < base.Ui32(v152)) != 0 {
								v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
								if v156&int32(64) == int32(0) {
									v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
									v165 = v164
								} else {
									v161 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
									v165 = v161 + int32(4)
								}
							} else {
								v161 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
								v165 = v161 + int32(4)
							}
						}
					}
					v166 = int32(0)
					v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					if v165&int32(65535) != 0 {
						v173 = v165 + int32(2)
					} else {
						v173 = v166
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v167 + v173&int32(65535)
					v179 = v166
				} else {
					v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 344, 4)))
					if v129 == int32(0) {
						if l1 != int32(1) {
							v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
							v165 = v164
						} else {
							v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 809, 1))))
							if v140&int32(64) == int32(0) {
								v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
								v165 = v164
							} else {
								v145 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 10, 2))) = uint16(v145)
								v148 = v8 + int32(10)
								v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))))
								v150 = int32(3)
								v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 1, 1))))
								if base.B2i32(v149 == v150)&base.B2i32(base.Ui32(v150) < base.Ui32(v152)) != 0 {
									v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
									if v156&int32(64) == int32(0) {
										v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
										v165 = v164
									} else {
										v161 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
										v165 = v161 + int32(4)
									}
								} else {
									v161 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
									v165 = v161 + int32(4)
								}
							}
						}
						v166 = int32(0)
						v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						if v165&int32(65535) != 0 {
							v173 = v165 + int32(2)
						} else {
							v173 = v166
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v167 + v173&int32(65535)
						v179 = v166
					} else {
						v136 = F_TLSX_GetSize(m, v129, v8+int32(16), l1, v8+int32(30))
						mBase = m.M
						if v136 != 0 {
							v179 = v136
						} else {
							if l1 != int32(1) {
								v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
								v165 = v164
							} else {
								v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 809, 1))))
								if v140&int32(64) == int32(0) {
									v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
									v165 = v164
								} else {
									v145 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 10, 2))) = uint16(v145)
									v148 = v8 + int32(10)
									v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))))
									v150 = int32(3)
									v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 1, 1))))
									if base.B2i32(v149 == v150)&base.B2i32(base.Ui32(v150) < base.Ui32(v152)) != 0 {
										v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
										if v156&int32(64) == int32(0) {
											v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
											v165 = v164
										} else {
											v161 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
											v165 = v161 + int32(4)
										}
									} else {
										v161 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 2))))
										v165 = v161 + int32(4)
									}
								}
							}
							v166 = int32(0)
							v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							if v165&int32(65535) != 0 {
								v173 = v165 + int32(2)
							} else {
								v173 = v166
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v167 + v173&int32(65535)
							v179 = v166
						}
					}
				}
			}
		}
	}
	m.G0 = v8 + int32(32)
	return v179
}
func F_TLSX_SignatureAlgorithms_New(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v2 = l1
	v6 = v2 + int32(8)
	v7 = F_wolfSSL_Malloc(m, v6)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		if v7 != 0 {
			if v6 != 0 {
				base.MemoryFill(m, v7, int32(0), v6)
			} else {
			}
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 2))) = uint16(v2)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = l0
		} else {
		}
		return v7
	}
}
func F_TLSX_SupportedCurve_Preferred(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	v4 = int32(-173)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
	if v5 == int32(0) {
		v45 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v45
L2:
	;
	v8 = v5
	goto L4
L3:
	;
	v45 = v39 & int32(65535)
	goto L1
L4:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	if v11 == int32(10) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
	if v34 == int32(0) {
		v45 = v4
		goto L1
	} else {
		goto L20
	}
L6:
	;
	goto L5
L7:
	;
	if l1 == int32(0) {
		goto L6
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
	if v33 != 0 {
		v8 = v33
		goto L4
	} else {
		goto L19
	}
L10:
	;
	v16 = v8
	goto L11
L11:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	if v19 == int32(0) {
		v45 = v4
		goto L1
	} else {
		goto L13
	}
L12:
	;
	v39 = v22
	goto L3
L13:
	;
	v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 2))))
	if int32(1)<<(uint(v22)%32)&int32(60817408) != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v30 = base.B2i32(base.Ui32(v22) <= base.Ui32(int32(25)))
	goto L16
L15:
	;
	v30 = int32(0)
	goto L16
L16:
	;
	if v30 != 0 {
		v39 = v22
		goto L3
	} else {
		goto L17
	}
L17:
	;
	if v22 != int32(256) {
		v16 = v19
		goto L11
	} else {
		goto L18
	}
L18:
	;
	goto L12
L19:
	;
	v45 = v4
	goto L1
L20:
	;
	v37 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 2))))
	v39 = v37
	goto L3
}
