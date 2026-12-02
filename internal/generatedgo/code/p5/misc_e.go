package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_EarlySanityCheckMsgReceived(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	v4 = int32(0)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 1))))
	if base.Ui32(int32(3)) <= base.Ui32(v6) {
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 797, 1))))
		v11 = base.B2i32(v9 == int32(1))
		if l0 == int32(0) {
			v69 = int32(-173)
		} else {
			v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
			if v16 != int32(3) {
				switch l1 {
				case 0, 20:
					if v9 == int32(1) {
						v66 = int32(0)
						v69 = v66
					} else {
						v69 = int32(-373)
					}
				case 1:
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
					if v28 == int32(0) {
						if v9 == int32(1) {
							v66 = int32(0)
							v69 = v66
						} else {
							v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
							if v40 == int32(0) {
								v66 = int32(0)
								v69 = v66
							} else {
								v69 = int32(-373)
							}
						}
					} else {
						v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))))
						if v31 == int32(0) {
							if v9 == int32(1) {
								v66 = int32(0)
								v69 = v66
							} else {
								v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
								if v40 == int32(0) {
									v66 = int32(0)
									v69 = v66
								} else {
									v69 = int32(-373)
								}
							}
						} else {
							v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
							if v34 == int32(0) {
								if v9 == int32(1) {
									v66 = int32(0)
									v69 = v66
								} else {
									v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
									if v40 == int32(0) {
										v66 = int32(0)
										v69 = v66
									} else {
										v69 = int32(-373)
									}
								}
							} else {
								v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 827, 1))))
								if v37 != int32(16) {
									if v9 == int32(1) {
										v66 = int32(0)
										v69 = v66
									} else {
										v69 = int32(-373)
									}
								} else {
									if v9 == int32(1) {
										v66 = int32(0)
										v69 = v66
									} else {
										v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
										if v40 == int32(0) {
											v66 = int32(0)
											v69 = v66
										} else {
											v69 = int32(-373)
										}
									}
								}
							}
						}
					}
				case 2, 3, 4, 6, 11, 12, 13, 14, 15, 16, 22, 55:
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
					if v45 == int32(0) {
						if v11 == int32(0) {
							v66 = int32(0)
							v69 = v66
						} else {
							v69 = int32(-373)
						}
					} else {
						v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))))
						if v48 == int32(0) {
							if v11 == int32(0) {
								v66 = int32(0)
								v69 = v66
							} else {
								v69 = int32(-373)
							}
						} else {
							v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
							if v51 == int32(0) {
								if v11 == int32(0) {
									v66 = int32(0)
									v69 = v66
								} else {
									v69 = int32(-373)
								}
							} else {
								v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 827, 1))))
								if v54 == int32(16) {
									if v11 == int32(0) {
										v66 = int32(0)
										v69 = v66
									} else {
										v69 = int32(-373)
									}
								} else {
									if v9 == int32(1) {
										v66 = int32(0)
										v69 = v66
									} else {
										v69 = int32(-373)
									}
								}
							}
						}
					}
				default:
					v66 = int32(-394)
					v69 = v66
				}
			} else {
				v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
				if base.Ui32(v19) < base.Ui32(int32(4)) {
					switch l1 {
					case 0, 20:
						if v9 == int32(1) {
							v66 = int32(0)
							v69 = v66
						} else {
							v69 = int32(-373)
						}
					case 1:
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
						if v28 == int32(0) {
							if v9 == int32(1) {
								v66 = int32(0)
								v69 = v66
							} else {
								v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
								if v40 == int32(0) {
									v66 = int32(0)
									v69 = v66
								} else {
									v69 = int32(-373)
								}
							}
						} else {
							v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))))
							if v31 == int32(0) {
								if v9 == int32(1) {
									v66 = int32(0)
									v69 = v66
								} else {
									v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
									if v40 == int32(0) {
										v66 = int32(0)
										v69 = v66
									} else {
										v69 = int32(-373)
									}
								}
							} else {
								v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
								if v34 == int32(0) {
									if v9 == int32(1) {
										v66 = int32(0)
										v69 = v66
									} else {
										v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
										if v40 == int32(0) {
											v66 = int32(0)
											v69 = v66
										} else {
											v69 = int32(-373)
										}
									}
								} else {
									v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 827, 1))))
									if v37 != int32(16) {
										if v9 == int32(1) {
											v66 = int32(0)
											v69 = v66
										} else {
											v69 = int32(-373)
										}
									} else {
										if v9 == int32(1) {
											v66 = int32(0)
											v69 = v66
										} else {
											v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
											if v40 == int32(0) {
												v66 = int32(0)
												v69 = v66
											} else {
												v69 = int32(-373)
											}
										}
									}
								}
							}
						}
					case 2, 3, 4, 6, 11, 12, 13, 14, 15, 16, 22, 55:
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
						if v45 == int32(0) {
							if v11 == int32(0) {
								v66 = int32(0)
								v69 = v66
							} else {
								v69 = int32(-373)
							}
						} else {
							v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))))
							if v48 == int32(0) {
								if v11 == int32(0) {
									v66 = int32(0)
									v69 = v66
								} else {
									v69 = int32(-373)
								}
							} else {
								v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
								if v51 == int32(0) {
									if v11 == int32(0) {
										v66 = int32(0)
										v69 = v66
									} else {
										v69 = int32(-373)
									}
								} else {
									v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 827, 1))))
									if v54 == int32(16) {
										if v11 == int32(0) {
											v66 = int32(0)
											v69 = v66
										} else {
											v69 = int32(-373)
										}
									} else {
										if v9 == int32(1) {
											v66 = int32(0)
											v69 = v66
										} else {
											v69 = int32(-373)
										}
									}
								}
							}
						}
					default:
						v66 = int32(-394)
						v69 = v66
					}
				} else {
					switch l1 {
					case 0, 4, 5, 8, 11, 12, 13, 14, 15, 16, 20, 22, 24:
						if v9 == int32(1) {
							v66 = int32(0)
							v69 = v66
						} else {
							v69 = int32(-373)
						}
					case 1, 2, 3, 6, 55:
						if v11 == int32(0) {
							v66 = int32(0)
							v69 = v66
						} else {
							v69 = int32(-373)
						}
					default:
						v66 = int32(-394)
						v69 = v66
					}
				}
			}
		}
		if v69 != 0 {
			v132 = v69
			v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
			if v133 == int32(0) {
				v153 = F_SendAlert_ex(m, l0, int32(2), int32(10))
				mBase = m.M
				v154 = m.ExcPending
				if v154 != 0 {
					return int32(0)
				} else {
					v157 = v132
					return v157
				}
			} else {
				v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 4)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
				v139 = F_SendAlert_ex(m, l0, v133, v136)
				mBase = m.M
				v142 = m.ExcPending
				if v142 != 0 {
					return int32(0)
				} else {
					if v139 == int32(0) {
						v153 = F_SendAlert_ex(m, l0, int32(2), int32(10))
						mBase = m.M
						v154 = m.ExcPending
						if v154 != 0 {
							return int32(0)
						} else {
							v157 = v132
							return v157
						}
					} else {
						v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
						if v145 == int32(2) {
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(8589934602)
						}
						v157 = v132
						return v157
					}
				}
			}
		} else {
			v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
			if v70 != int32(3) {
				switch l1 {
				case 0, 1, 3:
					v95 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 476, 2))))
					v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
					v97 = int32(0)
					v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
					if v98 == v97 {
						v106 = v97
					} else {
						v101 = int32(0)
						v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 237, 1))))
						if v102 == v101 {
							v106 = v101
						} else {
							v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 792, 4)))
							v106 = v105
						}
					}
					v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 480, 4)))
					if v95 != v96+(v106+l2)-v109 {
						v132 = int32(-373)
						v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
						if v133 == int32(0) {
							v153 = F_SendAlert_ex(m, l0, int32(2), int32(10))
							mBase = m.M
							v154 = m.ExcPending
							if v154 != 0 {
								return int32(0)
							} else {
								v157 = v132
								return v157
							}
						} else {
							v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 4)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
							v139 = F_SendAlert_ex(m, l0, v133, v136)
							mBase = m.M
							v142 = m.ExcPending
							if v142 != 0 {
								return int32(0)
							} else {
								if v139 == int32(0) {
									v153 = F_SendAlert_ex(m, l0, int32(2), int32(10))
									mBase = m.M
									v154 = m.ExcPending
									if v154 != 0 {
										return int32(0)
									} else {
										v157 = v132
										return v157
									}
								} else {
									v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
									if v145 == int32(2) {
									} else {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(8589934602)
									}
									v157 = v132
									return v157
								}
							}
						}
					} else {
						v157 = v4
						return v157
					}
				case 2, 4, 5, 11, 12, 13, 14, 15, 16, 20, 22, 55:
					v157 = v4
					return v157
				default:
					v132 = int32(-394)
					v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
					if v133 == int32(0) {
						v153 = F_SendAlert_ex(m, l0, int32(2), int32(10))
						mBase = m.M
						v154 = m.ExcPending
						if v154 != 0 {
							return int32(0)
						} else {
							v157 = v132
							return v157
						}
					} else {
						v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 4)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
						v139 = F_SendAlert_ex(m, l0, v133, v136)
						mBase = m.M
						v142 = m.ExcPending
						if v142 != 0 {
							return int32(0)
						} else {
							if v139 == int32(0) {
								v153 = F_SendAlert_ex(m, l0, int32(2), int32(10))
								mBase = m.M
								v154 = m.ExcPending
								if v154 != 0 {
									return int32(0)
								} else {
									v157 = v132
									return v157
								}
							} else {
								v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
								if v145 == int32(2) {
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(8589934602)
								}
								v157 = v132
								return v157
							}
						}
					}
				}
			} else {
				v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
				if base.Ui32(v73) < base.Ui32(int32(4)) {
					switch l1 {
					case 0, 1, 3:
						v95 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 476, 2))))
						v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
						v97 = int32(0)
						v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
						if v98 == v97 {
							v106 = v97
						} else {
							v101 = int32(0)
							v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 237, 1))))
							if v102 == v101 {
								v106 = v101
							} else {
								v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 792, 4)))
								v106 = v105
							}
						}
						v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 480, 4)))
						if v95 != v96+(v106+l2)-v109 {
							v132 = int32(-373)
							v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
							if v133 == int32(0) {
								v153 = F_SendAlert_ex(m, l0, int32(2), int32(10))
								mBase = m.M
								v154 = m.ExcPending
								if v154 != 0 {
									return int32(0)
								} else {
									v157 = v132
									return v157
								}
							} else {
								v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 4)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
								v139 = F_SendAlert_ex(m, l0, v133, v136)
								mBase = m.M
								v142 = m.ExcPending
								if v142 != 0 {
									return int32(0)
								} else {
									if v139 == int32(0) {
										v153 = F_SendAlert_ex(m, l0, int32(2), int32(10))
										mBase = m.M
										v154 = m.ExcPending
										if v154 != 0 {
											return int32(0)
										} else {
											v157 = v132
											return v157
										}
									} else {
										v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
										if v145 == int32(2) {
										} else {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(8589934602)
										}
										v157 = v132
										return v157
									}
								}
							}
						} else {
							v157 = v4
							return v157
						}
					case 2, 4, 5, 11, 12, 13, 14, 15, 16, 20, 22, 55:
						v157 = v4
						return v157
					default:
						v132 = int32(-394)
						v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
						if v133 == int32(0) {
							v153 = F_SendAlert_ex(m, l0, int32(2), int32(10))
							mBase = m.M
							v154 = m.ExcPending
							if v154 != 0 {
								return int32(0)
							} else {
								v157 = v132
								return v157
							}
						} else {
							v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 4)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
							v139 = F_SendAlert_ex(m, l0, v133, v136)
							mBase = m.M
							v142 = m.ExcPending
							if v142 != 0 {
								return int32(0)
							} else {
								if v139 == int32(0) {
									v153 = F_SendAlert_ex(m, l0, int32(2), int32(10))
									mBase = m.M
									v154 = m.ExcPending
									if v154 != 0 {
										return int32(0)
									} else {
										v157 = v132
										return v157
									}
								} else {
									v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
									if v145 == int32(2) {
									} else {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(8589934602)
									}
									v157 = v132
									return v157
								}
							}
						}
					}
				} else {
					switch l1 {
					case 0, 1, 2, 3, 5, 6, 20:
						v77 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 476, 2))))
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
						v79 = int32(0)
						v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
						if v80 == v79 {
							v88 = v79
						} else {
							v83 = int32(0)
							v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 237, 1))))
							if v84 == v83 {
								v88 = v83
							} else {
								v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 792, 4)))
								v88 = v87
							}
						}
						v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 480, 4)))
						if v77 != v78+(v88+l2)-v91 {
							v132 = int32(-373)
							v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
							if v133 == int32(0) {
								v153 = F_SendAlert_ex(m, l0, int32(2), int32(10))
								mBase = m.M
								v154 = m.ExcPending
								if v154 != 0 {
									return int32(0)
								} else {
									v157 = v132
									return v157
								}
							} else {
								v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 4)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
								v139 = F_SendAlert_ex(m, l0, v133, v136)
								mBase = m.M
								v142 = m.ExcPending
								if v142 != 0 {
									return int32(0)
								} else {
									if v139 == int32(0) {
										v153 = F_SendAlert_ex(m, l0, int32(2), int32(10))
										mBase = m.M
										v154 = m.ExcPending
										if v154 != 0 {
											return int32(0)
										} else {
											v157 = v132
											return v157
										}
									} else {
										v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
										if v145 == int32(2) {
										} else {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(8589934602)
										}
										v157 = v132
										return v157
									}
								}
							}
						} else {
							v157 = v4
							return v157
						}
					case 4, 8, 11, 12, 13, 15, 16, 22, 24, 55:
						v157 = v4
						return v157
					default:
						v132 = int32(-394)
						v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
						if v133 == int32(0) {
							v153 = F_SendAlert_ex(m, l0, int32(2), int32(10))
							mBase = m.M
							v154 = m.ExcPending
							if v154 != 0 {
								return int32(0)
							} else {
								v157 = v132
								return v157
							}
						} else {
							v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 4)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
							v139 = F_SendAlert_ex(m, l0, v133, v136)
							mBase = m.M
							v142 = m.ExcPending
							if v142 != 0 {
								return int32(0)
							} else {
								if v139 == int32(0) {
									v153 = F_SendAlert_ex(m, l0, int32(2), int32(10))
									mBase = m.M
									v154 = m.ExcPending
									if v154 != 0 {
										return int32(0)
									} else {
										v157 = v132
										return v157
									}
								} else {
									v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
									if v145 == int32(2) {
									} else {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(8589934602)
									}
									v157 = v132
									return v157
								}
							}
						}
					}
				}
			}
		}
	} else {
		switch l1 {
		case 0, 1, 3:
			v113 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 476, 2))))
			v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
			v115 = int32(0)
			v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
			if v116 == v115 {
				v124 = v115
			} else {
				v119 = int32(0)
				v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 237, 1))))
				if v120 == v119 {
					v124 = v119
				} else {
					v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 792, 4)))
					v124 = v123
				}
			}
			v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 480, 4)))
			if v113 == v114+(v124+l2)-v127 {
				v157 = v4
				return v157
			} else {
				v132 = int32(-373)
				v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
				if v133 == int32(0) {
					v153 = F_SendAlert_ex(m, l0, int32(2), int32(10))
					mBase = m.M
					v154 = m.ExcPending
					if v154 != 0 {
						return int32(0)
					} else {
						v157 = v132
						return v157
					}
				} else {
					v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 4)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
					v139 = F_SendAlert_ex(m, l0, v133, v136)
					mBase = m.M
					v142 = m.ExcPending
					if v142 != 0 {
						return int32(0)
					} else {
						if v139 == int32(0) {
							v153 = F_SendAlert_ex(m, l0, int32(2), int32(10))
							mBase = m.M
							v154 = m.ExcPending
							if v154 != 0 {
								return int32(0)
							} else {
								v157 = v132
								return v157
							}
						} else {
							v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
							if v145 == int32(2) {
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(8589934602)
							}
							v157 = v132
							return v157
						}
					}
				}
			}
		case 2, 4, 5, 6, 8, 11, 12, 13, 14, 15, 16, 20, 22, 24, 55:
			v157 = v4
			return v157
		default:
			v132 = int32(-394)
			v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
			if v133 == int32(0) {
				v153 = F_SendAlert_ex(m, l0, int32(2), int32(10))
				mBase = m.M
				v154 = m.ExcPending
				if v154 != 0 {
					return int32(0)
				} else {
					v157 = v132
					return v157
				}
			} else {
				v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 4)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
				v139 = F_SendAlert_ex(m, l0, v133, v136)
				mBase = m.M
				v142 = m.ExcPending
				if v142 != 0 {
					return int32(0)
				} else {
					if v139 == int32(0) {
						v153 = F_SendAlert_ex(m, l0, int32(2), int32(10))
						mBase = m.M
						v154 = m.ExcPending
						if v154 != 0 {
							return int32(0)
						} else {
							v157 = v132
							return v157
						}
					} else {
						v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
						if v145 == int32(2) {
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(8589934602)
						}
						v157 = v132
						return v157
					}
				}
			}
		}
	}
}
func F_EncodeExtensions(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v18, v18__h uint64
	_, _ = v18, v18__h
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(2560)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 428, 4))) = v4
	v14 = int32(168)
	base.MemoryCopy(m, v9, int32(15940768), v14)
	base.Simd_p_fx731(m, v9)
	base.MemoryFill(m, v9+int32(432), v4, int32(2120))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2208, 4)))
	if v56 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 464, 4))) = int32(3)
		v59 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 540, 1))) = uint8(v59)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 460, 4))) = int32(15940757)
		v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4477, 1))))
		if v63 != 0 {
			v64 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 480, 1))) = uint8(v64)
		} else {
			v66 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 489, 1))) = uint8(v66)
		}
		v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4478, 1))))
		if v68&int32(1) != 0 {
			v71 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 568, 1))) = uint8(v71)
			v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2212, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 560, 1))) = uint8(v73)
		} else {
			v75 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 569, 1))) = uint8(v75)
		}
	} else {
		v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4476, 1))))
		if v77&int32(1) == int32(0) {
			v82 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 569, 1))) = uint8(v82)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 549, 1))) = uint8(v82)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 529, 1))) = uint8(v82)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 509, 1))) = uint8(v82)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 489, 1))) = uint8(v82)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 469, 1))) = uint8(v82)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 449, 1))) = uint8(v82)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 464, 4))) = int32(3)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 460, 4))) = int32(15940757)
			v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4477, 1))))
			if v100 != 0 {
				v101 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 480, 1))) = uint8(v101)
			} else {
				v103 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 489, 1))) = uint8(v103)
			}
			v105 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 569, 1))) = uint8(v105)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 549, 1))) = uint8(v105)
		}
	}
	v109 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 2549, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 2529, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 2509, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 2489, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 2469, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 2449, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 2429, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 2409, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 2389, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 2369, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 2349, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 2329, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 2309, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 2289, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 2269, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 2249, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 2229, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 2209, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 2189, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 2169, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 2149, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 2129, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 2109, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 2089, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 2069, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 2049, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 2029, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 2009, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1989, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1969, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1949, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1929, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1909, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1889, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1869, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1849, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1829, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1809, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1789, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1769, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1749, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1729, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1709, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1689, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1669, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1649, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1629, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1609, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1589, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1569, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1549, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1529, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1509, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1489, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1469, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1449, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1429, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1409, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1389, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1369, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1349, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1329, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1309, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1289, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1269, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1249, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1229, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1209, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1189, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1169, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1149, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1129, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1109, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1089, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1069, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1049, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1029, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1009, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 989, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 969, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 949, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 929, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 909, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 889, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 869, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 849, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 829, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 809, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 789, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 769, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 749, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 729, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 709, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 689, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 669, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 649, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 629, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 609, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 589, 1))) = uint8(v109)
	v312 = F_SizeASN_Items(m, v9, v9+int32(432), int32(106), v9+int32(428))
	mBase = m.M
	if v312 != 0 {
		v330 = v312
	} else {
		v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 428, 4)))
		if v314 == int32(2) {
			v330 = int32(0)
		} else {
			if l1 == int32(0) {
				if base.Ui32(l2) < base.Ui32(v314) {
					v328 = int32(-132)
				} else {
					v328 = v314
				}
				if l1 != 0 {
					v329 = v328
				} else {
					v329 = v314
				}
				v330 = v329
			} else {
				if base.Ui32(l2) <= base.Ui32(v314-int32(1)) {
					if base.Ui32(l2) < base.Ui32(v314) {
						v328 = int32(-132)
					} else {
						v328 = v314
					}
					if l1 != 0 {
						v329 = v328
					} else {
						v329 = v314
					}
					v330 = v329
				} else {
					v325 = F_SetASN_Items(m, v9, v9+int32(432), int32(106), l1)
					mBase = m.M
					v330 = v314
				}
			}
		}
	}
	m.G0 = v9 + int32(2560)
	return v330
}
func F_EncodePolicyOID(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v114 int32
	_ = v114
	var v121 int32
	_ = v121
	var v128 int32
	_ = v128
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v155 int32
	_ = v155
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v173 int32
	_ = v173
	var v182 int32
	_ = v182
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v198 int32
	_ = v198
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v233 int32
	_ = v233
	var v238 int32
	_ = v238
	var v243 int32
	_ = v243
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v283 int32
	_ = v283
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v316 int32
	_ = v316
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v329 int32
	_ = v329
	var v335 int32
	_ = v335
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v396 int32
	_ = v396
	var v401 int32
	_ = v401
	var v403 int32
	_ = v403
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v415 int32
	_ = v415
	var v421 int32
	_ = v421
	var v428 int32
	_ = v428
	var v435 int32
	_ = v435
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v453 int32
	_ = v453
	var v462 int32
	_ = v462
	var v472 int32
	_ = v472
	var v485 int32
	_ = v485
	var v491 int32
	_ = v491
	var v494 int32
	_ = v494
	var v502 int32
	_ = v502
	v5 = int32(0)
	v16 = m.G0
	v18 = v16 - int32(48)
	m.G0 = v18
	v20 = int32(-173)
	if l0 == v5 {
		v502 = v20
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v18 + int32(48)
	return v502
L2:
	;
	if l1 == int32(0) {
		v502 = v20
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l2 == int32(0) {
		v502 = v20
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if base.Ui32(v27) < base.Ui32(int32(2)) {
		v502 = v20
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v30 = F_strlen(m, l2)
	mBase = m.M
	v32 = v30 + int32(1)
	v33 = F_wolfSSL_Malloc(m, v32)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	return int32(0)
L7:
	;
	if v33 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v502 = int32(-125)
	goto L1
L9:
	;
	goto L10
L10:
	;
	if v32 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	base.MemoryCopy(m, v33, l2, v32)
	goto L13
L12:
	;
	goto L13
L13:
	;
	v41 = int32(0)
	v42 = int32(8861934)
	v44 = v18 + int32(44)
	if v33 != 0 {
		v55 = v33
		goto L17
	} else {
		goto L18
	}
L14:
	;
	F_wolfSSL_Free(m, v33)
	mBase = m.M
	v494 = m.ExcPending
	if v494 != 0 {
		goto L6
	} else {
		goto L133
	}
L15:
	;
	F_wolfSSL_Free(m, v33)
	mBase = m.M
	v491 = m.ExcPending
	if v491 != 0 {
		goto L6
	} else {
		goto L132
	}
L16:
	;
	if v155 != 0 {
		goto L49
	} else {
		goto L50
	}
L17:
	;
	if v55 == int32(0) {
		v155 = v41
		goto L20
	} else {
		goto L21
	}
L18:
	;
	if v44 == int32(0) {
		v55 = v33
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	v55 = v54
	goto L17
L20:
	;
	goto L16
L21:
	;
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))))
	if v58 == int32(0) {
		v155 = v41
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8861934, 0, 1))))
	if v61 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	v108 = int32(0)
	v114 = v103
	goto L36
