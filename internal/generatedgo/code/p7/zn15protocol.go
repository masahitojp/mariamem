package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN15Protocol_binary10store_nullEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v8 = v6 + int32(2)
	v11 = v5 + int32(base.Ui32(v8)>>(uint(int32(3))%32))
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1, 1))))
	v13 = int32(1)
	v17 = v12 | v13<<(uint(v8&int32(7))%32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1, 1))) = uint8(v17)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v19 + v13
	return int32(0)
}
func F__ZN15Protocol_binary10store_timeEP13st_mysql_timei(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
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
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v16 + int32(1)
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 1))) = uint8(base.B2i32(v20 != int32(0)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v24) <= base.Ui32(int32(23)) {
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
		v38 = v24
		v39 = v27
	} else {
		v29 = base.I32_div_u_s(v24, int32(24))
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
		v31 = v29 + v30
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v31
		v35 = v29*int32(-24) + v24
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v35
		v38 = v35
		v39 = v31
	}
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 9, 1))) = uint8(v38)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 5, 4))) = v39
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 10, 1))) = uint8(v42)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 11, 1))) = uint8(v44)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if l2 != int32(39) {
		v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-l2)<<(uint(int32(3))%32))), 18548192, 4)))
		v54 = base.I32_rem_s(v46, v53)
		v55 = v46 - v54
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v55
		if v38 != 0 {
			v63 = v55
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v63
			if v63 != 0 {
				v77 = int32(12)
			} else {
				v73 = int32(8)
				if v38 != 0 {
					v77 = v73
				} else {
					if v42 != 0 {
						v77 = v73
					} else {
						if v44 != 0 {
							v77 = v73
						} else {
							if v39 != 0 {
								v76 = int32(8)
							} else {
								v76 = int32(0)
							}
							v77 = v76
						}
					}
				}
			}
		} else {
			if v46 != v54 {
				v63 = v55
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v63
				if v63 != 0 {
					v77 = int32(12)
				} else {
					v73 = int32(8)
					if v38 != 0 {
						v77 = v73
					} else {
						if v42 != 0 {
							v77 = v73
						} else {
							if v44 != 0 {
								v77 = v73
							} else {
								if v39 != 0 {
									v76 = int32(8)
								} else {
									v76 = int32(0)
								}
								v77 = v76
							}
						}
					}
				}
			} else {
				if v20 == int32(0) {
					v63 = v55
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v63
					if v63 != 0 {
						v77 = int32(12)
					} else {
						v73 = int32(8)
						if v38 != 0 {
							v77 = v73
						} else {
							if v42 != 0 {
								v77 = v73
							} else {
								if v44 != 0 {
									v77 = v73
								} else {
									if v39 != 0 {
										v76 = int32(8)
									} else {
										v76 = int32(0)
									}
									v77 = v76
								}
							}
						}
					}
				} else {
					if v42 != 0 {
						v63 = v55
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v63
						if v63 != 0 {
							v77 = int32(12)
						} else {
							v73 = int32(8)
							if v38 != 0 {
								v77 = v73
							} else {
								if v42 != 0 {
									v77 = v73
								} else {
									if v44 != 0 {
										v77 = v73
									} else {
										if v39 != 0 {
											v76 = int32(8)
										} else {
											v76 = int32(0)
										}
										v77 = v76
									}
								}
							}
						}
					} else {
						if v44 == int32(0) {
							v67 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 1))) = uint8(v67)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v55
							v73 = int32(8)
							if v38 != 0 {
								v77 = v73
							} else {
								if v42 != 0 {
									v77 = v73
								} else {
									if v44 != 0 {
										v77 = v73
									} else {
										if v39 != 0 {
											v76 = int32(8)
										} else {
											v76 = int32(0)
										}
										v77 = v76
									}
								}
							}
						} else {
							v63 = v55
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v63
							if v63 != 0 {
								v77 = int32(12)
							} else {
								v73 = int32(8)
								if v38 != 0 {
									v77 = v73
								} else {
									if v42 != 0 {
										v77 = v73
									} else {
										if v44 != 0 {
											v77 = v73
										} else {
											if v39 != 0 {
												v76 = int32(8)
											} else {
												v76 = int32(0)
											}
											v77 = v76
										}
									}
								}
							}
						}
					}
				}
			}
		}
	} else {
		v63 = v46
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v63
		if v63 != 0 {
			v77 = int32(12)
		} else {
			v73 = int32(8)
			if v38 != 0 {
				v77 = v73
			} else {
				if v42 != 0 {
					v77 = v73
				} else {
					if v44 != 0 {
						v77 = v73
					} else {
						if v39 != 0 {
							v76 = int32(8)
						} else {
							v76 = int32(0)
						}
						v77 = v76
					}
				}
			}
		}
	}
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 3, 1))) = uint8(v77)
	v82 = int32(1)
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 4)))
	v85 = v77 | v82
	v86 = v83 + v85
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 12, 4)))
	if base.Ui32(v87) < base.Ui32(v86) {
		v93 = F__ZN13Binary_string11realloc_rawEm(m, v80+int32(4), v86+int32(1025))
		mBase = m.M
		v96 = m.ExcPending
		if v96 != 0 {
			return int32(0)
		} else {
			if v93 != 0 {
				v114 = v82
			} else {
				v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4)))
				v101 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97+v86+int32(1024))), 0, 1))) = uint8(v101)
				v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 4)))
				v104 = v103
				if v85 != 0 {
					v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4)))
					base.MemoryCopy(m, v105+v104, v14+int32(3), v85)
				} else {
				}
				v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 4))) = v110 + v85
				v114 = int32(0)
			}
			m.G0 = v14 + int32(16)
			return v114
		}
	} else {
		v104 = v83
		if v85 != 0 {
			v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4)))
			base.MemoryCopy(m, v105+v104, v14+int32(3), v85)
		} else {
		}
		v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 4))) = v110 + v85
		v114 = int32(0)
		m.G0 = v14 + int32(16)
		return v114
	}
}
func F__ZN15Protocol_binary14store_longlongExb(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v46 int32
	_ = v46
	v6 = int32(1)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v7 + v6
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	v14 = v12 + int32(8)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	if base.Ui32(v15) < base.Ui32(v14) {
		v21 = F__ZN13Binary_string11realloc_rawEm(m, v11+int32(4), v12+int32(1033))
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			if v21 != 0 {
				v46 = v6
			} else {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
				v29 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+v12+int32(1032))), 0, 1))) = uint8(v29)
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
				v34 = v31
				v35 = v31 + int32(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v35
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
				if v37 == int32(0) {
					v46 = v6
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v34)), 0, 8))) = l1
					v46 = int32(0)
				}
			}
			return v46
		}
	} else {
		v34 = v12
		v35 = v14
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v35
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
		if v37 == int32(0) {
			v46 = v6
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v34)), 0, 8))) = l1
			v46 = int32(0)
		}
		return v46
	}
}
func F__ZN15Protocol_binary16prepare_for_sendEj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = l1
	v8 = int32(base.Ui32(l1+int32(9)) >> (uint(int32(3)) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	if base.Ui32(v11) <= base.Ui32(v8) {
		v17 = F__ZN13Binary_string10real_allocEm(m, v10+int32(4), v8+int32(1))
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			v21 = v17
			return v21
		}
	} else {
		v21 = int32(0)
		return v21
	}
}
