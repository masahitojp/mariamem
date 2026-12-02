package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN14Gcalc_function12alloc_statesEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v41 int32
	_ = v41
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v11 = v7 + v8<<(uint(int32(3))%32)
	v14 = F__ZN13Binary_string11realloc_rawEm(m, l0+int32(28), v11+int32(9))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		if v14 != 0 {
			v41 = int32(1)
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			v22 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+(v11+int32(8)))), 0, 1))) = uint8(v22)
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			v30 = v24 + (v25+int32(7))&int32(-8)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v30
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v30 + v32<<(uint(int32(2))%32) + int32(4)
			v41 = v22
		}
		return v41
	}
}
func F__ZN14Gcalc_function14count_internalEPKcjPS1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v202 int32
	_ = v202
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v226 int32
	_ = v226
	var v238 int32
	_ = v238
	var v256 int32
	_ = v256
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v278 int32
	_ = v278
	v18 = m.G0
	v20 = v18 - int32(16)
	m.G0 = v20
	v23 = l1 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v23
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v27 = int32(base.Ui32(v25) >> (uint(int32(31)) % 32))
	v29 = v25 & int32(2130706432)
	if v29 == int32(134217728) {
		v226 = v27
		v238 = v25 & int32(7340032)
		if v238 == int32(0) {
			v267 = v226
		} else {
			switch int32(base.Ui32(v238)>>(uint(int32(20))%32)) - int32(1) {
			case 0:
				if v226 != int32(1) {
					if l2 != int32(1) {
						v256 = int32(2)
					} else {
						v256 = v226
					}
					v267 = v256
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v25&int32(-7340033) | int32(3145728)
					v267 = int32(1)
				}
			case 1:
				if v226 != 0 {
					if l2 != int32(1) {
						v266 = int32(2)
					} else {
						v266 = v226
					}
					v267 = v266
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v25&int32(-7340033) | int32(4194304)
					v267 = int32(0)
				}
			case 2:
				v267 = int32(1)
			case 3:
				v267 = int32(0)
			default:
				v267 = v226
			}
		}
		if l3 == int32(0) {
			v278 = v267
		} else {
			v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v270
			v278 = v267
		}
	} else {
		v33 = v25 & int32(9437183)
		if v29 == int32(0) {
			if l2 != int32(1879048192) {
				if l2 != int32(1610612736) {
					if l2 != 0 {
						v226 = v27
					} else {
						v41 = v33 << (uint(int32(2)) % 32)
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v42)), 0, 4)))
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v41)), 0, 4)))
						v202 = v44 | v47
						v215 = int32(2)
						if v202 == v215 {
							v219 = v215
						} else {
							v219 = v202 ^ v27
						}
						v226 = v219
					}
				} else {
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+v33<<(uint(int32(2))%32))), 0, 4)))
					v202 = v53
					v215 = int32(2)
					if v202 == v215 {
						v219 = v215
					} else {
						v219 = v202 ^ v27
					}
					v226 = v219
				}
			} else {
				v55 = v33 << (uint(int32(2)) % 32)
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+v56)), 0, 4)))
				if v58 == int32(0) {
					v226 = v27
				} else {
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+v55)), 0, 4)))
					v226 = v27 ^ base.B2i32(v63 == int32(0))
				}
			}
			v238 = v25 & int32(7340032)
			if v238 == int32(0) {
				v267 = v226
			} else {
				switch int32(base.Ui32(v238)>>(uint(int32(20))%32)) - int32(1) {
				case 0:
					if v226 != int32(1) {
						if l2 != int32(1) {
							v256 = int32(2)
						} else {
							v256 = v226
						}
						v267 = v256
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v25&int32(-7340033) | int32(3145728)
						v267 = int32(1)
					}
				case 1:
					if v226 != 0 {
						if l2 != int32(1) {
							v266 = int32(2)
						} else {
							v266 = v226
						}
						v267 = v266
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v25&int32(-7340033) | int32(4194304)
						v267 = int32(0)
					}
				case 2:
					v267 = int32(1)
				case 3:
					v267 = int32(0)
				default:
					v267 = v226
				}
			}
			if l3 == int32(0) {
				v278 = v267
			} else {
				v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v270
				v278 = v267
			}
		} else {
			if v25&int32(1862270976) == int32(1610612736) {
				v71 = int32(1)
				if l2 == v71 {
					v74 = v71
				} else {
					v74 = v29
				}
				v77 = F__ZN14Gcalc_function14count_internalEPKcjPS1_(m, l0, v23, v74, v20+int32(12))
				mBase = m.M
				v202 = v77
				v215 = int32(2)
				if v202 == v215 {
					v219 = v215
				} else {
					v219 = v202 ^ v27
				}
				v226 = v219
				v238 = v25 & int32(7340032)
				if v238 == int32(0) {
					v267 = v226
				} else {
					switch int32(base.Ui32(v238)>>(uint(int32(20))%32)) - int32(1) {
					case 0:
						if v226 != int32(1) {
							if l2 != int32(1) {
								v256 = int32(2)
							} else {
								v256 = v226
							}
							v267 = v256
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v25&int32(-7340033) | int32(3145728)
							v267 = int32(1)
						}
					case 1:
						if v226 != 0 {
							if l2 != int32(1) {
								v266 = int32(2)
							} else {
								v266 = v226
							}
							v267 = v266
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v25&int32(-7340033) | int32(4194304)
							v267 = int32(0)
						}
					case 2:
						v267 = int32(1)
					case 3:
						v267 = int32(0)
					default:
						v267 = v226
					}
				}
				if l3 == int32(0) {
					v278 = v267
				} else {
					v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v270
					v278 = v267
				}
			} else {
				if v29 == int32(1342177280) {
					v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
					v83 = F__ZN14Gcalc_function14count_internalEPKcjPS1_(m, l0, v80+v33, l2, int32(0))
					mBase = m.M
					v202 = v83
					v215 = int32(2)
					if v202 == v215 {
						v219 = v215
					} else {
						v219 = v202 ^ v27
					}
					v226 = v219
					v238 = v25 & int32(7340032)
					if v238 == int32(0) {
						v267 = v226
					} else {
						switch int32(base.Ui32(v238)>>(uint(int32(20))%32)) - int32(1) {
						case 0:
							if v226 != int32(1) {
								if l2 != int32(1) {
									v256 = int32(2)
								} else {
									v256 = v226
								}
								v267 = v256
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v25&int32(-7340033) | int32(3145728)
								v267 = int32(1)
							}
						case 1:
							if v226 != 0 {
								if l2 != int32(1) {
									v266 = int32(2)
								} else {
									v266 = v226
								}
								v267 = v266
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v25&int32(-7340033) | int32(4194304)
								v267 = int32(0)
							}
						case 2:
							v267 = int32(1)
						case 3:
							v267 = int32(0)
						default:
							v267 = v226
						}
					}
					if l3 == int32(0) {
						v278 = v267
					} else {
						v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v270
						v278 = v267
					}
				} else {
					if v33 == int32(0) {
						v278 = v27
					} else {
						v89 = F__ZN14Gcalc_function14count_internalEPKcjPS1_(m, l0, v23, l2, v20+int32(12))
						mBase = m.M
						v91 = base.B2i32(v29 == int32(117440512))
						if v29 == int32(117440512) {
							v92 = int32(0)
						} else {
							v92 = v89
						}
						v94 = v33 - int32(1)
						if v94 == int32(0) {
							v202 = v92
						} else {
							v114 = v92
							v117 = v94
							v122 = v91 & base.B2i32(v89 == int32(1))
							for {
								v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
								v130 = F__ZN14Gcalc_function14count_internalEPKcjPS1_(m, l0, v127, l2, v20+int32(12))
								mBase = m.M
								if base.B2i32(int32(536870911) < v29) == int32(0) {
									if v29 == int32(117440512) {
										v189 = int32(1)
										v191 = v122 + base.B2i32(v130 == v189)
										v194 = base.B2i32(v189 < v191)
										v195 = v191
									} else {
										if base.B2i32(v29 == int32(268435456)) == int32(0) {
											v194 = v114
											v195 = v122
										} else {
											if v114 != int32(1) {
												if v130 == int32(1) {
													v194 = int32(1)
													v195 = v122
												} else {
													v144 = int32(2)
													if v130 == v144 {
														v149 = v144
													} else {
														v149 = int32(0)
													}
													if v114 == int32(2) {
														v152 = v144
													} else {
														v152 = v149
													}
													v194 = v152
													v195 = v122
												}
											} else {
												v194 = int32(1)
												v195 = v122
											}
										}
									}
								} else {
									if v29 == int32(536870912) {
										if v114 == int32(0) {
											v194 = int32(0)
											v195 = v122
										} else {
											if v130 == int32(0) {
												v194 = int32(0)
												v195 = v122
											} else {
												v159 = int32(2)
												if v130 == v159 {
													v164 = v159
												} else {
													v164 = int32(1)
												}
												if v114 == int32(2) {
													v167 = v159
												} else {
													v167 = v164
												}
												v194 = v167
												v195 = v122
											}
										}
									} else {
										if v29 == int32(805306368) {
											v168 = int32(2)
											if v130 == v168 {
												v173 = v168
											} else {
												v173 = v114 ^ v130
											}
											if v114 == int32(2) {
												v176 = v168
											} else {
												v176 = v173
											}
											v194 = v176
											v195 = v122
										} else {
											if base.B2i32(v29 == int32(1073741824)) == int32(0) {
												v194 = v114
												v195 = v122
											} else {
												if v114 != 0 {
													if v130 == int32(1) {
														v194 = int32(0)
														v195 = v122
													} else {
														v180 = int32(2)
														if v130 == v180 {
															v185 = v180
														} else {
															v185 = int32(1)
														}
														if v114 == int32(2) {
															v188 = v180
														} else {
															v188 = v185
														}
														v194 = v188
														v195 = v122
													}
												} else {
													v194 = int32(0)
													v195 = v122
												}
											}
										}
									}
								}
								v197 = v117 - int32(1)
								if v197 != 0 {
									v114 = v194
									v117 = v197
									v122 = v195
									continue
								} else {
									break
								}
								break
							}
							v202 = v194
						}
						v215 = int32(2)
						if v202 == v215 {
							v219 = v215
						} else {
							v219 = v202 ^ v27
						}
						v226 = v219
						v238 = v25 & int32(7340032)
						if v238 == int32(0) {
							v267 = v226
						} else {
							switch int32(base.Ui32(v238)>>(uint(int32(20))%32)) - int32(1) {
							case 0:
								if v226 != int32(1) {
									if l2 != int32(1) {
										v256 = int32(2)
									} else {
										v256 = v226
									}
									v267 = v256
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v25&int32(-7340033) | int32(3145728)
									v267 = int32(1)
								}
							case 1:
								if v226 != 0 {
									if l2 != int32(1) {
										v266 = int32(2)
									} else {
										v266 = v226
									}
									v267 = v266
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v25&int32(-7340033) | int32(4194304)
									v267 = int32(0)
								}
							case 2:
								v267 = int32(1)
							case 3:
								v267 = int32(0)
							default:
								v267 = v226
							}
						}
						if l3 == int32(0) {
							v278 = v267
						} else {
							v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v270
							v278 = v267
						}
					}
				}
			}
		}
	}
	m.G0 = v20 + int32(16)
	return v278
}
func F__ZN14Gcalc_functionD2Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	v3 = m.G0
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 1))))
	if v4 == int32(1) {
		v7 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 1))) = uint8(v7)
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
		F_my_free(m, v9)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
			if v18 == int32(1) {
				v21 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v21)
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				F_my_free(m, v23)
				mBase = m.M
				v25 = m.ExcPending
				if v25 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v31 = m.ExcPending
					if v31 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return
				}
			} else {
				return
			}
		}
	} else {
		v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
		if v18 == int32(1) {
			v21 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v21)
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			F_my_free(m, v23)
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return
			}
		} else {
			return
		}
	}
}