L24:
	;
	v101 = v55
	v103 = v58
	goto L23
L25:
	;
	goto L26
L26:
	;
	v72 = v58
	v73 = v41
	goto L27
L27:
	;
	v79 = v61
	v81 = int32(8861935)
	goto L30
L28:
	;
	v155 = v41
	goto L20
L29:
	;
	v94 = v73 + int32(1)
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+v94)), 0, 1))))
	if v96 != 0 {
		v72 = v96
		v73 = v94
		goto L27
	} else {
		goto L34
	}
L30:
	;
	if v79&int32(255) == v72 {
		goto L29
	} else {
		goto L32
	}
L31:
	;
	v101 = v55 + v73
	v103 = v72
	goto L23
L32:
	;
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))))
	if v89 != 0 {
		v79 = v89
		v81 = v81 + int32(1)
		goto L30
	} else {
		goto L33
	}
L33:
	;
	goto L31
L34:
	;
	goto L28
L35:
	;
	if v44 == int32(0) {
		v155 = v101
		goto L20
	} else {
		goto L48
	}
L36:
	;
	v121 = v42
	goto L38
L37:
	;
	v140 = v108 + v101
	v141 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 1))) = uint8(v141)
	v146 = v140 + int32(1)
	goto L35
L38:
	;
	v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 1))))
	if v128 != 0 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	if v128 != v114 {
		goto L44
	} else {
		goto L45
	}
