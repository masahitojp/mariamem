package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_handle_ssl_io_error(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v176 int32
	_ = v176
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(236))), 0, 4)))
	v9 = F_wolfSSL_ERR_peek_error(m)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		v14 = v9 & int32(16777215)
		switch v14 - int32(507) {
		case 0, 1, 2, 3:
			v26 = int32(9)
		case 4:
			v26 = int32(12)
		case 5, 6, 7, 8:
			v26 = int32(11)
		default:
			if v14 == int32(306) {
				v26 = int32(20)
			} else {
				if v14 != int32(162) {
					v26 = int32(0)
				} else {
					v26 = int32(9)
				}
			}
		}
		if v26 == int32(10) {
			v31 = int32(0) - v9
			if base.Ui32(v9-int32(1000)) < base.Ui32(int32(9)) {
				v36 = v31
			} else {
				v36 = v9
			}
			if base.Ui32(v9-int32(97)) < base.Ui32(int32(203)) {
				v41 = v31
			} else {
				v41 = v36
			}
			if base.Ui32(v9-int32(301)) < base.Ui32(int32(217)) {
				v46 = v31
			} else {
				v46 = v41
			}
			if v46 == int32(101) {
				F_wc_ClearErrorNodes(m)
				mBase = m.M
				v176 = m.ExcPending
				if v176 != 0 {
					return int32(0)
				} else {
					return int32(1)
				}
			} else {
				v50 = int32(0)
				if v50 < l1 {
					v71 = v50
					v74 = v71
				} else {
					if v8 == int32(0) {
						v74 = int32(-173)
					} else {
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 448, 4)))
						switch v57 + int32(343) {
						case 0:
							v74 = int32(6)
						default:
							v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 814, 1))))
							if v61 == int32(0) {
								v65 = int32(5)
								if v57 == int32(-501) {
									v71 = v65
								} else {
									if v57 == int32(-397) {
										v71 = v65
									} else {
										v71 = v57
									}
								}
								v74 = v71
							} else {
								v74 = int32(6)
							}
						case 16:
							v74 = int32(3)
						case 20:
							v71 = int32(2)
							v74 = v71
						}
					}
				}
				switch v74 - int32(1) {
				case 0:
					v79 = int32(65)
					v80 = m.G1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4))) = v79
					F_wc_ClearErrorNodes(m)
					mBase = m.M
					v176 = m.ExcPending
					if v176 != 0 {
						return int32(0)
					} else {
						return int32(1)
					}
				case 1:
					v83 = int32(0)
					v84 = m.G0
					v86 = v84 - int32(16)
					m.G0 = v86
					if v83 == int32(0) {
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(4294967296)
						v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 4))) = v93
						if v90 == int32(0) {
							v106 = F_poll(m, v86+int32(8), v90)
							mBase = m.M
							if v106 == int32(0) {
								v109 = m.G1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4))) = int32(73)
							} else {
							}
							if v90 == int32(0) {
								v154 = v106
								switch v154 + int32(1) {
								case 0:
									v169 = v154
								case 1:
									v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
									v163 = int32(8)
									v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
									mBase = m.M
									v169 = int32(-1)
								default:
									v169 = int32(0)
								}
								m.G0 = v86 + int32(16)
								return v169
							} else {
								v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459084, 0, 4)))
								if v115 == int32(0) {
									v154 = v106
									switch v154 + int32(1) {
									case 0:
										v169 = v154
									case 1:
										v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
										v163 = int32(8)
										v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
										mBase = m.M
										v169 = int32(-1)
									default:
										v169 = int32(0)
									}
									m.G0 = v86 + int32(16)
									return v169
								} else {
									m.T0[v115].(func(*base.Module))(m)
									mBase = m.M
									v119 = m.ExcPending
									if v119 != 0 {
										return int32(0)
									} else {
										v154 = v106
										switch v154 + int32(1) {
										case 0:
											v169 = v154
										case 1:
											v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
											v163 = int32(8)
											v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
											mBase = m.M
											v169 = int32(-1)
										default:
											v169 = int32(0)
										}
										m.G0 = v86 + int32(16)
										return v169
									}
								}
							}
						} else {
							v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459080, 0, 4)))
							if v98 == int32(0) {
								v106 = F_poll(m, v86+int32(8), v90)
								mBase = m.M
								if v106 == int32(0) {
									v109 = m.G1
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4))) = int32(73)
								} else {
								}
								if v90 == int32(0) {
									v154 = v106
									switch v154 + int32(1) {
									case 0:
										v169 = v154
									case 1:
										v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
										v163 = int32(8)
										v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
										mBase = m.M
										v169 = int32(-1)
									default:
										v169 = int32(0)
									}
									m.G0 = v86 + int32(16)
									return v169
								} else {
									v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459084, 0, 4)))
									if v115 == int32(0) {
										v154 = v106
										switch v154 + int32(1) {
										case 0:
											v169 = v154
										case 1:
											v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
											v163 = int32(8)
											v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
											mBase = m.M
											v169 = int32(-1)
										default:
											v169 = int32(0)
										}
										m.G0 = v86 + int32(16)
										return v169
									} else {
										m.T0[v115].(func(*base.Module))(m)
										mBase = m.M
										v119 = m.ExcPending
										if v119 != 0 {
											return int32(0)
										} else {
											v154 = v106
											switch v154 + int32(1) {
											case 0:
												v169 = v154
											case 1:
												v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
												v163 = int32(8)
												v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
												mBase = m.M
												v169 = int32(-1)
											default:
												v169 = int32(0)
											}
											m.G0 = v86 + int32(16)
											return v169
										}
									}
								}
							} else {
								m.T0[v98].(func(*base.Module))(m)
								mBase = m.M
								v102 = m.ExcPending
								if v102 != 0 {
									return int32(0)
								} else {
									v106 = F_poll(m, v86+int32(8), v90)
									mBase = m.M
									if v106 == int32(0) {
										v109 = m.G1
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4))) = int32(73)
									} else {
									}
									if v90 == int32(0) {
										v154 = v106
										switch v154 + int32(1) {
										case 0:
											v169 = v154
										case 1:
											v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
											v163 = int32(8)
											v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
											mBase = m.M
											v169 = int32(-1)
										default:
											v169 = int32(0)
										}
										m.G0 = v86 + int32(16)
										return v169
									} else {
										v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459084, 0, 4)))
										if v115 == int32(0) {
											v154 = v106
											switch v154 + int32(1) {
											case 0:
												v169 = v154
											case 1:
												v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
												v163 = int32(8)
												v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
												mBase = m.M
												v169 = int32(-1)
											default:
												v169 = int32(0)
											}
											m.G0 = v86 + int32(16)
											return v169
										} else {
											m.T0[v115].(func(*base.Module))(m)
											mBase = m.M
											v119 = m.ExcPending
											if v119 != 0 {
												return int32(0)
											} else {
												v154 = v106
												switch v154 + int32(1) {
												case 0:
													v169 = v154
												case 1:
													v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
													v163 = int32(8)
													v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
													mBase = m.M
													v169 = int32(-1)
												default:
													v169 = int32(0)
												}
												m.G0 = v86 + int32(16)
												return v169
											}
										}
									}
								}
							}
						}
					} else {
						v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(0)
						v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 4))) = v123
						if base.Ui32(v83) <= base.Ui32(int32(2)) {
							v127 = int32(2)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 12, 2))) = uint16(v127)
						} else {
						}
						if v120 == int32(0) {
							v140 = F_poll(m, v86+int32(8), v120)
							mBase = m.M
							if v140 == int32(0) {
								v143 = m.G1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = int32(73)
							} else {
							}
							if v120 == int32(0) {
								v154 = v140
								switch v154 + int32(1) {
								case 0:
									v169 = v154
								case 1:
									v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
									v163 = int32(8)
									v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
									mBase = m.M
									v169 = int32(-1)
								default:
									v169 = int32(0)
								}
								m.G0 = v86 + int32(16)
								return v169
							} else {
								v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459084, 0, 4)))
								if v149 == int32(0) {
									v154 = v140
									switch v154 + int32(1) {
									case 0:
										v169 = v154
									case 1:
										v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
										v163 = int32(8)
										v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
										mBase = m.M
										v169 = int32(-1)
									default:
										v169 = int32(0)
									}
									m.G0 = v86 + int32(16)
									return v169
								} else {
									m.T0[v149].(func(*base.Module))(m)
									mBase = m.M
									v153 = m.ExcPending
									if v153 != 0 {
										return int32(0)
									} else {
										v154 = v140
										switch v154 + int32(1) {
										case 0:
											v169 = v154
										case 1:
											v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
											v163 = int32(8)
											v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
											mBase = m.M
											v169 = int32(-1)
										default:
											v169 = int32(0)
										}
										m.G0 = v86 + int32(16)
										return v169
									}
								}
							}
						} else {
							v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459080, 0, 4)))
							if v132 == int32(0) {
								v140 = F_poll(m, v86+int32(8), v120)
								mBase = m.M
								if v140 == int32(0) {
									v143 = m.G1
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = int32(73)
								} else {
								}
								if v120 == int32(0) {
									v154 = v140
									switch v154 + int32(1) {
									case 0:
										v169 = v154
									case 1:
										v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
										v163 = int32(8)
										v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
										mBase = m.M
										v169 = int32(-1)
									default:
										v169 = int32(0)
									}
									m.G0 = v86 + int32(16)
									return v169
								} else {
									v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459084, 0, 4)))
									if v149 == int32(0) {
										v154 = v140
										switch v154 + int32(1) {
										case 0:
											v169 = v154
										case 1:
											v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
											v163 = int32(8)
											v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
											mBase = m.M
											v169 = int32(-1)
										default:
											v169 = int32(0)
										}
										m.G0 = v86 + int32(16)
										return v169
									} else {
										m.T0[v149].(func(*base.Module))(m)
										mBase = m.M
										v153 = m.ExcPending
										if v153 != 0 {
											return int32(0)
										} else {
											v154 = v140
											switch v154 + int32(1) {
											case 0:
												v169 = v154
											case 1:
												v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
												v163 = int32(8)
												v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
												mBase = m.M
												v169 = int32(-1)
											default:
												v169 = int32(0)
											}
											m.G0 = v86 + int32(16)
											return v169
										}
									}
								}
							} else {
								m.T0[v132].(func(*base.Module))(m)
								mBase = m.M
								v136 = m.ExcPending
								if v136 != 0 {
									return int32(0)
								} else {
									v140 = F_poll(m, v86+int32(8), v120)
									mBase = m.M
									if v140 == int32(0) {
										v143 = m.G1
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = int32(73)
									} else {
									}
									if v120 == int32(0) {
										v154 = v140
										switch v154 + int32(1) {
										case 0:
											v169 = v154
										case 1:
											v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
											v163 = int32(8)
											v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
											mBase = m.M
											v169 = int32(-1)
										default:
											v169 = int32(0)
										}
										m.G0 = v86 + int32(16)
										return v169
									} else {
										v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459084, 0, 4)))
										if v149 == int32(0) {
											v154 = v140
											switch v154 + int32(1) {
											case 0:
												v169 = v154
											case 1:
												v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
												v163 = int32(8)
												v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
												mBase = m.M
												v169 = int32(-1)
											default:
												v169 = int32(0)
											}
											m.G0 = v86 + int32(16)
											return v169
										} else {
											m.T0[v149].(func(*base.Module))(m)
											mBase = m.M
											v153 = m.ExcPending
											if v153 != 0 {
												return int32(0)
											} else {
												v154 = v140
												switch v154 + int32(1) {
												case 0:
													v169 = v154
												case 1:
													v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
													v163 = int32(8)
													v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
													mBase = m.M
													v169 = int32(-1)
												default:
													v169 = int32(0)
												}
												m.G0 = v86 + int32(16)
												return v169
											}
										}
									}
								}
							}
						}
					}
				case 2:
					v83 = int32(1)
					v84 = m.G0
					v86 = v84 - int32(16)
					m.G0 = v86
					if v83 == int32(0) {
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(4294967296)
						v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 4))) = v93
						if v90 == int32(0) {
							v106 = F_poll(m, v86+int32(8), v90)
							mBase = m.M
							if v106 == int32(0) {
								v109 = m.G1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4))) = int32(73)
							} else {
							}
							if v90 == int32(0) {
								v154 = v106
								switch v154 + int32(1) {
								case 0:
									v169 = v154
								case 1:
									v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
									v163 = int32(8)
									v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
									mBase = m.M
									v169 = int32(-1)
								default:
									v169 = int32(0)
								}
								m.G0 = v86 + int32(16)
								return v169
							} else {
								v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459084, 0, 4)))
								if v115 == int32(0) {
									v154 = v106
									switch v154 + int32(1) {
									case 0:
										v169 = v154
									case 1:
										v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
										v163 = int32(8)
										v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
										mBase = m.M
										v169 = int32(-1)
									default:
										v169 = int32(0)
									}
									m.G0 = v86 + int32(16)
									return v169
								} else {
									m.T0[v115].(func(*base.Module))(m)
									mBase = m.M
									v119 = m.ExcPending
									if v119 != 0 {
										return int32(0)
									} else {
										v154 = v106
										switch v154 + int32(1) {
										case 0:
											v169 = v154
										case 1:
											v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
											v163 = int32(8)
											v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
											mBase = m.M
											v169 = int32(-1)
										default:
											v169 = int32(0)
										}
										m.G0 = v86 + int32(16)
										return v169
									}
								}
							}
						} else {
							v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459080, 0, 4)))
							if v98 == int32(0) {
								v106 = F_poll(m, v86+int32(8), v90)
								mBase = m.M
								if v106 == int32(0) {
									v109 = m.G1
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4))) = int32(73)
								} else {
								}
								if v90 == int32(0) {
									v154 = v106
									switch v154 + int32(1) {
									case 0:
										v169 = v154
									case 1:
										v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
										v163 = int32(8)
										v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
										mBase = m.M
										v169 = int32(-1)
									default:
										v169 = int32(0)
									}
									m.G0 = v86 + int32(16)
									return v169
								} else {
									v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459084, 0, 4)))
									if v115 == int32(0) {
										v154 = v106
										switch v154 + int32(1) {
										case 0:
											v169 = v154
										case 1:
											v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
											v163 = int32(8)
											v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
											mBase = m.M
											v169 = int32(-1)
										default:
											v169 = int32(0)
										}
										m.G0 = v86 + int32(16)
										return v169
									} else {
										m.T0[v115].(func(*base.Module))(m)
										mBase = m.M
										v119 = m.ExcPending
										if v119 != 0 {
											return int32(0)
										} else {
											v154 = v106
											switch v154 + int32(1) {
											case 0:
												v169 = v154
											case 1:
												v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
												v163 = int32(8)
												v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
												mBase = m.M
												v169 = int32(-1)
											default:
												v169 = int32(0)
											}
											m.G0 = v86 + int32(16)
											return v169
										}
									}
								}
							} else {
								m.T0[v98].(func(*base.Module))(m)
								mBase = m.M
								v102 = m.ExcPending
								if v102 != 0 {
									return int32(0)
								} else {
									v106 = F_poll(m, v86+int32(8), v90)
									mBase = m.M
									if v106 == int32(0) {
										v109 = m.G1
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4))) = int32(73)
									} else {
									}
									if v90 == int32(0) {
										v154 = v106
										switch v154 + int32(1) {
										case 0:
											v169 = v154
										case 1:
											v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
											v163 = int32(8)
											v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
											mBase = m.M
											v169 = int32(-1)
										default:
											v169 = int32(0)
										}
										m.G0 = v86 + int32(16)
										return v169
									} else {
										v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459084, 0, 4)))
										if v115 == int32(0) {
											v154 = v106
											switch v154 + int32(1) {
											case 0:
												v169 = v154
											case 1:
												v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
												v163 = int32(8)
												v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
												mBase = m.M
												v169 = int32(-1)
											default:
												v169 = int32(0)
											}
											m.G0 = v86 + int32(16)
											return v169
										} else {
											m.T0[v115].(func(*base.Module))(m)
											mBase = m.M
											v119 = m.ExcPending
											if v119 != 0 {
												return int32(0)
											} else {
												v154 = v106
												switch v154 + int32(1) {
												case 0:
													v169 = v154
												case 1:
													v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
													v163 = int32(8)
													v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
													mBase = m.M
													v169 = int32(-1)
												default:
													v169 = int32(0)
												}
												m.G0 = v86 + int32(16)
												return v169
											}
										}
									}
								}
							}
						}
					} else {
						v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(0)
						v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 4))) = v123
						if base.Ui32(v83) <= base.Ui32(int32(2)) {
							v127 = int32(2)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 12, 2))) = uint16(v127)
						} else {
						}
						if v120 == int32(0) {
							v140 = F_poll(m, v86+int32(8), v120)
							mBase = m.M
							if v140 == int32(0) {
								v143 = m.G1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = int32(73)
							} else {
							}
							if v120 == int32(0) {
								v154 = v140
								switch v154 + int32(1) {
								case 0:
									v169 = v154
								case 1:
									v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
									v163 = int32(8)
									v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
									mBase = m.M
									v169 = int32(-1)
								default:
									v169 = int32(0)
								}
								m.G0 = v86 + int32(16)
								return v169
							} else {
								v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459084, 0, 4)))
								if v149 == int32(0) {
									v154 = v140
									switch v154 + int32(1) {
									case 0:
										v169 = v154
									case 1:
										v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
										v163 = int32(8)
										v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
										mBase = m.M
										v169 = int32(-1)
									default:
										v169 = int32(0)
									}
									m.G0 = v86 + int32(16)
									return v169
								} else {
									m.T0[v149].(func(*base.Module))(m)
									mBase = m.M
									v153 = m.ExcPending
									if v153 != 0 {
										return int32(0)
									} else {
										v154 = v140
										switch v154 + int32(1) {
										case 0:
											v169 = v154
										case 1:
											v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
											v163 = int32(8)
											v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
											mBase = m.M
											v169 = int32(-1)
										default:
											v169 = int32(0)
										}
										m.G0 = v86 + int32(16)
										return v169
									}
								}
							}
						} else {
							v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459080, 0, 4)))
							if v132 == int32(0) {
								v140 = F_poll(m, v86+int32(8), v120)
								mBase = m.M
								if v140 == int32(0) {
									v143 = m.G1
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = int32(73)
								} else {
								}
								if v120 == int32(0) {
									v154 = v140
									switch v154 + int32(1) {
									case 0:
										v169 = v154
									case 1:
										v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
										v163 = int32(8)
										v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
										mBase = m.M
										v169 = int32(-1)
									default:
										v169 = int32(0)
									}
									m.G0 = v86 + int32(16)
									return v169
								} else {
									v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459084, 0, 4)))
									if v149 == int32(0) {
										v154 = v140
										switch v154 + int32(1) {
										case 0:
											v169 = v154
										case 1:
											v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
											v163 = int32(8)
											v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
											mBase = m.M
											v169 = int32(-1)
										default:
											v169 = int32(0)
										}
										m.G0 = v86 + int32(16)
										return v169
									} else {
										m.T0[v149].(func(*base.Module))(m)
										mBase = m.M
										v153 = m.ExcPending
										if v153 != 0 {
											return int32(0)
										} else {
											v154 = v140
											switch v154 + int32(1) {
											case 0:
												v169 = v154
											case 1:
												v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
												v163 = int32(8)
												v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
												mBase = m.M
												v169 = int32(-1)
											default:
												v169 = int32(0)
											}
											m.G0 = v86 + int32(16)
											return v169
										}
									}
								}
							} else {
								m.T0[v132].(func(*base.Module))(m)
								mBase = m.M
								v136 = m.ExcPending
								if v136 != 0 {
									return int32(0)
								} else {
									v140 = F_poll(m, v86+int32(8), v120)
									mBase = m.M
									if v140 == int32(0) {
										v143 = m.G1
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = int32(73)
									} else {
									}
									if v120 == int32(0) {
										v154 = v140
										switch v154 + int32(1) {
										case 0:
											v169 = v154
										case 1:
											v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
											v163 = int32(8)
											v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
											mBase = m.M
											v169 = int32(-1)
										default:
											v169 = int32(0)
										}
										m.G0 = v86 + int32(16)
										return v169
									} else {
										v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459084, 0, 4)))
										if v149 == int32(0) {
											v154 = v140
											switch v154 + int32(1) {
											case 0:
												v169 = v154
											case 1:
												v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
												v163 = int32(8)
												v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
												mBase = m.M
												v169 = int32(-1)
											default:
												v169 = int32(0)
											}
											m.G0 = v86 + int32(16)
											return v169
										} else {
											m.T0[v149].(func(*base.Module))(m)
											mBase = m.M
											v153 = m.ExcPending
											if v153 != 0 {
												return int32(0)
											} else {
												v154 = v140
												switch v154 + int32(1) {
												case 0:
													v169 = v154
												case 1:
													v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
													v163 = int32(8)
													v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
													mBase = m.M
													v169 = int32(-1)
												default:
													v169 = int32(0)
												}
												m.G0 = v86 + int32(16)
												return v169
											}
										}
									}
								}
							}
						}
					}
				default:
					F_wc_ClearErrorNodes(m)
					mBase = m.M
					v176 = m.ExcPending
					if v176 != 0 {
						return int32(0)
					} else {
						return int32(1)
					}
				case 5:
					v79 = int32(15)
					v80 = m.G1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4))) = v79
					F_wc_ClearErrorNodes(m)
					mBase = m.M
					v176 = m.ExcPending
					if v176 != 0 {
						return int32(0)
					} else {
						return int32(1)
					}
				case 6, 7:
					v79 = int32(6)
					v80 = m.G1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4))) = v79
					F_wc_ClearErrorNodes(m)
					mBase = m.M
					v176 = m.ExcPending
					if v176 != 0 {
						return int32(0)
					} else {
						return int32(1)
					}
				}
			}
		} else {
			v50 = int32(0)
			if v50 < l1 {
				v71 = v50
				v74 = v71
			} else {
				if v8 == int32(0) {
					v74 = int32(-173)
				} else {
					v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 448, 4)))
					switch v57 + int32(343) {
					case 0:
						v74 = int32(6)
					default:
						v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 814, 1))))
						if v61 == int32(0) {
							v65 = int32(5)
							if v57 == int32(-501) {
								v71 = v65
							} else {
								if v57 == int32(-397) {
									v71 = v65
								} else {
									v71 = v57
								}
							}
							v74 = v71
						} else {
							v74 = int32(6)
						}
					case 16:
						v74 = int32(3)
					case 20:
						v71 = int32(2)
						v74 = v71
					}
				}
			}
			switch v74 - int32(1) {
			case 0:
				v79 = int32(65)
				v80 = m.G1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4))) = v79
				F_wc_ClearErrorNodes(m)
				mBase = m.M
				v176 = m.ExcPending
				if v176 != 0 {
					return int32(0)
				} else {
					return int32(1)
				}
			case 1:
				v83 = int32(0)
				v84 = m.G0
				v86 = v84 - int32(16)
				m.G0 = v86
				if v83 == int32(0) {
					v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(4294967296)
					v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 4))) = v93
					if v90 == int32(0) {
						v106 = F_poll(m, v86+int32(8), v90)
						mBase = m.M
						if v106 == int32(0) {
							v109 = m.G1
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4))) = int32(73)
						} else {
						}
						if v90 == int32(0) {
							v154 = v106
							switch v154 + int32(1) {
							case 0:
								v169 = v154
							case 1:
								v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
								v163 = int32(8)
								v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
								mBase = m.M
								v169 = int32(-1)
							default:
								v169 = int32(0)
							}
							m.G0 = v86 + int32(16)
							return v169
						} else {
							v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459084, 0, 4)))
							if v115 == int32(0) {
								v154 = v106
								switch v154 + int32(1) {
								case 0:
									v169 = v154
								case 1:
									v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
									v163 = int32(8)
									v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
									mBase = m.M
									v169 = int32(-1)
								default:
									v169 = int32(0)
								}
								m.G0 = v86 + int32(16)
								return v169
							} else {
								m.T0[v115].(func(*base.Module))(m)
								mBase = m.M
								v119 = m.ExcPending
								if v119 != 0 {
									return int32(0)
								} else {
									v154 = v106
									switch v154 + int32(1) {
									case 0:
										v169 = v154
									case 1:
										v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
										v163 = int32(8)
										v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
										mBase = m.M
										v169 = int32(-1)
									default:
										v169 = int32(0)
									}
									m.G0 = v86 + int32(16)
									return v169
								}
							}
						}
					} else {
						v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459080, 0, 4)))
						if v98 == int32(0) {
							v106 = F_poll(m, v86+int32(8), v90)
							mBase = m.M
							if v106 == int32(0) {
								v109 = m.G1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4))) = int32(73)
							} else {
							}
							if v90 == int32(0) {
								v154 = v106
								switch v154 + int32(1) {
								case 0:
									v169 = v154
								case 1:
									v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
									v163 = int32(8)
									v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
									mBase = m.M
									v169 = int32(-1)
								default:
									v169 = int32(0)
								}
								m.G0 = v86 + int32(16)
								return v169
							} else {
								v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459084, 0, 4)))
								if v115 == int32(0) {
									v154 = v106
									switch v154 + int32(1) {
									case 0:
										v169 = v154
									case 1:
										v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
										v163 = int32(8)
										v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
										mBase = m.M
										v169 = int32(-1)
									default:
										v169 = int32(0)
									}
									m.G0 = v86 + int32(16)
									return v169
								} else {
									m.T0[v115].(func(*base.Module))(m)
									mBase = m.M
									v119 = m.ExcPending
									if v119 != 0 {
										return int32(0)
									} else {
										v154 = v106
										switch v154 + int32(1) {
										case 0:
											v169 = v154
										case 1:
											v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
											v163 = int32(8)
											v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
											mBase = m.M
											v169 = int32(-1)
										default:
											v169 = int32(0)
										}
										m.G0 = v86 + int32(16)
										return v169
									}
								}
							}
						} else {
							m.T0[v98].(func(*base.Module))(m)
							mBase = m.M
							v102 = m.ExcPending
							if v102 != 0 {
								return int32(0)
							} else {
								v106 = F_poll(m, v86+int32(8), v90)
								mBase = m.M
								if v106 == int32(0) {
									v109 = m.G1
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4))) = int32(73)
								} else {
								}
								if v90 == int32(0) {
									v154 = v106
									switch v154 + int32(1) {
									case 0:
										v169 = v154
									case 1:
										v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
										v163 = int32(8)
										v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
										mBase = m.M
										v169 = int32(-1)
									default:
										v169 = int32(0)
									}
									m.G0 = v86 + int32(16)
									return v169
								} else {
									v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459084, 0, 4)))
									if v115 == int32(0) {
										v154 = v106
										switch v154 + int32(1) {
										case 0:
											v169 = v154
										case 1:
											v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
											v163 = int32(8)
											v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
											mBase = m.M
											v169 = int32(-1)
										default:
											v169 = int32(0)
										}
										m.G0 = v86 + int32(16)
										return v169
									} else {
										m.T0[v115].(func(*base.Module))(m)
										mBase = m.M
										v119 = m.ExcPending
										if v119 != 0 {
											return int32(0)
										} else {
											v154 = v106
											switch v154 + int32(1) {
											case 0:
												v169 = v154
											case 1:
												v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
												v163 = int32(8)
												v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
												mBase = m.M
												v169 = int32(-1)
											default:
												v169 = int32(0)
											}
											m.G0 = v86 + int32(16)
											return v169
										}
									}
								}
							}
						}
					}
				} else {
					v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(0)
					v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 4))) = v123
					if base.Ui32(v83) <= base.Ui32(int32(2)) {
						v127 = int32(2)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 12, 2))) = uint16(v127)
					} else {
					}
					if v120 == int32(0) {
						v140 = F_poll(m, v86+int32(8), v120)
						mBase = m.M
						if v140 == int32(0) {
							v143 = m.G1
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = int32(73)
						} else {
						}
						if v120 == int32(0) {
							v154 = v140
							switch v154 + int32(1) {
							case 0:
								v169 = v154
							case 1:
								v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
								v163 = int32(8)
								v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
								mBase = m.M
								v169 = int32(-1)
							default:
								v169 = int32(0)
							}
							m.G0 = v86 + int32(16)
							return v169
						} else {
							v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459084, 0, 4)))
							if v149 == int32(0) {
								v154 = v140
								switch v154 + int32(1) {
								case 0:
									v169 = v154
								case 1:
									v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
									v163 = int32(8)
									v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
									mBase = m.M
									v169 = int32(-1)
								default:
									v169 = int32(0)
								}
								m.G0 = v86 + int32(16)
								return v169
							} else {
								m.T0[v149].(func(*base.Module))(m)
								mBase = m.M
								v153 = m.ExcPending
								if v153 != 0 {
									return int32(0)
								} else {
									v154 = v140
									switch v154 + int32(1) {
									case 0:
										v169 = v154
									case 1:
										v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
										v163 = int32(8)
										v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
										mBase = m.M
										v169 = int32(-1)
									default:
										v169 = int32(0)
									}
									m.G0 = v86 + int32(16)
									return v169
								}
							}
						}
					} else {
						v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459080, 0, 4)))
						if v132 == int32(0) {
							v140 = F_poll(m, v86+int32(8), v120)
							mBase = m.M
							if v140 == int32(0) {
								v143 = m.G1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = int32(73)
							} else {
							}
							if v120 == int32(0) {
								v154 = v140
								switch v154 + int32(1) {
								case 0:
									v169 = v154
								case 1:
									v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
									v163 = int32(8)
									v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
									mBase = m.M
									v169 = int32(-1)
								default:
									v169 = int32(0)
								}
								m.G0 = v86 + int32(16)
								return v169
							} else {
								v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459084, 0, 4)))
								if v149 == int32(0) {
									v154 = v140
									switch v154 + int32(1) {
									case 0:
										v169 = v154
									case 1:
										v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
										v163 = int32(8)
										v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
										mBase = m.M
										v169 = int32(-1)
									default:
										v169 = int32(0)
									}
									m.G0 = v86 + int32(16)
									return v169
								} else {
									m.T0[v149].(func(*base.Module))(m)
									mBase = m.M
									v153 = m.ExcPending
									if v153 != 0 {
										return int32(0)
									} else {
										v154 = v140
										switch v154 + int32(1) {
										case 0:
											v169 = v154
										case 1:
											v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
											v163 = int32(8)
											v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
											mBase = m.M
											v169 = int32(-1)
										default:
											v169 = int32(0)
										}
										m.G0 = v86 + int32(16)
										return v169
									}
								}
							}
						} else {
							m.T0[v132].(func(*base.Module))(m)
							mBase = m.M
							v136 = m.ExcPending
							if v136 != 0 {
								return int32(0)
							} else {
								v140 = F_poll(m, v86+int32(8), v120)
								mBase = m.M
								if v140 == int32(0) {
									v143 = m.G1
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = int32(73)
								} else {
								}
								if v120 == int32(0) {
									v154 = v140
									switch v154 + int32(1) {
									case 0:
										v169 = v154
									case 1:
										v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
										v163 = int32(8)
										v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
										mBase = m.M
										v169 = int32(-1)
									default:
										v169 = int32(0)
									}
									m.G0 = v86 + int32(16)
									return v169
								} else {
									v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459084, 0, 4)))
									if v149 == int32(0) {
										v154 = v140
										switch v154 + int32(1) {
										case 0:
											v169 = v154
										case 1:
											v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
											v163 = int32(8)
											v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
											mBase = m.M
											v169 = int32(-1)
										default:
											v169 = int32(0)
										}
										m.G0 = v86 + int32(16)
										return v169
									} else {
										m.T0[v149].(func(*base.Module))(m)
										mBase = m.M
										v153 = m.ExcPending
										if v153 != 0 {
											return int32(0)
										} else {
											v154 = v140
											switch v154 + int32(1) {
											case 0:
												v169 = v154
											case 1:
												v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
												v163 = int32(8)
												v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
												mBase = m.M
												v169 = int32(-1)
											default:
												v169 = int32(0)
											}
											m.G0 = v86 + int32(16)
											return v169
										}
									}
								}
							}
						}
					}
				}
			case 2:
				v83 = int32(1)
				v84 = m.G0
				v86 = v84 - int32(16)
				m.G0 = v86
				if v83 == int32(0) {
					v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(4294967296)
					v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 4))) = v93
					if v90 == int32(0) {
						v106 = F_poll(m, v86+int32(8), v90)
						mBase = m.M
						if v106 == int32(0) {
							v109 = m.G1
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4))) = int32(73)
						} else {
						}
						if v90 == int32(0) {
							v154 = v106
							switch v154 + int32(1) {
							case 0:
								v169 = v154
							case 1:
								v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
								v163 = int32(8)
								v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
								mBase = m.M
								v169 = int32(-1)
							default:
								v169 = int32(0)
							}
							m.G0 = v86 + int32(16)
							return v169
						} else {
							v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459084, 0, 4)))
							if v115 == int32(0) {
								v154 = v106
								switch v154 + int32(1) {
								case 0:
									v169 = v154
								case 1:
									v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
									v163 = int32(8)
									v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
									mBase = m.M
									v169 = int32(-1)
								default:
									v169 = int32(0)
								}
								m.G0 = v86 + int32(16)
								return v169
							} else {
								m.T0[v115].(func(*base.Module))(m)
								mBase = m.M
								v119 = m.ExcPending
								if v119 != 0 {
									return int32(0)
								} else {
									v154 = v106
									switch v154 + int32(1) {
									case 0:
										v169 = v154
									case 1:
										v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
										v163 = int32(8)
										v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
										mBase = m.M
										v169 = int32(-1)
									default:
										v169 = int32(0)
									}
									m.G0 = v86 + int32(16)
									return v169
								}
							}
						}
					} else {
						v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459080, 0, 4)))
						if v98 == int32(0) {
							v106 = F_poll(m, v86+int32(8), v90)
							mBase = m.M
							if v106 == int32(0) {
								v109 = m.G1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4))) = int32(73)
							} else {
							}
							if v90 == int32(0) {
								v154 = v106
								switch v154 + int32(1) {
								case 0:
									v169 = v154
								case 1:
									v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
									v163 = int32(8)
									v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
									mBase = m.M
									v169 = int32(-1)
								default:
									v169 = int32(0)
								}
								m.G0 = v86 + int32(16)
								return v169
							} else {
								v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459084, 0, 4)))
								if v115 == int32(0) {
									v154 = v106
									switch v154 + int32(1) {
									case 0:
										v169 = v154
									case 1:
										v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
										v163 = int32(8)
										v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
										mBase = m.M
										v169 = int32(-1)
									default:
										v169 = int32(0)
									}
									m.G0 = v86 + int32(16)
									return v169
								} else {
									m.T0[v115].(func(*base.Module))(m)
									mBase = m.M
									v119 = m.ExcPending
									if v119 != 0 {
										return int32(0)
									} else {
										v154 = v106
										switch v154 + int32(1) {
										case 0:
											v169 = v154
										case 1:
											v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
											v163 = int32(8)
											v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
											mBase = m.M
											v169 = int32(-1)
										default:
											v169 = int32(0)
										}
										m.G0 = v86 + int32(16)
										return v169
									}
								}
							}
						} else {
							m.T0[v98].(func(*base.Module))(m)
							mBase = m.M
							v102 = m.ExcPending
							if v102 != 0 {
								return int32(0)
							} else {
								v106 = F_poll(m, v86+int32(8), v90)
								mBase = m.M
								if v106 == int32(0) {
									v109 = m.G1
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4))) = int32(73)
								} else {
								}
								if v90 == int32(0) {
									v154 = v106
									switch v154 + int32(1) {
									case 0:
										v169 = v154
									case 1:
										v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
										v163 = int32(8)
										v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
										mBase = m.M
										v169 = int32(-1)
									default:
										v169 = int32(0)
									}
									m.G0 = v86 + int32(16)
									return v169
								} else {
									v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459084, 0, 4)))
									if v115 == int32(0) {
										v154 = v106
										switch v154 + int32(1) {
										case 0:
											v169 = v154
										case 1:
											v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
											v163 = int32(8)
											v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
											mBase = m.M
											v169 = int32(-1)
										default:
											v169 = int32(0)
										}
										m.G0 = v86 + int32(16)
										return v169
									} else {
										m.T0[v115].(func(*base.Module))(m)
										mBase = m.M
										v119 = m.ExcPending
										if v119 != 0 {
											return int32(0)
										} else {
											v154 = v106
											switch v154 + int32(1) {
											case 0:
												v169 = v154
											case 1:
												v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
												v163 = int32(8)
												v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
												mBase = m.M
												v169 = int32(-1)
											default:
												v169 = int32(0)
											}
											m.G0 = v86 + int32(16)
											return v169
										}
									}
								}
							}
						}
					}
				} else {
					v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(0)
					v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 4))) = v123
					if base.Ui32(v83) <= base.Ui32(int32(2)) {
						v127 = int32(2)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 12, 2))) = uint16(v127)
					} else {
					}
					if v120 == int32(0) {
						v140 = F_poll(m, v86+int32(8), v120)
						mBase = m.M
						if v140 == int32(0) {
							v143 = m.G1
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = int32(73)
						} else {
						}
						if v120 == int32(0) {
							v154 = v140
							switch v154 + int32(1) {
							case 0:
								v169 = v154
							case 1:
								v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
								v163 = int32(8)
								v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
								mBase = m.M
								v169 = int32(-1)
							default:
								v169 = int32(0)
							}
							m.G0 = v86 + int32(16)
							return v169
						} else {
							v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459084, 0, 4)))
							if v149 == int32(0) {
								v154 = v140
								switch v154 + int32(1) {
								case 0:
									v169 = v154
								case 1:
									v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
									v163 = int32(8)
									v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
									mBase = m.M
									v169 = int32(-1)
								default:
									v169 = int32(0)
								}
								m.G0 = v86 + int32(16)
								return v169
							} else {
								m.T0[v149].(func(*base.Module))(m)
								mBase = m.M
								v153 = m.ExcPending
								if v153 != 0 {
									return int32(0)
								} else {
									v154 = v140
									switch v154 + int32(1) {
									case 0:
										v169 = v154
									case 1:
										v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
										v163 = int32(8)
										v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
										mBase = m.M
										v169 = int32(-1)
									default:
										v169 = int32(0)
									}
									m.G0 = v86 + int32(16)
									return v169
								}
							}
						}
					} else {
						v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459080, 0, 4)))
						if v132 == int32(0) {
							v140 = F_poll(m, v86+int32(8), v120)
							mBase = m.M
							if v140 == int32(0) {
								v143 = m.G1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = int32(73)
							} else {
							}
							if v120 == int32(0) {
								v154 = v140
								switch v154 + int32(1) {
								case 0:
									v169 = v154
								case 1:
									v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
									v163 = int32(8)
									v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
									mBase = m.M
									v169 = int32(-1)
								default:
									v169 = int32(0)
								}
								m.G0 = v86 + int32(16)
								return v169
							} else {
								v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459084, 0, 4)))
								if v149 == int32(0) {
									v154 = v140
									switch v154 + int32(1) {
									case 0:
										v169 = v154
									case 1:
										v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
										v163 = int32(8)
										v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
										mBase = m.M
										v169 = int32(-1)
									default:
										v169 = int32(0)
									}
									m.G0 = v86 + int32(16)
									return v169
								} else {
									m.T0[v149].(func(*base.Module))(m)
									mBase = m.M
									v153 = m.ExcPending
									if v153 != 0 {
										return int32(0)
									} else {
										v154 = v140
										switch v154 + int32(1) {
										case 0:
											v169 = v154
										case 1:
											v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
											v163 = int32(8)
											v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
											mBase = m.M
											v169 = int32(-1)
										default:
											v169 = int32(0)
										}
										m.G0 = v86 + int32(16)
										return v169
									}
								}
							}
						} else {
							m.T0[v132].(func(*base.Module))(m)
							mBase = m.M
							v136 = m.ExcPending
							if v136 != 0 {
								return int32(0)
							} else {
								v140 = F_poll(m, v86+int32(8), v120)
								mBase = m.M
								if v140 == int32(0) {
									v143 = m.G1
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = int32(73)
								} else {
								}
								if v120 == int32(0) {
									v154 = v140
									switch v154 + int32(1) {
									case 0:
										v169 = v154
									case 1:
										v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
										v163 = int32(8)
										v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
										mBase = m.M
										v169 = int32(-1)
									default:
										v169 = int32(0)
									}
									m.G0 = v86 + int32(16)
									return v169
								} else {
									v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459084, 0, 4)))
									if v149 == int32(0) {
										v154 = v140
										switch v154 + int32(1) {
										case 0:
											v169 = v154
										case 1:
											v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
											v163 = int32(8)
											v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
											mBase = m.M
											v169 = int32(-1)
										default:
											v169 = int32(0)
										}
										m.G0 = v86 + int32(16)
										return v169
									} else {
										m.T0[v149].(func(*base.Module))(m)
										mBase = m.M
										v153 = m.ExcPending
										if v153 != 0 {
											return int32(0)
										} else {
											v154 = v140
											switch v154 + int32(1) {
											case 0:
												v169 = v154
											case 1:
												v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(1)
												v163 = int32(8)
												v166 = F_setsockopt(m, v158, int32(2147483647), int32(13), v86+v163, v163)
												mBase = m.M
												v169 = int32(-1)
											default:
												v169 = int32(0)
											}
											m.G0 = v86 + int32(16)
											return v169
										}
									}
								}
							}
						}
					}
				}
			default:
				F_wc_ClearErrorNodes(m)
				mBase = m.M
				v176 = m.ExcPending
				if v176 != 0 {
					return int32(0)
				} else {
					return int32(1)
				}
			case 5:
				v79 = int32(15)
				v80 = m.G1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4))) = v79
				F_wc_ClearErrorNodes(m)
				mBase = m.M
				v176 = m.ExcPending
				if v176 != 0 {
					return int32(0)
				} else {
					return int32(1)
				}
			case 6, 7:
				v79 = int32(6)
				v80 = m.G1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4))) = v79
				F_wc_ClearErrorNodes(m)
				mBase = m.M
				v176 = m.ExcPending
				if v176 != 0 {
					return int32(0)
				} else {
					return int32(1)
				}
			}
		}
	}
}
