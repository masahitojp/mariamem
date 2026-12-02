package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_wc_mb_euc_jp(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	v2 = l1
	v5 = int32(0)
	if v2 <= int32(127) {
		if base.Ui32(l3) <= base.Ui32(l2) {
			return int32(-101)
		} else {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v2)
			return int32(1)
		}
	} else {
		if base.Ui32(int32(65535)) < base.Ui32(v2) {
			v63 = v5
			return v63
		} else {
			v18 = v2 << (uint(int32(1)) % 32)
			v19 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 14342928, 2))))
			if v19 != 0 {
				if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
					return int32(-102)
				} else {
					v25 = int32(8)
					v29 = v19<<(uint(v25)%32) | int32(base.Ui32(v19)>>(uint(v25)%32))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v29)
					return int32(2)
				}
			} else {
				v33 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 14474000, 2))))
				if v33 != 0 {
					if base.Ui32(l3) < base.Ui32(l2+int32(3)) {
						return int32(-103)
					} else {
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v33)
						v40 = int32(143)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v40)
						v43 = int32(base.Ui32(v33) >> (uint(int32(8)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v43)
						return int32(3)
					}
				} else {
					if base.Ui32(int32(62)) < base.Ui32(v2-int32(65377)) {
						v63 = v5
						return v63
					} else {
						v51 = int32(2)
						if base.Ui32(l3) < base.Ui32(l2+v51) {
							return int32(-102)
						} else {
							v57 = int32(142)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v57)
							v60 = v2 - int32(-64)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v60)
							v63 = v51
							return v63
						}
					}
				}
			}
		}
	}
}
func F_my_wc_mb_euc_kr(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	v2 = l1
	if base.Ui32(l3) <= base.Ui32(l2) {
		return int32(-101)
	} else {
		if base.Ui32(v2) <= base.Ui32(int32(127)) {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v2)
			return int32(1)
		} else {
			if base.Ui32(v2-int32(161)) < base.Ui32(int32(199)) {
				v81 = int32(15232208)
				v82 = int32(-322)
				v87 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+(v81+v2<<(uint(int32(1))%32)))), 0, 2))))
				if v87 == int32(0) {
					return int32(0)
				} else {
					if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
						return int32(-102)
					} else {
						v97 = int32(8)
						v101 = v87<<(uint(v97)%32) | int32(base.Ui32(v87)>>(uint(v97)%32))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v101)
						return int32(2)
					}
				}
			} else {
				if base.Ui32(v2-int32(711)) < base.Ui32(int32(395)) {
					v81 = int32(15232608)
					v82 = int32(-1422)
					v87 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+(v81+v2<<(uint(int32(1))%32)))), 0, 2))))
					if v87 == int32(0) {
						return int32(0)
					} else {
						if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
							return int32(-102)
						} else {
							v97 = int32(8)
							v101 = v87<<(uint(v97)%32) | int32(base.Ui32(v87)>>(uint(v97)%32))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v101)
							return int32(2)
						}
					}
				} else {
					if base.Ui32(v2-int32(8213)) < base.Ui32(int32(766)) {
						v81 = int32(15233408)
						v82 = int32(-16426)
						v87 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+(v81+v2<<(uint(int32(1))%32)))), 0, 2))))
						if v87 == int32(0) {
							return int32(0)
						} else {
							if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
								return int32(-102)
							} else {
								v97 = int32(8)
								v101 = v87<<(uint(v97)%32) | int32(base.Ui32(v87)>>(uint(v97)%32))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v101)
								return int32(2)
							}
						}
					} else {
						if base.Ui32(v2-int32(9312)) < base.Ui32(int32(526)) {
							v81 = int32(15234944)
							v82 = int32(-18624)
							v87 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+(v81+v2<<(uint(int32(1))%32)))), 0, 2))))
							if v87 == int32(0) {
								return int32(0)
							} else {
								if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
									return int32(-102)
								} else {
									v97 = int32(8)
									v101 = v87<<(uint(v97)%32) | int32(base.Ui32(v87)>>(uint(v97)%32))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v101)
									return int32(2)
								}
							}
						} else {
							if base.Ui32(v2-int32(12288)) < base.Ui32(int32(640)) {
								v81 = int32(15236000)
								v82 = int32(-24576)
								v87 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+(v81+v2<<(uint(int32(1))%32)))), 0, 2))))
								if v87 == int32(0) {
									return int32(0)
								} else {
									if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
										return int32(-102)
									} else {
										v97 = int32(8)
										v101 = v87<<(uint(v97)%32) | int32(base.Ui32(v87)>>(uint(v97)%32))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v101)
										return int32(2)
									}
								}
							} else {
								if base.Ui32(v2-int32(13184)) < base.Ui32(int32(94)) {
									v81 = int32(15237280)
									v82 = int32(-26368)
									v87 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+(v81+v2<<(uint(int32(1))%32)))), 0, 2))))
									if v87 == int32(0) {
										return int32(0)
									} else {
										if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
											return int32(-102)
										} else {
											v97 = int32(8)
											v101 = v87<<(uint(v97)%32) | int32(base.Ui32(v87)>>(uint(v97)%32))
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v101)
											return int32(2)
										}
									}
								} else {
									if base.Ui32(v2-int32(19968)) < base.Ui32(int32(18048)) {
										v81 = int32(15237472)
										v82 = int32(-39936)
										v87 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+(v81+v2<<(uint(int32(1))%32)))), 0, 2))))
										if v87 == int32(0) {
											return int32(0)
										} else {
											if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
												return int32(-102)
											} else {
												v97 = int32(8)
												v101 = v87<<(uint(v97)%32) | int32(base.Ui32(v87)>>(uint(v97)%32))
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v101)
												return int32(2)
											}
										}
									} else {
										if base.Ui32(v2-int32(38263)) < base.Ui32(int32(2598)) {
											v81 = int32(15273568)
											v82 = int32(-76526)
											v87 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+(v81+v2<<(uint(int32(1))%32)))), 0, 2))))
											if v87 == int32(0) {
												return int32(0)
											} else {
												if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
													return int32(-102)
												} else {
													v97 = int32(8)
													v101 = v87<<(uint(v97)%32) | int32(base.Ui32(v87)>>(uint(v97)%32))
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v101)
													return int32(2)
												}
											}
										} else {
											if base.Ui32(v2-int32(44032)) < base.Ui32(int32(11172)) {
												v81 = int32(15278768)
												v82 = int32(-88064)
												v87 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+(v81+v2<<(uint(int32(1))%32)))), 0, 2))))
												if v87 == int32(0) {
													return int32(0)
												} else {
													if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
														return int32(-102)
													} else {
														v97 = int32(8)
														v101 = v87<<(uint(v97)%32) | int32(base.Ui32(v87)>>(uint(v97)%32))
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v101)
														return int32(2)
													}
												}
											} else {
												if base.Ui32(v2-int32(63744)) < base.Ui32(int32(268)) {
													v81 = int32(15301120)
													v82 = int32(-127488)
													v87 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+(v81+v2<<(uint(int32(1))%32)))), 0, 2))))
													if v87 == int32(0) {
														return int32(0)
													} else {
														if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
															return int32(-102)
														} else {
															v97 = int32(8)
															v101 = v87<<(uint(v97)%32) | int32(base.Ui32(v87)>>(uint(v97)%32))
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v101)
															return int32(2)
														}
													}
												} else {
													if base.Ui32(int32(229)) < base.Ui32(v2-int32(65281)) {
														return int32(0)
													} else {
														v81 = int32(15301664)
														v82 = int32(-130562)
														v87 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+(v81+v2<<(uint(int32(1))%32)))), 0, 2))))
														if v87 == int32(0) {
															return int32(0)
														} else {
															if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
																return int32(-102)
															} else {
																v97 = int32(8)
																v101 = v87<<(uint(v97)%32) | int32(base.Ui32(v87)>>(uint(v97)%32))
																*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v101)
																return int32(2)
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
func F_my_wc_mb_sjis(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v21 int32
	_ = v21
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	v2 = l1
	v5 = int32(0)
	if v2 <= int32(127) {
		if v2 == int32(92) {
			v32 = int32(33119)
			v33 = int32(2)
			if base.Ui32(l3) < base.Ui32(l2+v33) {
				return int32(-102)
			} else {
				v39 = int32(8)
				v43 = v32<<(uint(v39)%32) | int32(base.Ui32(v32)>>(uint(v39)%32))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v43)
				v46 = v33
				return v46
			}
		} else {
			if base.Ui32(l3) <= base.Ui32(l2) {
				return int32(-101)
			} else {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v2)
				return int32(1)
			}
		}
	} else {
		if base.Ui32(int32(65535)) < base.Ui32(v2) {
			v46 = v5
			return v46
		} else {
			v21 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2<<(uint(int32(1))%32))), 15710560, 2))))
			if v21 == int32(0) {
				v46 = v5
				return v46
			} else {
				if base.Ui32(int32(255)) < base.Ui32(v21) {
					v32 = v21
					v33 = int32(2)
					if base.Ui32(l3) < base.Ui32(l2+v33) {
						return int32(-102)
					} else {
						v39 = int32(8)
						v43 = v32<<(uint(v39)%32) | int32(base.Ui32(v32)>>(uint(v39)%32))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v43)
						v46 = v33
						return v46
					}
				} else {
					if base.Ui32(l3) <= base.Ui32(l2) {
						return int32(-101)
					} else {
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v21)
						return int32(1)
					}
				}
			}
		}
	}
}
func F_my_wc_mb_utf8mb3_escape(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	v2 = l1
	v6 = l5
	switch v2 {
	case 0:
		if v6 != 0 {
			v8 = l2 + int32(1)
			if base.Ui32(l3) <= base.Ui32(v8) {
				return int32(-102)
			} else {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v6)
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 13659768, 0, 4)))
				v16 = m.T0[v15].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, int32(48), v8, l3)
				mBase = m.M
				v19 = m.ExcPending
				if v19 != 0 {
					return int32(0)
				} else {
					if int32(0) < v16 {
						return v16 + int32(1)
					} else {
						return v16 - base.B2i32(v16 != int32(0))
					}
				}
			}
		} else {
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 13659768, 0, 4)))
			v32 = m.T0[v31].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, int32(0), l2, l3)
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				return int32(0)
			} else {
				return v32
			}
		}
	default:
		v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 13659768, 0, 4)))
		v161 = m.T0[v160].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v2, l2, l3)
		mBase = m.M
		v162 = m.ExcPending
		if v162 != 0 {
			return int32(0)
		} else {
			return v161
		}
	case 9:
		if v6 != 0 {
			v36 = l2 + int32(1)
			if base.Ui32(l3) <= base.Ui32(v36) {
				return int32(-102)
			} else {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v6)
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 13659768, 0, 4)))
				v44 = m.T0[v43].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, int32(116), v36, l3)
				mBase = m.M
				v45 = m.ExcPending
				if v45 != 0 {
					return int32(0)
				} else {
					if int32(0) < v44 {
						return v44 + int32(1)
					} else {
						return v44 - base.B2i32(v44 != int32(0))
					}
				}
			}
		} else {
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 13659768, 0, 4)))
			v58 = m.T0[v57].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, int32(9), l2, l3)
			mBase = m.M
			v59 = m.ExcPending
			if v59 != 0 {
				return int32(0)
			} else {
				return v58
			}
		}
	case 10:
		if v6 != 0 {
			v88 = l2 + int32(1)
			if base.Ui32(l3) <= base.Ui32(v88) {
				return int32(-102)
			} else {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v6)
				v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 13659768, 0, 4)))
				v96 = m.T0[v95].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, int32(110), v88, l3)
				mBase = m.M
				v97 = m.ExcPending
				if v97 != 0 {
					return int32(0)
				} else {
					if int32(0) < v96 {
						return v96 + int32(1)
					} else {
						return v96 - base.B2i32(v96 != int32(0))
					}
				}
			}
		} else {
			v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 13659768, 0, 4)))
			v110 = m.T0[v109].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, int32(10), l2, l3)
			mBase = m.M
			v111 = m.ExcPending
			if v111 != 0 {
				return int32(0)
			} else {
				return v110
			}
		}
	case 13:
		if v6 != 0 {
			v62 = l2 + int32(1)
			if base.Ui32(l3) <= base.Ui32(v62) {
				return int32(-102)
			} else {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v6)
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 13659768, 0, 4)))
				v70 = m.T0[v69].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, int32(114), v62, l3)
				mBase = m.M
				v71 = m.ExcPending
				if v71 != 0 {
					return int32(0)
				} else {
					if int32(0) < v70 {
						return v70 + int32(1)
					} else {
						return v70 - base.B2i32(v70 != int32(0))
					}
				}
			}
		} else {
			v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 13659768, 0, 4)))
			v84 = m.T0[v83].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, int32(13), l2, l3)
			mBase = m.M
			v85 = m.ExcPending
			if v85 != 0 {
				return int32(0)
			} else {
				return v84
			}
		}
	case 26:
		if v6 != 0 {
			v114 = l2 + int32(1)
			if base.Ui32(l3) <= base.Ui32(v114) {
				return int32(-102)
			} else {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v6)
				v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 13659768, 0, 4)))
				v122 = m.T0[v121].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, int32(90), v114, l3)
				mBase = m.M
				v123 = m.ExcPending
				if v123 != 0 {
					return int32(0)
				} else {
					if int32(0) < v122 {
						return v122 + int32(1)
					} else {
						return v122 - base.B2i32(v122 != int32(0))
					}
				}
			}
		} else {
			v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 13659768, 0, 4)))
			v136 = m.T0[v135].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, int32(26), l2, l3)
			mBase = m.M
			v137 = m.ExcPending
			if v137 != 0 {
				return int32(0)
			} else {
				return v136
			}
		}
	case 34, 39:
		if v2 != l4 {
			v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 13659768, 0, 4)))
			v161 = m.T0[v160].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v2, l2, l3)
			mBase = m.M
			v162 = m.ExcPending
			if v162 != 0 {
				return int32(0)
			} else {
				return v161
			}
		} else {
			v141 = l2 + int32(1)
			if base.Ui32(l3) <= base.Ui32(v141) {
				return int32(-102)
			} else {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v2)
				v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 13659768, 0, 4)))
				v148 = m.T0[v147].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v2, v141, l3)
				mBase = m.M
				v149 = m.ExcPending
				if v149 != 0 {
					return int32(0)
				} else {
					if int32(0) < v148 {
						return v148 + int32(1)
					} else {
						return v148 - base.B2i32(v148 != int32(0))
					}
				}
			}
		}
	}
}
func F_my_wc_to_printable_8bit(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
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
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v7 == int32(0) {
		v18 = int32(0)
		v19 = int32(92)
	} else {
		v13 = int32(92)
		v14 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 184, 2))))
		v16 = base.B2i32(v14 != v13)
		if v14 != v13 {
			v17 = int32(46)
		} else {
			v17 = v13
		}
		v18 = v16
		v19 = v17
	}
	if v18 != 0 {
		v21 = int32(46)
	} else {
		v21 = l1
	}
	if l1 == int32(92) {
		v24 = v21
	} else {
		v24 = l1
	}
	v25 = int32(1)
	v27 = F_my_wc_to_printable_ex(m, l0, v24, l2, l3, v19, v25, v25)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		return int32(0)
	} else {
		return v27
	}
}