L40:
	;
	if v128 != v114 {
		v121 = v121 + int32(1)
		goto L38
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	goto L39
L43:
	;
	goto L42
L44:
	;
	v135 = v108 + int32(1)
	v136 = v101 + v135
	v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 1))))
	if v137 == int32(0) {
		v146 = v136
		goto L35
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	goto L37
L47:
	;
	v108 = v135
	v114 = v137
	goto L36
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4))) = v146
	v155 = v101
	goto L20
L49:
	;
	v165 = v155
	v167 = v5
	v173 = v5
	goto L52
L50:
	;
	v472 = v5
	goto L51
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v472
	F_wolfSSL_Free(m, v33)
	mBase = m.M
	v485 = m.ExcPending
	if v485 != 0 {
		goto L6
	} else {
		goto L131
	}
L52:
	;
	v182 = v165
	goto L55
L53:
	;
	v472 = v335
	goto L51
L54:
	;
	switch v173 {
	case 0:
		goto L75
	case 1:
		goto L74
	default:
		goto L73
	}
L55:
	;
	v187 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 1))))
	v191 = v182 + int32(1)
	v193 = v187 & int32(255)
	if v193 == int32(32) {
		v182 = v191
		goto L55
	} else {
		goto L57
	}
L56:
	;
	v198 = int32(1)
	switch v193 - int32(43) {
	case 0:
		v204 = v198
		goto L60
	default:
		goto L62
	case 2:
		goto L61
	}
L57:
	;
	if base.Ui32(int32(-6)) < base.Ui32(v187-int32(14)) {
		v182 = v191
		goto L55
	} else {
		goto L58
	}
L58:
	;
	goto L56
L59:
	;
	v209 = int32(0)
	v211 = v207 - int32(48)
	if base.Ui32(v211) <= base.Ui32(int32(9)) {
		goto L63
	} else {
		goto L64
	}
L60:
	;
	v205 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 1))))
	v206 = v191
	v207 = v205
	v208 = v204
	goto L59
L61:
	;
	v204 = int32(0)
	goto L60
L62:
	;
	v206 = v191 - int32(1)
	v207 = v187
	v208 = v198
	goto L59
L63:
	;
	v216 = v206 + int32(1)
	v217 = v211
	v218 = v209
	goto L66
L64:
	;
	v233 = v209
	goto L65
L65:
	;
	if v208 != 0 {
		goto L69
	} else {
		goto L70
	}
L66:
	;
	v221 = int32(10)
	v223 = v218*v221 - v217
	v224 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 1))))
	v228 = v224 - int32(48)
	if base.Ui32(v228) < base.Ui32(v221) {
		v216 = v216 + int32(1)
		v217 = v228
		v218 = v223
		goto L66
	} else {
		goto L68
	}
L67:
	;
	v233 = v223
	goto L65
L68:
	;
	goto L67
L69:
	;
	v238 = int32(0) - v233
	goto L71
L70:
	;
	v238 = v233
	goto L71
L71:
	;
	goto L54
L72:
	;
	v348 = int32(0)
	v349 = int32(8861934)
	v351 = v18 + int32(44)
	goto L99
L73:
	;
	if base.Ui32(v238) < base.Ui32(int32(128)) {
		v288 = v238
		v290 = int32(0)
		goto L79
	} else {
		goto L80
	}
L74:
	;
	if base.Ui32(int32(128)) <= base.Ui32(v238) {
		goto L14
	} else {
		goto L77
	}
L75:
	;
	if base.Ui32(int32(3)) <= base.Ui32(v238) {
		goto L14
	} else {
		goto L76
	}
L76:
	;
	v243 = v238 * int32(40)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v167)), 0, 1))) = uint8(v243)
	v335 = v167
	goto L72
L77:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if base.Ui32(v247) < base.Ui32(v167) {
		goto L15
	} else {
		goto L78
	}
L78:
	;
	v249 = l0 + v167
	v250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 1))))
	v251 = v250 + v238
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 1))) = uint8(v251)
	v335 = v167 + int32(1)
	goto L72
L79:
	;
	v291 = v290 + v167
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if base.Ui32(v292) <= base.Ui32(v291) {
		goto L15
	} else {
		goto L90
	}
L80:
	;
	v259 = v238 & int32(127)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))) = uint8(v259)
	v262 = int32(base.Ui32(v238) >> (uint(int32(7)) % 32))
	if base.Ui32(v238) < base.Ui32(int32(16384)) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v288 = v262
	v290 = int32(1)
	goto L79
L82:
	;
	goto L83
L83:
	;
	v267 = v262 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))) = uint8(v267)
	v270 = int32(base.Ui32(v238) >> (uint(int32(14)) % 32))
	if base.Ui32(v238) < base.Ui32(int32(2097152)) {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v288 = v270
	v290 = int32(2)
	goto L79
L85:
	;
	goto L86
L86:
	;
	v275 = v270 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2, 1))) = uint8(v275)
	v278 = int32(base.Ui32(v238) >> (uint(int32(21)) % 32))
	if base.Ui32(v238) < base.Ui32(int32(268435456)) {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v288 = v278
	v290 = int32(3)
	goto L79
L88:
	;
	goto L89
L89:
	;
	v283 = v278 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 3, 1))) = uint8(v283)
	v288 = int32(base.Ui32(v238) >> (uint(int32(28)) % 32))
	v290 = int32(4)
	goto L79
L90:
	;
	if v290 != 0 {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v297 = int32(128)
	goto L93
L92:
	;
	v297 = int32(0)
	goto L93
L93:
	;
	v298 = v297 | v288
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18|v290)), 0, 1))) = uint8(v298)
	v300 = int32(1)
	v309 = l0 + v167
	v310 = v18 | v290
	v316 = v291 - v167 + v300
	goto L94
L94:
	;
	v322 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 1))) = uint8(v322)
	v324 = int32(1)
	v329 = v316 - v324
	if v329 != 0 {
		v309 = v309 + v324
		v310 = v310 - v324
		v316 = v329
		goto L94
	} else {
		goto L96
	}
L95:
	;
	v335 = v167 + (v290 + v300)
	goto L72
L96:
	;
	goto L95
L97:
	;
	if v462 != 0 {
		v165 = v462
		v167 = v335
		v173 = v173 + int32(1)
		goto L52
	} else {
		goto L130
	}
L98:
	;
	if v362 == int32(0) {
		v462 = v348
		goto L101
	} else {
		goto L102
	}
L99:
	;
	if v351 == int32(0) {
		v362 = v348
		goto L98
	} else {
		goto L100
	}
L100:
	;
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 4)))
	v362 = v361
	goto L98
L101:
	;
	goto L97
L102:
	;
	v365 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 1))))
	if v365 == int32(0) {
		v462 = v348
		goto L101
	} else {
		goto L103
	}
L103:
	;
	v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8861934, 0, 1))))
	if v368 == int32(0) {
		goto L105
	} else {
		goto L106
	}
L104:
	;
	v415 = int32(0)
	v421 = v410
	goto L117
L105:
	;
	v408 = v362
	v410 = v365
	goto L104
L106:
	;
	goto L107
L107:
	;
	v379 = v365
	v380 = v348
	goto L108
L108:
	;
	v386 = v368
	v388 = int32(8861935)
	goto L111
L109:
	;
	v462 = v348
	goto L101
L110:
	;
	v401 = v380 + int32(1)
	v403 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362+v401)), 0, 1))))
	if v403 != 0 {
		v379 = v403
		v380 = v401
		goto L108
	} else {
		goto L115
	}
L111:
	;
	if v386&int32(255) == v379 {
		goto L110
	} else {
		goto L113
	}
L112:
	;
	v408 = v362 + v380
	v410 = v379
	goto L104
L113:
	;
	v396 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 1))))
	if v396 != 0 {
		v386 = v396
		v388 = v388 + int32(1)
		goto L111
	} else {
		goto L114
	}
L114:
	;
	goto L112
L115:
	;
	goto L109
L116:
	;
	if v351 == int32(0) {
		v462 = v408
		goto L101
	} else {
		goto L129
	}
L117:
	;
	v428 = v349
	goto L119
L118:
	;
	v447 = v415 + v408
	v448 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 0, 1))) = uint8(v448)
	v453 = v447 + int32(1)
	goto L116
L119:
	;
	v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 0, 1))))
	if v435 != 0 {
		goto L121
	} else {
		goto L122
	}
L120:
	;
	if v435 != v421 {
		goto L125
	} else {
		goto L126
	}
L121:
	;
	if v435 != v421 {
		v428 = v428 + int32(1)
		goto L119
	} else {
		goto L124
	}
L122:
	;
	goto L123
L123:
	;
	goto L120
L124:
	;
	goto L123
L125:
	;
	v442 = v415 + int32(1)
	v443 = v408 + v442
	v444 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 0, 1))))
	if v444 == int32(0) {
		v453 = v443
		goto L116
	} else {
		goto L128
	}
L126:
	;
	goto L127
L127:
	;
	goto L118
L128:
	;
	v415 = v442
	v421 = v444
	goto L117
L129:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 4))) = v453
	v462 = v408
	goto L101
L130:
	;
	goto L53
L131:
	;
	v502 = v41
	goto L1
L132:
	;
	v502 = int32(-132)
	goto L1
L133:
	;
	v502 = int32(-144)
	goto L1
}
func F_EncryptContent(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v119 int32
	_ = v119
	var v126 int32
	_ = v126
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v144 int32
	_ = v144
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v260 int32
	_ = v260
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v278 int32
	_ = v278
	v12 = l11
	v16 = int32(0)
	v24 = m.G0
	v26 = v24 - int32(432)
	m.G0 = v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 76, 4))) = v16
	if base.Ui32(int32(64)) < base.Ui32(l10) {
		v34 = int32(-140)
	} else {
		v34 = v16
	}
	if l3 != 0 {
		v36 = v34
	} else {
		v36 = int32(-173)
	}
	if v36 != 0 {
		v278 = v36
		m.G0 = v26 + int32(432)
		return v278
	} else {
		v37 = int32(-154)
		switch l6 - int32(1) {
		case 0:
			v41 = int32(3)
			if l7 != v41 {
				v278 = v37
				m.G0 = v26 + int32(432)
				return v278
			} else {
				v200 = int32(15938243)
				v201 = int32(12)
				v202 = v41
				v203 = int32(10)
				v206 = int32(0)
				base.MemoryFill(m, v26+int32(80), v206, int32(140))
				v209 = int32(2)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 196, 1))) = uint8(v209)
				if l10 != 0 {
					v212 = l9
				} else {
					v212 = v206
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 168, 4))) = v212
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 128, 4))) = v200
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 132, 4))) = v203
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 208, 4))) = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 188, 2))) = uint16(v12)
				if l10 != 0 {
					v220 = l10
				} else {
					v220 = int32(8)
				}
				if l9 != 0 {
					v222 = v220
				} else {
					v222 = int32(8)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 172, 4))) = v222
				v227 = l1&int32(-8) + int32(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 212, 4))) = v227
				v231 = v26 + int32(100)
				v235 = F_SizeASN_Items(m, int32(15938500), v231, int32(6), v26+int32(76))
				mBase = m.M
				if l2 != 0 {
					if v235 != 0 {
						v278 = v235
						m.G0 = v26 + int32(432)
						return v278
					} else {
						v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 76, 4)))
						v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
						if base.Ui32(v241) < base.Ui32(v240) {
							v278 = int32(-173)
							m.G0 = v26 + int32(432)
							return v278
						} else {
							v245 = F_SetASN_Items(m, int32(15938500), v231, int32(6), l2)
							mBase = m.M
							if v212 == int32(0) {
								v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 168, 4)))
								v249 = F_wc_RNG_GenerateBlock(m, l13, v248, v222)
								mBase = m.M
								v250 = m.ExcPending
								if v250 != 0 {
									return int32(0)
								} else {
									if v249 != 0 {
										v278 = v249
										m.G0 = v26 + int32(432)
										return v278
									} else {
										v251 = v248
										v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 208, 4)))
										if l1 != 0 {
											base.MemoryCopy(m, v253, l0, l1)
										} else {
										}
										if v253 == int32(0) {
										} else {
											v260 = int32(8) - l1&int32(7)
											if v260 == int32(0) {
											} else {
												base.MemoryFill(m, l1+v253, v260, v260)
											}
										}
										v268 = F_wc_CryptKey(m, l4, l5, v251, v222, v12, v202, v253, v227, v201, v26, int32(1), int32(0))
										mBase = m.M
										v269 = m.ExcPending
										if v269 != 0 {
											return int32(0)
										} else {
											if v268 != 0 {
												v270 = v268
											} else {
												v270 = v240
											}
											v278 = v270
											m.G0 = v26 + int32(432)
											return v278
										}
									}
								}
							} else {
								v251 = l9
								v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 208, 4)))
								if l1 != 0 {
									base.MemoryCopy(m, v253, l0, l1)
								} else {
								}
								if v253 == int32(0) {
								} else {
									v260 = int32(8) - l1&int32(7)
									if v260 == int32(0) {
									} else {
										base.MemoryFill(m, l1+v253, v260, v260)
									}
								}
								v268 = F_wc_CryptKey(m, l4, l5, v251, v222, v12, v202, v253, v227, v201, v26, int32(1), int32(0))
								mBase = m.M
								v269 = m.ExcPending
								if v269 != 0 {
									return int32(0)
								} else {
									if v268 != 0 {
										v270 = v268
									} else {
										v270 = v240
									}
									v278 = v270
									m.G0 = v26 + int32(432)
									return v278
								}
							}
						}
					}
				} else {
					if v235 != 0 {
						if v235 != 0 {
							v278 = v235
							m.G0 = v26 + int32(432)
							return v278
						} else {
							v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 76, 4)))
							v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
							if base.Ui32(v241) < base.Ui32(v240) {
								v278 = int32(-173)
								m.G0 = v26 + int32(432)
								return v278
							} else {
								v245 = F_SetASN_Items(m, int32(15938500), v231, int32(6), l2)
								mBase = m.M
								if v212 == int32(0) {
									v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 168, 4)))
									v249 = F_wc_RNG_GenerateBlock(m, l13, v248, v222)
									mBase = m.M
									v250 = m.ExcPending
									if v250 != 0 {
										return int32(0)
									} else {
										if v249 != 0 {
											v278 = v249
											m.G0 = v26 + int32(432)
											return v278
										} else {
											v251 = v248
											v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 208, 4)))
											if l1 != 0 {
												base.MemoryCopy(m, v253, l0, l1)
											} else {
											}
											if v253 == int32(0) {
											} else {
												v260 = int32(8) - l1&int32(7)
												if v260 == int32(0) {
												} else {
													base.MemoryFill(m, l1+v253, v260, v260)
												}
											}
											v268 = F_wc_CryptKey(m, l4, l5, v251, v222, v12, v202, v253, v227, v201, v26, int32(1), int32(0))
											mBase = m.M
											v269 = m.ExcPending
											if v269 != 0 {
												return int32(0)
											} else {
												if v268 != 0 {
													v270 = v268
												} else {
													v270 = v240
												}
												v278 = v270
												m.G0 = v26 + int32(432)
												return v278
											}
										}
									}
								} else {
									v251 = l9
									v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 208, 4)))
									if l1 != 0 {
										base.MemoryCopy(m, v253, l0, l1)
									} else {
									}
									if v253 == int32(0) {
									} else {
										v260 = int32(8) - l1&int32(7)
										if v260 == int32(0) {
										} else {
											base.MemoryFill(m, l1+v253, v260, v260)
										}
									}
									v268 = F_wc_CryptKey(m, l4, l5, v251, v222, v12, v202, v253, v227, v201, v26, int32(1), int32(0))
									mBase = m.M
									v269 = m.ExcPending
									if v269 != 0 {
										return int32(0)
									} else {
										if v268 != 0 {
											v270 = v268
										} else {
											v270 = v240
										}
										v278 = v270
										m.G0 = v26 + int32(432)
										return v278
									}
								}
							}
						}
					} else {
						v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 76, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v236
						v278 = int32(-202)
						m.G0 = v26 + int32(432)
						return v278
					}
				}
			}
		default:
			v278 = v37
			m.G0 = v26 + int32(432)
			return v278
		case 4:
			v49 = int32(5)
			v50 = int32(9)
			switch l7 - int32(3) {
			case 0:
				v200 = int32(15938225)
				v201 = v49
				v202 = v16
				v203 = v50
				v206 = int32(0)
				base.MemoryFill(m, v26+int32(80), v206, int32(140))
				v209 = int32(2)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 196, 1))) = uint8(v209)
				if l10 != 0 {
					v212 = l9
				} else {
					v212 = v206
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 168, 4))) = v212
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 128, 4))) = v200
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 132, 4))) = v203
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 208, 4))) = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 188, 2))) = uint16(v12)
				if l10 != 0 {
					v220 = l10
				} else {
					v220 = int32(8)
				}
				if l9 != 0 {
					v222 = v220
				} else {
					v222 = int32(8)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 172, 4))) = v222
				v227 = l1&int32(-8) + int32(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 212, 4))) = v227
				v231 = v26 + int32(100)
				v235 = F_SizeASN_Items(m, int32(15938500), v231, int32(6), v26+int32(76))
				mBase = m.M
				if l2 != 0 {
					if v235 != 0 {
						v278 = v235
						m.G0 = v26 + int32(432)
						return v278
					} else {
						v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 76, 4)))
						v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
						if base.Ui32(v241) < base.Ui32(v240) {
							v278 = int32(-173)
							m.G0 = v26 + int32(432)
							return v278
						} else {
							v245 = F_SetASN_Items(m, int32(15938500), v231, int32(6), l2)
							mBase = m.M
							if v212 == int32(0) {
								v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 168, 4)))
								v249 = F_wc_RNG_GenerateBlock(m, l13, v248, v222)
								mBase = m.M
								v250 = m.ExcPending
								if v250 != 0 {
									return int32(0)
								} else {
									if v249 != 0 {
										v278 = v249
										m.G0 = v26 + int32(432)
										return v278
									} else {
										v251 = v248
										v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 208, 4)))
										if l1 != 0 {
											base.MemoryCopy(m, v253, l0, l1)
										} else {
										}
										if v253 == int32(0) {
										} else {
											v260 = int32(8) - l1&int32(7)
											if v260 == int32(0) {
											} else {
												base.MemoryFill(m, l1+v253, v260, v260)
											}
										}
										v268 = F_wc_CryptKey(m, l4, l5, v251, v222, v12, v202, v253, v227, v201, v26, int32(1), int32(0))
										mBase = m.M
										v269 = m.ExcPending
										if v269 != 0 {
											return int32(0)
										} else {
											if v268 != 0 {
												v270 = v268
											} else {
												v270 = v240
											}
											v278 = v270
											m.G0 = v26 + int32(432)
											return v278
										}
									}
								}
							} else {
								v251 = l9
								v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 208, 4)))
								if l1 != 0 {
									base.MemoryCopy(m, v253, l0, l1)
								} else {
								}
								if v253 == int32(0) {
								} else {
									v260 = int32(8) - l1&int32(7)
									if v260 == int32(0) {
									} else {
										base.MemoryFill(m, l1+v253, v260, v260)
									}
								}
								v268 = F_wc_CryptKey(m, l4, l5, v251, v222, v12, v202, v253, v227, v201, v26, int32(1), int32(0))
								mBase = m.M
								v269 = m.ExcPending
								if v269 != 0 {
									return int32(0)
								} else {
									if v268 != 0 {
										v270 = v268
									} else {
										v270 = v240
									}
									v278 = v270
									m.G0 = v26 + int32(432)
									return v278
								}
							}
						}
					}
				} else {
					if v235 != 0 {
						if v235 != 0 {
							v278 = v235
							m.G0 = v26 + int32(432)
							return v278
						} else {
							v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 76, 4)))
							v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
							if base.Ui32(v241) < base.Ui32(v240) {
								v278 = int32(-173)
								m.G0 = v26 + int32(432)
								return v278
							} else {
								v245 = F_SetASN_Items(m, int32(15938500), v231, int32(6), l2)
								mBase = m.M
								if v212 == int32(0) {
									v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 168, 4)))
									v249 = F_wc_RNG_GenerateBlock(m, l13, v248, v222)
									mBase = m.M
									v250 = m.ExcPending
									if v250 != 0 {
										return int32(0)
									} else {
										if v249 != 0 {
											v278 = v249
											m.G0 = v26 + int32(432)
											return v278
										} else {
											v251 = v248
											v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 208, 4)))
											if l1 != 0 {
												base.MemoryCopy(m, v253, l0, l1)
											} else {
											}
											if v253 == int32(0) {
											} else {
												v260 = int32(8) - l1&int32(7)
												if v260 == int32(0) {
												} else {
													base.MemoryFill(m, l1+v253, v260, v260)
												}
											}
											v268 = F_wc_CryptKey(m, l4, l5, v251, v222, v12, v202, v253, v227, v201, v26, int32(1), int32(0))
											mBase = m.M
											v269 = m.ExcPending
											if v269 != 0 {
												return int32(0)
											} else {
												if v268 != 0 {
													v270 = v268
												} else {
													v270 = v240
												}
												v278 = v270
												m.G0 = v26 + int32(432)
												return v278
											}
										}
									}
								} else {
									v251 = l9
									v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 208, 4)))
									if l1 != 0 {
										base.MemoryCopy(m, v253, l0, l1)
									} else {
									}
									if v253 == int32(0) {
									} else {
										v260 = int32(8) - l1&int32(7)
										if v260 == int32(0) {
										} else {
											base.MemoryFill(m, l1+v253, v260, v260)
										}
									}
									v268 = F_wc_CryptKey(m, l4, l5, v251, v222, v12, v202, v253, v227, v201, v26, int32(1), int32(0))
									mBase = m.M
									v269 = m.ExcPending
									if v269 != 0 {
										return int32(0)
									} else {
										if v268 != 0 {
											v270 = v268
										} else {
											v270 = v240
										}
										v278 = v270
										m.G0 = v26 + int32(432)
										return v278
									}
								}
							}
						}
					} else {
						v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 76, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v236
						v278 = int32(-202)
						m.G0 = v26 + int32(432)
						return v278
					}
				}
			default:
				v278 = v37
				m.G0 = v26 + int32(432)
				return v278
			case 7:
				v200 = int32(15938234)
				v201 = v49
				v202 = int32(2)
				v203 = v50
				v206 = int32(0)
				base.MemoryFill(m, v26+int32(80), v206, int32(140))
				v209 = int32(2)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 196, 1))) = uint8(v209)
				if l10 != 0 {
					v212 = l9
				} else {
					v212 = v206
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 168, 4))) = v212
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 128, 4))) = v200
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 132, 4))) = v203
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 208, 4))) = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 188, 2))) = uint16(v12)
				if l10 != 0 {
					v220 = l10
				} else {
					v220 = int32(8)
				}
				if l9 != 0 {
					v222 = v220
				} else {
					v222 = int32(8)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 172, 4))) = v222
				v227 = l1&int32(-8) + int32(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 212, 4))) = v227
				v231 = v26 + int32(100)
				v235 = F_SizeASN_Items(m, int32(15938500), v231, int32(6), v26+int32(76))
				mBase = m.M
				if l2 != 0 {
					if v235 != 0 {
						v278 = v235
						m.G0 = v26 + int32(432)
						return v278
					} else {
						v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 76, 4)))
						v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
						if base.Ui32(v241) < base.Ui32(v240) {
							v278 = int32(-173)
							m.G0 = v26 + int32(432)
							return v278
						} else {
							v245 = F_SetASN_Items(m, int32(15938500), v231, int32(6), l2)
							mBase = m.M
							if v212 == int32(0) {
								v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 168, 4)))
								v249 = F_wc_RNG_GenerateBlock(m, l13, v248, v222)
								mBase = m.M
								v250 = m.ExcPending
								if v250 != 0 {
									return int32(0)
								} else {
									if v249 != 0 {
										v278 = v249
										m.G0 = v26 + int32(432)
										return v278
									} else {
										v251 = v248
										v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 208, 4)))
										if l1 != 0 {
											base.MemoryCopy(m, v253, l0, l1)
										} else {
										}
										if v253 == int32(0) {
										} else {
											v260 = int32(8) - l1&int32(7)
											if v260 == int32(0) {
											} else {
												base.MemoryFill(m, l1+v253, v260, v260)
											}
										}
										v268 = F_wc_CryptKey(m, l4, l5, v251, v222, v12, v202, v253, v227, v201, v26, int32(1), int32(0))
										mBase = m.M
										v269 = m.ExcPending
										if v269 != 0 {
											return int32(0)
										} else {
											if v268 != 0 {
												v270 = v268
											} else {
												v270 = v240
											}
											v278 = v270
											m.G0 = v26 + int32(432)
											return v278
										}
									}
								}
							} else {
								v251 = l9
								v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 208, 4)))
								if l1 != 0 {
									base.MemoryCopy(m, v253, l0, l1)
								} else {
								}
								if v253 == int32(0) {
								} else {
									v260 = int32(8) - l1&int32(7)
									if v260 == int32(0) {
									} else {
										base.MemoryFill(m, l1+v253, v260, v260)
									}
								}
								v268 = F_wc_CryptKey(m, l4, l5, v251, v222, v12, v202, v253, v227, v201, v26, int32(1), int32(0))
								mBase = m.M
								v269 = m.ExcPending
								if v269 != 0 {
									return int32(0)
								} else {
									if v268 != 0 {
										v270 = v268
									} else {
										v270 = v240
									}
									v278 = v270
									m.G0 = v26 + int32(432)
									return v278
								}
							}
						}
					}
				} else {
					if v235 != 0 {
						if v235 != 0 {
							v278 = v235
							m.G0 = v26 + int32(432)
							return v278
						} else {
							v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 76, 4)))
							v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
							if base.Ui32(v241) < base.Ui32(v240) {
								v278 = int32(-173)
								m.G0 = v26 + int32(432)
								return v278
							} else {
								v245 = F_SetASN_Items(m, int32(15938500), v231, int32(6), l2)
								mBase = m.M
								if v212 == int32(0) {
									v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 168, 4)))
									v249 = F_wc_RNG_GenerateBlock(m, l13, v248, v222)
									mBase = m.M
									v250 = m.ExcPending
									if v250 != 0 {
										return int32(0)
									} else {
										if v249 != 0 {
											v278 = v249
											m.G0 = v26 + int32(432)
											return v278
										} else {
											v251 = v248
											v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 208, 4)))
											if l1 != 0 {
												base.MemoryCopy(m, v253, l0, l1)
											} else {
											}
											if v253 == int32(0) {
											} else {
												v260 = int32(8) - l1&int32(7)
												if v260 == int32(0) {
												} else {
													base.MemoryFill(m, l1+v253, v260, v260)
												}
											}
											v268 = F_wc_CryptKey(m, l4, l5, v251, v222, v12, v202, v253, v227, v201, v26, int32(1), int32(0))
											mBase = m.M
											v269 = m.ExcPending
											if v269 != 0 {
												return int32(0)
											} else {
												if v268 != 0 {
													v270 = v268
												} else {
													v270 = v240
												}
												v278 = v270
												m.G0 = v26 + int32(432)
												return v278
											}
										}
									}
								} else {
									v251 = l9
									v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 208, 4)))
									if l1 != 0 {
										base.MemoryCopy(m, v253, l0, l1)
									} else {
									}
									if v253 == int32(0) {
									} else {
										v260 = int32(8) - l1&int32(7)
										if v260 == int32(0) {
										} else {
											base.MemoryFill(m, l1+v253, v260, v260)
										}
									}
									v268 = F_wc_CryptKey(m, l4, l5, v251, v222, v12, v202, v253, v227, v201, v26, int32(1), int32(0))
									mBase = m.M
									v269 = m.ExcPending
									if v269 != 0 {
										return int32(0)
									} else {
										if v268 != 0 {
											v270 = v268
										} else {
											v270 = v240
										}
										v278 = v270
										m.G0 = v26 + int32(432)
										return v278
									}
								}
							}
						}
					} else {
						v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 76, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v236
						v278 = int32(-202)
						m.G0 = v26 + int32(432)
						return v278
					}
				}
			case 10:
				v53 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v53
				v59 = base.B2i32(l10 == v53)
				v62 = v59 | base.B2i32(l9 == v53)
				if v62 != 0 {
					v63 = int32(16)
				} else {
					v63 = l10
				}
				if l3 != 0 {
					v64 = v63
				} else {
					v64 = l10
				}
				if base.Ui32(int32(64)) < base.Ui32(v64) {
					v67 = int32(-140)
				} else {
					v67 = v53
				}
				if l3 != 0 {
					v69 = v67
				} else {
					v69 = int32(-173)
				}
				if v69 != 0 {
					v278 = v69
					m.G0 = v26 + int32(432)
					return v278
				} else {
					v71 = int32(-154)
					if l8 <= int32(2142468815) {
						v74 = int32(8)
						if l8 != int32(21728221) {
							if l8 != int32(2097410348) {
								v278 = v71
								m.G0 = v26 + int32(432)
								return v278
							} else {
								v98 = v74
								v99 = int32(15938071)
								v100 = int32(2)
								v101 = int32(5)
								v104 = int32(0)
								base.MemoryFill(m, v26+int32(80), v104, int32(340))
								v107 = int32(2)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 256, 1))) = uint8(v107)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 232, 4))) = v64
								v110 = int32(9)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 192, 4))) = v110
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 188, 4))) = int32(15938216)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 128, 4))) = int32(15938253)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 132, 4))) = v110
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 248, 2))) = uint16(v12)
								v119 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 277, 1))) = uint8(v119)
								if v104 < l12 {
									v126 = base.I32_rotl(l12-int32(206212061), int32(8))
									if base.Ui32(int32(3)) < base.Ui32(v126) {
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 312, 4))) = int32(8)
										v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126<<(uint(int32(2))%32)+int32(18534864))), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 308, 4))) = v135
									}
								} else {
									v137 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 337, 1))) = uint8(v137)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 317, 1))) = uint8(v137)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 297, 1))) = uint8(v137)
								}
								v144 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 408, 4))) = v144
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 388, 4))) = v144
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 372, 4))) = v101
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 368, 4))) = v99
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 392, 4))) = v98
								v153 = (v98 - int32(1)) & l1
								v154 = v98 - v153
								v155 = v154 + l1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 412, 4))) = v155
								v159 = v26 + int32(100)
								v161 = F_SizeASN_Items(m, int32(15940340), v159, int32(16), v26)
								mBase = m.M
								if l2 != 0 {
									if v161 != 0 {
										v278 = v161
										m.G0 = v26 + int32(432)
										return v278
									} else {
										v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
										v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
										if base.Ui32(v167) < base.Ui32(v166) {
											v278 = int32(-173)
											m.G0 = v26 + int32(432)
											return v278
										} else {
											v171 = F_SetASN_Items(m, int32(15940340), v159, int32(16), l2)
											mBase = m.M
											v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 228, 4)))
											if v62 == int32(0) {
												if l10 == v53 {
												} else {
													base.MemoryCopy(m, v172, l9, l10)
												}
												v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 388, 4)))
												v182 = F_wc_RNG_GenerateBlock(m, l13, v181, v98)
												mBase = m.M
												v183 = m.ExcPending
												if v183 != 0 {
													return int32(0)
												} else {
													if v182 != 0 {
														v278 = v182
														m.G0 = v26 + int32(432)
														return v278
													} else {
														v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 408, 4)))
														if l1 != 0 {
															base.MemoryCopy(m, v184, l0, l1)
														} else {
														}
														if v98 == v153 {
														} else {
															if v184 == int32(0) {
															} else {
																if v154 == int32(0) {
																} else {
																	base.MemoryFill(m, l1+v184, v154, v154)
																}
															}
														}
														v195 = F_wc_CryptKey(m, l4, l5, v172, v64, v12, v100, v184, v155, int32(6), v181, int32(1), l12)
														mBase = m.M
														v196 = m.ExcPending
														if v196 != 0 {
															return int32(0)
														} else {
															if v195 != 0 {
																v197 = v195
															} else {
																v197 = v166
															}
															v278 = v197
															m.G0 = v26 + int32(432)
															return v278
														}
													}
												}
											} else {
												v176 = F_wc_RNG_GenerateBlock(m, l13, v172, v64)
												mBase = m.M
												v179 = m.ExcPending
												if v179 != 0 {
													return int32(0)
												} else {
													if v176 != 0 {
														v278 = v176
														m.G0 = v26 + int32(432)
														return v278
													} else {
														v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 388, 4)))
														v182 = F_wc_RNG_GenerateBlock(m, l13, v181, v98)
														mBase = m.M
														v183 = m.ExcPending
														if v183 != 0 {
															return int32(0)
														} else {
															if v182 != 0 {
																v278 = v182
																m.G0 = v26 + int32(432)
																return v278
															} else {
																v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 408, 4)))
																if l1 != 0 {
																	base.MemoryCopy(m, v184, l0, l1)
																} else {
																}
																if v98 == v153 {
																} else {
																	if v184 == int32(0) {
																	} else {
																		if v154 == int32(0) {
																		} else {
																			base.MemoryFill(m, l1+v184, v154, v154)
																		}
																	}
																}
																v195 = F_wc_CryptKey(m, l4, l5, v172, v64, v12, v100, v184, v155, int32(6), v181, int32(1), l12)
																mBase = m.M
																v196 = m.ExcPending
																if v196 != 0 {
																	return int32(0)
																} else {
																	if v195 != 0 {
																		v197 = v195
																	} else {
																		v197 = v166
																	}
																	v278 = v197
																	m.G0 = v26 + int32(432)
																	return v278
																}
															}
														}
													}
												}
											}
										}
									}
								} else {
									if v161 != 0 {
										if v161 != 0 {
											v278 = v161
											m.G0 = v26 + int32(432)
											return v278
										} else {
											v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
											v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
											if base.Ui32(v167) < base.Ui32(v166) {
												v278 = int32(-173)
												m.G0 = v26 + int32(432)
												return v278
											} else {
												v171 = F_SetASN_Items(m, int32(15940340), v159, int32(16), l2)
												mBase = m.M
												v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 228, 4)))
												if v62 == int32(0) {
													if l10 == v53 {
													} else {
														base.MemoryCopy(m, v172, l9, l10)
													}
													v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 388, 4)))
													v182 = F_wc_RNG_GenerateBlock(m, l13, v181, v98)
													mBase = m.M
													v183 = m.ExcPending
													if v183 != 0 {
														return int32(0)
													} else {
														if v182 != 0 {
															v278 = v182
															m.G0 = v26 + int32(432)
															return v278
														} else {
															v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 408, 4)))
															if l1 != 0 {
																base.MemoryCopy(m, v184, l0, l1)
															} else {
															}
															if v98 == v153 {
															} else {
																if v184 == int32(0) {
																} else {
																	if v154 == int32(0) {
																	} else {
																		base.MemoryFill(m, l1+v184, v154, v154)
																	}
																}
															}
															v195 = F_wc_CryptKey(m, l4, l5, v172, v64, v12, v100, v184, v155, int32(6), v181, int32(1), l12)
															mBase = m.M
															v196 = m.ExcPending
															if v196 != 0 {
																return int32(0)
															} else {
																if v195 != 0 {
																	v197 = v195
																} else {
																	v197 = v166
																}
																v278 = v197
																m.G0 = v26 + int32(432)
																return v278
															}
														}
													}
												} else {
													v176 = F_wc_RNG_GenerateBlock(m, l13, v172, v64)
													mBase = m.M
													v179 = m.ExcPending
													if v179 != 0 {
														return int32(0)
													} else {
														if v176 != 0 {
															v278 = v176
															m.G0 = v26 + int32(432)
															return v278
														} else {
															v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 388, 4)))
															v182 = F_wc_RNG_GenerateBlock(m, l13, v181, v98)
															mBase = m.M
															v183 = m.ExcPending
															if v183 != 0 {
																return int32(0)
															} else {
																if v182 != 0 {
																	v278 = v182
																	m.G0 = v26 + int32(432)
																	return v278
																} else {
																	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 408, 4)))
																	if l1 != 0 {
																		base.MemoryCopy(m, v184, l0, l1)
																	} else {
																	}
																	if v98 == v153 {
																	} else {
																		if v184 == int32(0) {
																		} else {
																			if v154 == int32(0) {
																			} else {
																				base.MemoryFill(m, l1+v184, v154, v154)
																			}
																		}
																	}
																	v195 = F_wc_CryptKey(m, l4, l5, v172, v64, v12, v100, v184, v155, int32(6), v181, int32(1), l12)
																	mBase = m.M
																	v196 = m.ExcPending
																	if v196 != 0 {
																		return int32(0)
																	} else {
																		if v195 != 0 {
																			v197 = v195
																		} else {
																			v197 = v166
																		}
																		v278 = v197
																		m.G0 = v26 + int32(432)
																		return v278
																	}
																}
															}
														}
													}
												}
											}
										}
									} else {
										v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v162
										v278 = int32(-202)
										m.G0 = v26 + int32(432)
										return v278
									}
								}
							}
						} else {
							v98 = v74
							v99 = int32(15938076)
							v100 = int32(3)
							v101 = int32(8)
							v104 = int32(0)
							base.MemoryFill(m, v26+int32(80), v104, int32(340))
							v107 = int32(2)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 256, 1))) = uint8(v107)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 232, 4))) = v64
							v110 = int32(9)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 192, 4))) = v110
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 188, 4))) = int32(15938216)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 128, 4))) = int32(15938253)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 132, 4))) = v110
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 248, 2))) = uint16(v12)
							v119 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 277, 1))) = uint8(v119)
							if v104 < l12 {
								v126 = base.I32_rotl(l12-int32(206212061), int32(8))
								if base.Ui32(int32(3)) < base.Ui32(v126) {
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 312, 4))) = int32(8)
									v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126<<(uint(int32(2))%32)+int32(18534864))), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 308, 4))) = v135
								}
							} else {
								v137 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 337, 1))) = uint8(v137)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 317, 1))) = uint8(v137)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 297, 1))) = uint8(v137)
							}
							v144 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 408, 4))) = v144
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 388, 4))) = v144
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 372, 4))) = v101
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 368, 4))) = v99
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 392, 4))) = v98
							v153 = (v98 - int32(1)) & l1
							v154 = v98 - v153
							v155 = v154 + l1
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 412, 4))) = v155
							v159 = v26 + int32(100)
							v161 = F_SizeASN_Items(m, int32(15940340), v159, int32(16), v26)
							mBase = m.M
							if l2 != 0 {
								if v161 != 0 {
									v278 = v161
									m.G0 = v26 + int32(432)
									return v278
								} else {
									v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
									v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
									if base.Ui32(v167) < base.Ui32(v166) {
										v278 = int32(-173)
										m.G0 = v26 + int32(432)
										return v278
									} else {
										v171 = F_SetASN_Items(m, int32(15940340), v159, int32(16), l2)
										mBase = m.M
										v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 228, 4)))
										if v62 == int32(0) {
											if l10 == v53 {
											} else {
												base.MemoryCopy(m, v172, l9, l10)
											}
											v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 388, 4)))
											v182 = F_wc_RNG_GenerateBlock(m, l13, v181, v98)
											mBase = m.M
											v183 = m.ExcPending
											if v183 != 0 {
												return int32(0)
											} else {
												if v182 != 0 {
													v278 = v182
													m.G0 = v26 + int32(432)
													return v278
												} else {
													v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 408, 4)))
													if l1 != 0 {
														base.MemoryCopy(m, v184, l0, l1)
													} else {
													}
													if v98 == v153 {
													} else {
														if v184 == int32(0) {
														} else {
															if v154 == int32(0) {
															} else {
																base.MemoryFill(m, l1+v184, v154, v154)
															}
														}
													}
													v195 = F_wc_CryptKey(m, l4, l5, v172, v64, v12, v100, v184, v155, int32(6), v181, int32(1), l12)
													mBase = m.M
													v196 = m.ExcPending
													if v196 != 0 {
														return int32(0)
													} else {
														if v195 != 0 {
															v197 = v195
														} else {
															v197 = v166
														}
														v278 = v197
														m.G0 = v26 + int32(432)
														return v278
													}
												}
											}
										} else {
											v176 = F_wc_RNG_GenerateBlock(m, l13, v172, v64)
											mBase = m.M
											v179 = m.ExcPending
											if v179 != 0 {
												return int32(0)
											} else {
												if v176 != 0 {
													v278 = v176
													m.G0 = v26 + int32(432)
													return v278
												} else {
													v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 388, 4)))
													v182 = F_wc_RNG_GenerateBlock(m, l13, v181, v98)
													mBase = m.M
													v183 = m.ExcPending
													if v183 != 0 {
														return int32(0)
													} else {
														if v182 != 0 {
															v278 = v182
															m.G0 = v26 + int32(432)
															return v278
														} else {
															v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 408, 4)))
															if l1 != 0 {
																base.MemoryCopy(m, v184, l0, l1)
															} else {
															}
															if v98 == v153 {
															} else {
																if v184 == int32(0) {
																} else {
																	if v154 == int32(0) {
																	} else {
																		base.MemoryFill(m, l1+v184, v154, v154)
																	}
																}
															}
															v195 = F_wc_CryptKey(m, l4, l5, v172, v64, v12, v100, v184, v155, int32(6), v181, int32(1), l12)
															mBase = m.M
															v196 = m.ExcPending
															if v196 != 0 {
																return int32(0)
															} else {
																if v195 != 0 {
																	v197 = v195
																} else {
																	v197 = v166
																}
																v278 = v197
																m.G0 = v26 + int32(432)
																return v278
															}
														}
													}
												}
											}
										}
									}
								}
							} else {
								if v161 != 0 {
									if v161 != 0 {
										v278 = v161
										m.G0 = v26 + int32(432)
										return v278
									} else {
										v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
										v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
										if base.Ui32(v167) < base.Ui32(v166) {
											v278 = int32(-173)
											m.G0 = v26 + int32(432)
											return v278
										} else {
											v171 = F_SetASN_Items(m, int32(15940340), v159, int32(16), l2)
											mBase = m.M
											v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 228, 4)))
											if v62 == int32(0) {
												if l10 == v53 {
												} else {
													base.MemoryCopy(m, v172, l9, l10)
												}
												v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 388, 4)))
												v182 = F_wc_RNG_GenerateBlock(m, l13, v181, v98)
												mBase = m.M
												v183 = m.ExcPending
												if v183 != 0 {
													return int32(0)
												} else {
													if v182 != 0 {
														v278 = v182
														m.G0 = v26 + int32(432)
														return v278
													} else {
														v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 408, 4)))
														if l1 != 0 {
															base.MemoryCopy(m, v184, l0, l1)
														} else {
														}
														if v98 == v153 {
														} else {
															if v184 == int32(0) {
															} else {
																if v154 == int32(0) {
																} else {
																	base.MemoryFill(m, l1+v184, v154, v154)
																}
															}
														}
														v195 = F_wc_CryptKey(m, l4, l5, v172, v64, v12, v100, v184, v155, int32(6), v181, int32(1), l12)
														mBase = m.M
														v196 = m.ExcPending
														if v196 != 0 {
															return int32(0)
														} else {
															if v195 != 0 {
																v197 = v195
															} else {
																v197 = v166
															}
															v278 = v197
															m.G0 = v26 + int32(432)
															return v278
														}
													}
												}
											} else {
												v176 = F_wc_RNG_GenerateBlock(m, l13, v172, v64)
												mBase = m.M
												v179 = m.ExcPending
												if v179 != 0 {
													return int32(0)
												} else {
													if v176 != 0 {
														v278 = v176
														m.G0 = v26 + int32(432)
														return v278
													} else {
														v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 388, 4)))
														v182 = F_wc_RNG_GenerateBlock(m, l13, v181, v98)
														mBase = m.M
														v183 = m.ExcPending
														if v183 != 0 {
															return int32(0)
														} else {
															if v182 != 0 {
																v278 = v182
																m.G0 = v26 + int32(432)
																return v278
															} else {
																v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 408, 4)))
																if l1 != 0 {
																	base.MemoryCopy(m, v184, l0, l1)
																} else {
																}
																if v98 == v153 {
																} else {
																	if v184 == int32(0) {
																	} else {
																		if v154 == int32(0) {
																		} else {
																			base.MemoryFill(m, l1+v184, v154, v154)
																		}
																	}
																}
																v195 = F_wc_CryptKey(m, l4, l5, v172, v64, v12, v100, v184, v155, int32(6), v181, int32(1), l12)
																mBase = m.M
																v196 = m.ExcPending
																if v196 != 0 {
																	return int32(0)
																} else {
																	if v195 != 0 {
																		v197 = v195
																	} else {
																		v197 = v166
																	}
																	v278 = v197
																	m.G0 = v26 + int32(432)
																	return v278
																}
															}
														}
													}
												}
											}
										}
									}
								} else {
									v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v162
									v278 = int32(-202)
									m.G0 = v26 + int32(432)
									return v278
								}
							}
						}
					} else {
						if l8 != int32(2142468816) {
							if l8 != int32(2142468856) {
								v278 = v71
								m.G0 = v26 + int32(432)
								return v278
							} else {
								v98 = int32(16)
								v99 = int32(15938017)
								v100 = int32(5)
								v101 = int32(9)
								v104 = int32(0)
								base.MemoryFill(m, v26+int32(80), v104, int32(340))
								v107 = int32(2)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 256, 1))) = uint8(v107)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 232, 4))) = v64
								v110 = int32(9)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 192, 4))) = v110
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 188, 4))) = int32(15938216)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 128, 4))) = int32(15938253)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 132, 4))) = v110
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 248, 2))) = uint16(v12)
								v119 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 277, 1))) = uint8(v119)
								if v104 < l12 {
									v126 = base.I32_rotl(l12-int32(206212061), int32(8))
									if base.Ui32(int32(3)) < base.Ui32(v126) {
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 312, 4))) = int32(8)
										v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126<<(uint(int32(2))%32)+int32(18534864))), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 308, 4))) = v135
									}
								} else {
									v137 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 337, 1))) = uint8(v137)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 317, 1))) = uint8(v137)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 297, 1))) = uint8(v137)
								}
								v144 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 408, 4))) = v144
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 388, 4))) = v144
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 372, 4))) = v101
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 368, 4))) = v99
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 392, 4))) = v98
								v153 = (v98 - int32(1)) & l1
								v154 = v98 - v153
								v155 = v154 + l1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 412, 4))) = v155
								v159 = v26 + int32(100)
								v161 = F_SizeASN_Items(m, int32(15940340), v159, int32(16), v26)
								mBase = m.M
								if l2 != 0 {
									if v161 != 0 {
										v278 = v161
										m.G0 = v26 + int32(432)
										return v278
									} else {
										v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
										v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
										if base.Ui32(v167) < base.Ui32(v166) {
											v278 = int32(-173)
											m.G0 = v26 + int32(432)
											return v278
										} else {
											v171 = F_SetASN_Items(m, int32(15940340), v159, int32(16), l2)
											mBase = m.M
											v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 228, 4)))
											if v62 == int32(0) {
												if l10 == v53 {
												} else {
													base.MemoryCopy(m, v172, l9, l10)
												}
												v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 388, 4)))
												v182 = F_wc_RNG_GenerateBlock(m, l13, v181, v98)
												mBase = m.M
												v183 = m.ExcPending
												if v183 != 0 {
													return int32(0)
												} else {
													if v182 != 0 {
														v278 = v182
														m.G0 = v26 + int32(432)
														return v278
													} else {
														v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 408, 4)))
														if l1 != 0 {
															base.MemoryCopy(m, v184, l0, l1)
														} else {
														}
														if v98 == v153 {
														} else {
															if v184 == int32(0) {
															} else {
																if v154 == int32(0) {
																} else {
																	base.MemoryFill(m, l1+v184, v154, v154)
																}
															}
														}
														v195 = F_wc_CryptKey(m, l4, l5, v172, v64, v12, v100, v184, v155, int32(6), v181, int32(1), l12)
														mBase = m.M
														v196 = m.ExcPending
														if v196 != 0 {
															return int32(0)
														} else {
															if v195 != 0 {
																v197 = v195
															} else {
																v197 = v166
															}
															v278 = v197
															m.G0 = v26 + int32(432)
															return v278
														}
													}
												}
											} else {
												v176 = F_wc_RNG_GenerateBlock(m, l13, v172, v64)
												mBase = m.M
												v179 = m.ExcPending
												if v179 != 0 {
													return int32(0)
												} else {
													if v176 != 0 {
														v278 = v176
														m.G0 = v26 + int32(432)
														return v278
													} else {
														v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 388, 4)))
														v182 = F_wc_RNG_GenerateBlock(m, l13, v181, v98)
														mBase = m.M
														v183 = m.ExcPending
														if v183 != 0 {
															return int32(0)
														} else {
															if v182 != 0 {
																v278 = v182
																m.G0 = v26 + int32(432)
																return v278
															} else {
																v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 408, 4)))
																if l1 != 0 {
																	base.MemoryCopy(m, v184, l0, l1)
																} else {
																}
																if v98 == v153 {
																} else {
																	if v184 == int32(0) {
																	} else {
																		if v154 == int32(0) {
																		} else {
																			base.MemoryFill(m, l1+v184, v154, v154)
																		}
																	}
																}
																v195 = F_wc_CryptKey(m, l4, l5, v172, v64, v12, v100, v184, v155, int32(6), v181, int32(1), l12)
																mBase = m.M
																v196 = m.ExcPending
																if v196 != 0 {
																	return int32(0)
																} else {
																	if v195 != 0 {
																		v197 = v195
																	} else {
																		v197 = v166
																	}
																	v278 = v197
																	m.G0 = v26 + int32(432)
																	return v278
																}
															}
														}
													}
												}
											}
										}
									}
								} else {
									if v161 != 0 {
										if v161 != 0 {
											v278 = v161
											m.G0 = v26 + int32(432)
											return v278
										} else {
											v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
											v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
											if base.Ui32(v167) < base.Ui32(v166) {
												v278 = int32(-173)
												m.G0 = v26 + int32(432)
												return v278
											} else {
												v171 = F_SetASN_Items(m, int32(15940340), v159, int32(16), l2)
												mBase = m.M
												v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 228, 4)))
												if v62 == int32(0) {
													if l10 == v53 {
													} else {
														base.MemoryCopy(m, v172, l9, l10)
													}
													v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 388, 4)))
													v182 = F_wc_RNG_GenerateBlock(m, l13, v181, v98)
													mBase = m.M
													v183 = m.ExcPending
													if v183 != 0 {
														return int32(0)
													} else {
														if v182 != 0 {
															v278 = v182
															m.G0 = v26 + int32(432)
															return v278
														} else {
															v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 408, 4)))
															if l1 != 0 {
																base.MemoryCopy(m, v184, l0, l1)
															} else {
															}
															if v98 == v153 {
															} else {
																if v184 == int32(0) {
																} else {
																	if v154 == int32(0) {
																	} else {
																		base.MemoryFill(m, l1+v184, v154, v154)
																	}
																}
															}
															v195 = F_wc_CryptKey(m, l4, l5, v172, v64, v12, v100, v184, v155, int32(6), v181, int32(1), l12)
															mBase = m.M
															v196 = m.ExcPending
															if v196 != 0 {
																return int32(0)
															} else {
																if v195 != 0 {
																	v197 = v195
																} else {
																	v197 = v166
																}
																v278 = v197
																m.G0 = v26 + int32(432)
																return v278
															}
														}
													}
												} else {
													v176 = F_wc_RNG_GenerateBlock(m, l13, v172, v64)
													mBase = m.M
													v179 = m.ExcPending
													if v179 != 0 {
														return int32(0)
													} else {
														if v176 != 0 {
															v278 = v176
															m.G0 = v26 + int32(432)
															return v278
														} else {
															v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 388, 4)))
															v182 = F_wc_RNG_GenerateBlock(m, l13, v181, v98)
															mBase = m.M
															v183 = m.ExcPending
															if v183 != 0 {
																return int32(0)
															} else {
																if v182 != 0 {
																	v278 = v182
																	m.G0 = v26 + int32(432)
																	return v278
																} else {
																	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 408, 4)))
																	if l1 != 0 {
																		base.MemoryCopy(m, v184, l0, l1)
																	} else {
																	}
																	if v98 == v153 {
																	} else {
																		if v184 == int32(0) {
																		} else {
																			if v154 == int32(0) {
																			} else {
																				base.MemoryFill(m, l1+v184, v154, v154)
																			}
																		}
																	}
																	v195 = F_wc_CryptKey(m, l4, l5, v172, v64, v12, v100, v184, v155, int32(6), v181, int32(1), l12)
																	mBase = m.M
																	v196 = m.ExcPending
																	if v196 != 0 {
																		return int32(0)
																	} else {
																		if v195 != 0 {
																			v197 = v195
																		} else {
																			v197 = v166
																		}
																		v278 = v197
																		m.G0 = v26 + int32(432)
																		return v278
																	}
																}
															}
														}
													}
												}
											}
										}
									} else {
										v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v162
										v278 = int32(-202)
										m.G0 = v26 + int32(432)
										return v278
									}
								}
							}
						} else {
							v98 = int32(16)
							v99 = int32(15938035)
							v100 = int32(4)
							v101 = int32(9)
							v104 = int32(0)
							base.MemoryFill(m, v26+int32(80), v104, int32(340))
							v107 = int32(2)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 256, 1))) = uint8(v107)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 232, 4))) = v64
							v110 = int32(9)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 192, 4))) = v110
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 188, 4))) = int32(15938216)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 128, 4))) = int32(15938253)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 132, 4))) = v110
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 248, 2))) = uint16(v12)
							v119 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 277, 1))) = uint8(v119)
							if v104 < l12 {
								v126 = base.I32_rotl(l12-int32(206212061), int32(8))
								if base.Ui32(int32(3)) < base.Ui32(v126) {
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 312, 4))) = int32(8)
									v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126<<(uint(int32(2))%32)+int32(18534864))), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 308, 4))) = v135
								}
							} else {
								v137 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 337, 1))) = uint8(v137)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 317, 1))) = uint8(v137)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 297, 1))) = uint8(v137)
							}
							v144 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 408, 4))) = v144
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 388, 4))) = v144
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 372, 4))) = v101
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 368, 4))) = v99
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 392, 4))) = v98
							v153 = (v98 - int32(1)) & l1
							v154 = v98 - v153
							v155 = v154 + l1
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 412, 4))) = v155
							v159 = v26 + int32(100)
							v161 = F_SizeASN_Items(m, int32(15940340), v159, int32(16), v26)
							mBase = m.M
							if l2 != 0 {
								if v161 != 0 {
									v278 = v161
									m.G0 = v26 + int32(432)
									return v278
								} else {
									v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
									v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
									if base.Ui32(v167) < base.Ui32(v166) {
										v278 = int32(-173)
										m.G0 = v26 + int32(432)
										return v278
									} else {
										v171 = F_SetASN_Items(m, int32(15940340), v159, int32(16), l2)
										mBase = m.M
										v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 228, 4)))
										if v62 == int32(0) {
											if l10 == v53 {
											} else {
												base.MemoryCopy(m, v172, l9, l10)
											}
											v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 388, 4)))
											v182 = F_wc_RNG_GenerateBlock(m, l13, v181, v98)
											mBase = m.M
											v183 = m.ExcPending
											if v183 != 0 {
												return int32(0)
											} else {
												if v182 != 0 {
													v278 = v182
													m.G0 = v26 + int32(432)
													return v278
												} else {
													v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 408, 4)))
													if l1 != 0 {
														base.MemoryCopy(m, v184, l0, l1)
													} else {
													}
													if v98 == v153 {
													} else {
														if v184 == int32(0) {
														} else {
															if v154 == int32(0) {
															} else {
																base.MemoryFill(m, l1+v184, v154, v154)
															}
														}
													}
													v195 = F_wc_CryptKey(m, l4, l5, v172, v64, v12, v100, v184, v155, int32(6), v181, int32(1), l12)
													mBase = m.M
													v196 = m.ExcPending
													if v196 != 0 {
														return int32(0)
													} else {
														if v195 != 0 {
															v197 = v195
														} else {
															v197 = v166
														}
														v278 = v197
														m.G0 = v26 + int32(432)
														return v278
													}
												}
											}
										} else {
											v176 = F_wc_RNG_GenerateBlock(m, l13, v172, v64)
											mBase = m.M
											v179 = m.ExcPending
											if v179 != 0 {
												return int32(0)
											} else {
												if v176 != 0 {
													v278 = v176
													m.G0 = v26 + int32(432)
													return v278
												} else {
													v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 388, 4)))
													v182 = F_wc_RNG_GenerateBlock(m, l13, v181, v98)
													mBase = m.M
													v183 = m.ExcPending
													if v183 != 0 {
														return int32(0)
													} else {
														if v182 != 0 {
															v278 = v182
															m.G0 = v26 + int32(432)
															return v278
														} else {
															v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 408, 4)))
															if l1 != 0 {
																base.MemoryCopy(m, v184, l0, l1)
															} else {
															}
															if v98 == v153 {
															} else {
																if v184 == int32(0) {
																} else {
																	if v154 == int32(0) {
																	} else {
																		base.MemoryFill(m, l1+v184, v154, v154)
																	}
																}
															}
															v195 = F_wc_CryptKey(m, l4, l5, v172, v64, v12, v100, v184, v155, int32(6), v181, int32(1), l12)
															mBase = m.M
															v196 = m.ExcPending
															if v196 != 0 {
																return int32(0)
															} else {
																if v195 != 0 {
																	v197 = v195
																} else {
																	v197 = v166
																}
																v278 = v197
																m.G0 = v26 + int32(432)
																return v278
															}
														}
													}
												}
											}
										}
									}
								}
							} else {
								if v161 != 0 {
									if v161 != 0 {
										v278 = v161
										m.G0 = v26 + int32(432)
										return v278
									} else {
										v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
										v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
										if base.Ui32(v167) < base.Ui32(v166) {
											v278 = int32(-173)
											m.G0 = v26 + int32(432)
											return v278
										} else {
											v171 = F_SetASN_Items(m, int32(15940340), v159, int32(16), l2)
											mBase = m.M
											v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 228, 4)))
											if v62 == int32(0) {
												if l10 == v53 {
												} else {
													base.MemoryCopy(m, v172, l9, l10)
												}
												v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 388, 4)))
												v182 = F_wc_RNG_GenerateBlock(m, l13, v181, v98)
												mBase = m.M
												v183 = m.ExcPending
												if v183 != 0 {
													return int32(0)
												} else {
													if v182 != 0 {
														v278 = v182
														m.G0 = v26 + int32(432)
														return v278
													} else {
														v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 408, 4)))
														if l1 != 0 {
															base.MemoryCopy(m, v184, l0, l1)
														} else {
														}
														if v98 == v153 {
														} else {
															if v184 == int32(0) {
															} else {
																if v154 == int32(0) {
																} else {
																	base.MemoryFill(m, l1+v184, v154, v154)
																}
															}
														}
														v195 = F_wc_CryptKey(m, l4, l5, v172, v64, v12, v100, v184, v155, int32(6), v181, int32(1), l12)
														mBase = m.M
														v196 = m.ExcPending
														if v196 != 0 {
															return int32(0)
														} else {
															if v195 != 0 {
																v197 = v195
															} else {
																v197 = v166
															}
															v278 = v197
															m.G0 = v26 + int32(432)
															return v278
														}
													}
												}
											} else {
												v176 = F_wc_RNG_GenerateBlock(m, l13, v172, v64)
												mBase = m.M
												v179 = m.ExcPending
												if v179 != 0 {
													return int32(0)
												} else {
													if v176 != 0 {
														v278 = v176
														m.G0 = v26 + int32(432)
														return v278
													} else {
														v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 388, 4)))
														v182 = F_wc_RNG_GenerateBlock(m, l13, v181, v98)
														mBase = m.M
														v183 = m.ExcPending
														if v183 != 0 {
															return int32(0)
														} else {
															if v182 != 0 {
																v278 = v182
																m.G0 = v26 + int32(432)
																return v278
															} else {
																v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 408, 4)))
																if l1 != 0 {
																	base.MemoryCopy(m, v184, l0, l1)
																} else {
																}
																if v98 == v153 {
																} else {
																	if v184 == int32(0) {
																	} else {
																		if v154 == int32(0) {
																		} else {
																			base.MemoryFill(m, l1+v184, v154, v154)
																		}
																	}
																}
																v195 = F_wc_CryptKey(m, l4, l5, v172, v64, v12, v100, v184, v155, int32(6), v181, int32(1), l12)
																mBase = m.M
																v196 = m.ExcPending
																if v196 != 0 {
																	return int32(0)
																} else {
																	if v195 != 0 {
																		v197 = v195
																	} else {
																		v197 = v166
																	}
																	v278 = v197
																	m.G0 = v26 + int32(432)
																	return v278
																}
															}
														}
													}
												}
											}
										}
									}
								} else {
									v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v162
									v278 = int32(-202)
									m.G0 = v26 + int32(432)
									return v278
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_encryption_scheme_encrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int64) int32 {
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	v11 = F__Z8do_cryptPKhjPhPjP20st_encryption_schemejjjyi(m, l0, l1, l2, l3, l4, l5, l6, l7, l8, int32(3))
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		return v11
	}
}
func F_end_array(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(5)
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v4 - int32(1)
	return int32(0)
}
func F_end_io_cache(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v41 int64
	_ = v41
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	v2 = int32(0)
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	if v3 == v2 {
		v24 = v2
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
		if v25 == int32(3) {
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(48))), 0, 4)))
		} else {
		}
		v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 150, 1))))
		if v36&int32(48) == int32(0) {
			v53 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v53
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v53
			return v24
		} else {
			v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
			if v41 == int64(0) {
				v53 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v53
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = int64(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v53
				return v24
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8))) = int64(0)
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997296, 0, 4)))
				v51 = m.T0[v50].(func(*base.Module, int32, int32) int32)(m, l0+int32(80), int32(1))
				mBase = m.M
				v52 = m.ExcPending
				if v52 != 0 {
					return int32(0)
				} else {
					v53 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v53
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = int64(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v53
					return v24
				}
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = int32(0)
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
		if v8 != int32(-1) {
			v12 = F_my_b_flush_io_cache(m, l0, int32(1))
			mBase = m.M
			v15 = m.ExcPending
			if v15 != 0 {
				return int32(0)
			} else {
				v16 = v12
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				F_my_free(m, v17)
				mBase = m.M
				v19 = m.ExcPending
				if v19 != 0 {
					return int32(0)
				} else {
					v20 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v20
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v20
					v24 = v16
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
					if v25 == int32(3) {
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(48))), 0, 4)))
					} else {
					}
					v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 150, 1))))
					if v36&int32(48) == int32(0) {
						v53 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v53
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = int64(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v53
						return v24
					} else {
						v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
						if v41 == int64(0) {
							v53 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v53
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = int64(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v53
							return v24
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8))) = int64(0)
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997296, 0, 4)))
							v51 = m.T0[v50].(func(*base.Module, int32, int32) int32)(m, l0+int32(80), int32(1))
							mBase = m.M
							v52 = m.ExcPending
							if v52 != 0 {
								return int32(0)
							} else {
								v53 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v53
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = int64(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v53
								return v24
							}
						}
					}
				}
			}
		} else {
			v16 = v2
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			F_my_free(m, v17)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return int32(0)
			} else {
				v20 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v20
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v20
				v24 = v16
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
				if v25 == int32(3) {
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(48))), 0, 4)))
				} else {
				}
				v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 150, 1))))
				if v36&int32(48) == int32(0) {
					v53 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v53
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = int64(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v53
					return v24
				} else {
					v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
					if v41 == int64(0) {
						v53 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v53
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = int64(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v53
						return v24
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8))) = int64(0)
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997296, 0, 4)))
						v51 = m.T0[v50].(func(*base.Module, int32, int32) int32)(m, l0+int32(80), int32(1))
						mBase = m.M
						v52 = m.ExcPending
						if v52 != 0 {
							return int32(0)
						} else {
							v53 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v53
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = int64(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v53
							return v24
						}
					}
				}
			}
		}
	}
}
func F_end_server(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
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
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	v6 = m.G1
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v8 == int32(0) {
		F_net_end(m, l0)
		mBase = m.M
		v69 = m.ExcPending
		if v69 != 0 {
			return
		} else {
			v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 932, 4)))
			if v70 != 0 {
				F_free_root(m, l0+int32(660), int32(0))
				mBase = m.M
				v75 = m.ExcPending
				if v75 != 0 {
					return
				} else {
					v76 = int32(0)
					v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 855, 1))))
					if v83 != 0 {
						v84 = int32(65536)
					} else {
						v84 = v76
					}
					F_init_alloc_root(m, v76, l0+int32(660), int32(8192), v76, v84)
					mBase = m.M
					v86 = m.ExcPending
					if v86 != 0 {
						return
					} else {
						v87 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4))) = v87
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 4))) = v87
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 932, 4))) = v87
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 648, 4))) = v87
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = v7
						return
					}
				}
			} else {
				v76 = int32(0)
				v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 855, 1))))
				if v83 != 0 {
					v84 = int32(65536)
				} else {
					v84 = v76
				}
				F_init_alloc_root(m, v76, l0+int32(660), int32(8192), v76, v84)
				mBase = m.M
				v86 = m.ExcPending
				if v86 != 0 {
					return
				} else {
					v87 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4))) = v87
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 4))) = v87
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 932, 4))) = v87
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 648, 4))) = v87
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = v7
					return
				}
			}
		}
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 620, 4)))
		if v11 != 0 {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
			F_wolfSSL_CTX_free(m, v12)
			mBase = m.M
			v14 = m.ExcPending
			if v14 != 0 {
				return
			} else {
				F_my_free(m, v11)
				mBase = m.M
				v16 = m.ExcPending
				if v16 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 620, 4))) = int32(0)
					v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 160, 4)))
					m.T0[v20].(func(*base.Module, int32))(m, v19)
					mBase = m.M
					v22 = m.ExcPending
					if v22 != 0 {
						return
					} else {
						v23 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v23
						v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4)))
						if v25 == v23 {
						} else {
							v29 = v25
							for {
								v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
								v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 180, 4)))
								if v34 != int32(1) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 48, 4))) = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 168, 4))) = int32(2013)
									v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548436, 0, 4)))
									v45 = F___stpcpy(m, v33+int32(184), v44)
									mBase = m.M
									v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
									v50 = F___stpcpy(m, v33+int32(696), v49)
									mBase = m.M
									v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4)))
									v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
									v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
									if v56 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4))) = v55
										v58 = v51
									} else {
										v58 = v55
									}
									if v55 != 0 {
										v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4))) = v59
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4))) = v58
								} else {
								}
								v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
								if v62 != 0 {
									v29 = v62
									continue
								} else {
									break
								}
								break
							}
						}
						F_net_end(m, l0)
						mBase = m.M
						v69 = m.ExcPending
						if v69 != 0 {
							return
						} else {
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 932, 4)))
							if v70 != 0 {
								F_free_root(m, l0+int32(660), int32(0))
								mBase = m.M
								v75 = m.ExcPending
								if v75 != 0 {
									return
								} else {
									v76 = int32(0)
									v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 855, 1))))
									if v83 != 0 {
										v84 = int32(65536)
									} else {
										v84 = v76
									}
									F_init_alloc_root(m, v76, l0+int32(660), int32(8192), v76, v84)
									mBase = m.M
									v86 = m.ExcPending
									if v86 != 0 {
										return
									} else {
										v87 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4))) = v87
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 4))) = v87
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 932, 4))) = v87
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 648, 4))) = v87
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = v7
										return
									}
								}
							} else {
								v76 = int32(0)
								v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 855, 1))))
								if v83 != 0 {
									v84 = int32(65536)
								} else {
									v84 = v76
								}
								F_init_alloc_root(m, v76, l0+int32(660), int32(8192), v76, v84)
								mBase = m.M
								v86 = m.ExcPending
								if v86 != 0 {
									return
								} else {
									v87 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4))) = v87
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 4))) = v87
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 932, 4))) = v87
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 648, 4))) = v87
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = v7
									return
								}
							}
						}
					}
				}
			}
		} else {
			F_my_free(m, v11)
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 620, 4))) = int32(0)
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 160, 4)))
				m.T0[v20].(func(*base.Module, int32))(m, v19)
				mBase = m.M
				v22 = m.ExcPending
				if v22 != 0 {
					return
				} else {
					v23 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v23
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4)))
					if v25 == v23 {
					} else {
						v29 = v25
						for {
							v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
							v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 180, 4)))
							if v34 != int32(1) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 48, 4))) = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 168, 4))) = int32(2013)
								v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548436, 0, 4)))
								v45 = F___stpcpy(m, v33+int32(184), v44)
								mBase = m.M
								v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
								v50 = F___stpcpy(m, v33+int32(696), v49)
								mBase = m.M
								v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4)))
								v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
								v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
								if v56 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4))) = v55
									v58 = v51
								} else {
									v58 = v55
								}
								if v55 != 0 {
									v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4))) = v59
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4))) = v58
							} else {
							}
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
							if v62 != 0 {
								v29 = v62
								continue
							} else {
								break
							}
							break
						}
					}
					F_net_end(m, l0)
					mBase = m.M
					v69 = m.ExcPending
					if v69 != 0 {
						return
					} else {
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 932, 4)))
						if v70 != 0 {
							F_free_root(m, l0+int32(660), int32(0))
							mBase = m.M
							v75 = m.ExcPending
							if v75 != 0 {
								return
							} else {
								v76 = int32(0)
								v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 855, 1))))
								if v83 != 0 {
									v84 = int32(65536)
								} else {
									v84 = v76
								}
								F_init_alloc_root(m, v76, l0+int32(660), int32(8192), v76, v84)
								mBase = m.M
								v86 = m.ExcPending
								if v86 != 0 {
									return
								} else {
									v87 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4))) = v87
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 4))) = v87
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 932, 4))) = v87
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 648, 4))) = v87
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = v7
									return
								}
							}
						} else {
							v76 = int32(0)
							v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 855, 1))))
							if v83 != 0 {
								v84 = int32(65536)
							} else {
								v84 = v76
							}
							F_init_alloc_root(m, v76, l0+int32(660), int32(8192), v76, v84)
							mBase = m.M
							v86 = m.ExcPending
							if v86 != 0 {
								return
							} else {
								v87 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4))) = v87
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 4))) = v87
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 932, 4))) = v87
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 648, 4))) = v87
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = v7
								return
							}
						}
					}
				}
			}
		}
	}
}
