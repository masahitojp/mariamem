package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_SendAlert(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
		if v10 == int32(0) {
			v32 = F_SendAlert_ex(m, l0, l1, l2)
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				return int32(0)
			} else {
				v34 = v32
				return v34
			}
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 4)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
			v16 = F_SendAlert_ex(m, l0, v10, v13)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return int32(0)
			} else {
				if v16 == int32(0) {
					v32 = F_SendAlert_ex(m, l0, l1, l2)
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						return int32(0)
					} else {
						v34 = v32
						return v34
					}
				} else {
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
					if v22 != 0 {
						if l1 != int32(2) {
							v34 = v16
							return v34
						} else {
							if v22 == int32(2) {
								v34 = v16
								return v34
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4))) = l1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 4))) = l2
								return v16
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4))) = l1
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 4))) = l2
						return v16
					}
				}
			}
		}
	}
}
func F_SetImplicit(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v89 int32
	_ = v89
	v3 = l2
	if l0 != int32(4) {
		if l0&int32(254) == int32(16) {
			v19 = int32(-96)
		} else {
			v19 = int32(-128)
		}
		v21 = v19 | l1
	} else {
		if l4 == int32(0) {
			if l0&int32(254) == int32(16) {
				v19 = int32(-96)
			} else {
				v19 = int32(-128)
			}
			v21 = v19 | l1
		} else {
			v21 = l1 | int32(-96)
		}
	}
	v22 = int32(0)
	v29 = int32(base.Ui32(v21&int32(32))>>(uint(int32(5))%32)) & base.B2i32(l4 != v22)
	if l3 == v22 {
		v32 = int32(1)
		if base.B2i32(base.Ui32(v3) < base.Ui32(int32(128)))|v29 != 0 {
			v89 = v32
		} else {
			v45 = v22
			v46 = v32
			if base.Ui32(int32(16777215)) < base.Ui32(v3) {
				v58 = int32(4)
			} else {
				if base.Ui32(int32(65535)) < base.Ui32(v3) {
					v58 = int32(3)
				} else {
					if base.Ui32(v3) < base.Ui32(int32(256)) {
						v57 = int32(1)
					} else {
						v57 = int32(2)
					}
					v58 = v57
				}
			}
			if l3 != 0 {
				v60 = v58 | int32(128)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))) = uint8(v60)
				v62 = v58
				v66 = v46
				for {
					v69 = int32(255)
					v75 = int32(base.Ui32(v3) >> (uint(v62&v69<<(uint(int32(3))%32)-int32(8)) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v66)), 0, 1))) = uint8(v75)
					v77 = int32(1)
					v78 = v66 + v77
					v80 = v62 - v77
					if v80&v69 != 0 {
						v62 = v80
						v66 = v78
						continue
					} else {
						break
					}
					break
				}
				v89 = v78
			} else {
				v89 = v58 + int32(1)
			}
		}
	} else {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v21)
		v37 = int32(1)
		v39 = l3 + v37
		if v29 != 0 {
			v40 = int32(128)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))) = uint8(v40)
			v89 = v37
		} else {
			if base.Ui32(int32(127)) < base.Ui32(v3) {
				v45 = v39
				v46 = v37
				if base.Ui32(int32(16777215)) < base.Ui32(v3) {
					v58 = int32(4)
				} else {
					if base.Ui32(int32(65535)) < base.Ui32(v3) {
						v58 = int32(3)
					} else {
						if base.Ui32(v3) < base.Ui32(int32(256)) {
							v57 = int32(1)
						} else {
							v57 = int32(2)
						}
						v58 = v57
					}
				}
				if l3 != 0 {
					v60 = v58 | int32(128)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))) = uint8(v60)
					v62 = v58
					v66 = v46
					for {
						v69 = int32(255)
						v75 = int32(base.Ui32(v3) >> (uint(v62&v69<<(uint(int32(3))%32)-int32(8)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v66)), 0, 1))) = uint8(v75)
						v77 = int32(1)
						v78 = v66 + v77
						v80 = v62 - v77
						if v80&v69 != 0 {
							v62 = v80
							v66 = v78
							continue
						} else {
							break
						}
						break
					}
					v89 = v78
				} else {
					v89 = v58 + int32(1)
				}
			} else {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))) = uint8(v3)
				v89 = v37
			}
		}
	}
	return v89 + int32(1)
}
func F_SetLength(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	v1 = l0
	if base.Ui32(v1) <= base.Ui32(int32(127)) {
		if l1 == int32(0) {
			v52 = int32(1)
			return v52
		} else {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v1)
			return int32(1)
		}
	} else {
		if base.Ui32(int32(16777215)) < base.Ui32(v1) {
			v24 = int32(4)
		} else {
			if base.Ui32(int32(65535)) < base.Ui32(v1) {
				v24 = int32(3)
			} else {
				if base.Ui32(v1) < base.Ui32(int32(256)) {
					v23 = int32(1)
				} else {
					v23 = int32(2)
				}
				v24 = v23
			}
		}
		if l1 == int32(0) {
			return v24 + int32(1)
		} else {
			v28 = v24 | int32(128)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v28)
			v33 = int32(1)
			v34 = v24
			for {
				v36 = int32(255)
				v42 = int32(base.Ui32(v1) >> (uint(v34&v36<<(uint(int32(3))%32)-int32(8)) % 32))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v33)), 0, 1))) = uint8(v42)
				v44 = int32(1)
				v45 = v33 + v44
				v47 = v34 - v44
				if v47&v36 != 0 {
					v33 = v45
					v34 = v47
					continue
				} else {
					break
				}
				break
			}
			v52 = v45
			return v52
		}
	}
}
func F_SetupStoreCtxCallback(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v86 int64
	_ = v86
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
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
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v147 int32
	_ = v147
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(0)
	v15 = F_wolfSSL_X509_STORE_CTX_new_ex(m, l5)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		if v15 != 0 {
			v20 = F_wolfSSL_Malloc(m, int32(360))
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				if v20 == int32(0) {
					F_wolfSSL_X509_STORE_CTX_free(m, v15)
					mBase = m.M
					v25 = m.ExcPending
					if v25 != 0 {
						return int32(0)
					} else {
						return int32(-125)
					}
				} else {
					v28 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v28)
					v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 42, 1))))
					if v30&int32(4) == v28 {
					} else {
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
						if v35 == int32(0) {
						} else {
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 108, 4)))
							if v38 == int32(0) {
							} else {
								v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 112, 4)))
								if v41 <= int32(0) {
								} else {
									v44 = int32(359)
									if base.Ui32(v44) <= base.Ui32(v41) {
										v47 = v44
									} else {
										v47 = v41
									}
									if v47 != 0 {
										base.MemoryCopy(m, v20, v38, v47)
									} else {
									}
									v50 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v20)), 0, 1))) = uint8(v50)
								}
							}
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 4))) = l4
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 4)))
					v56 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4))) = v56
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4))) = v55
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4))) = v20
					if l1 == v56 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4))) = l2
						v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 52, 4))) = v198
						v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4))) = v200
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v15
						return int32(0)
					} else {
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 4)))
						if v62 != 0 {
							v65 = v62
						} else {
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 216, 4)))
							v65 = v64
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4))) = v65
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 52, 4))) = v67
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4))) = v69
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1052, 4)))
						if v71 != 0 {
							v79 = v71
						} else {
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 328, 4)))
							if v73 != 0 {
								v76 = v73
							} else {
								v76 = v72 + int32(276)
							}
							v79 = v76
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v79
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 4))) = v81
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 904, 4)))
						if v83 == int32(0) {
						} else {
							v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 8, 8)))
							if v86 != int64(0) {
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 8))) = v86
								v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 904, 4)))
								v92 = v91
							} else {
								v92 = v83
							}
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 20, 4)))
							if v93 != 0 {
								v113 = v93
								v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 20, 4))) = v113
							} else {
								v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1052, 4)))
								if v94 == int32(0) {
									v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 328, 4)))
									if v98 != 0 {
										v101 = v98
									} else {
										v101 = v97 + int32(276)
									}
									v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 24, 4)))
									if v102 == int32(0) {
									} else {
										v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 20, 4)))
										if v105 != 0 {
											v113 = v105
											v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 20, 4))) = v113
										} else {
										}
									}
								} else {
									v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 24, 4)))
									if v106 == int32(0) {
									} else {
										v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 20, 4)))
										if v109 == int32(0) {
										} else {
											v113 = v109
											v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 20, 4))) = v113
										}
									}
								}
							}
							v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 904, 4)))
							v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 24, 1))))
							if v119 == int32(0) {
							} else {
								v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
								v123 = int32(24)
								base.MemoryCopy(m, v122+v123, v118+v123, int32(256))
							}
						}
						v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 4)))
						if v132 == int32(0) {
							v136 = l1 + int32(1056)
							F_FreeX509(m, v136)
							mBase = m.M
							v138 = m.ExcPending
							if v138 != 0 {
								return int32(0)
							} else {
								v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 144, 4)))
								v140 = int32(0)
								base.MemoryFill(m, v136, v140, int32(3420))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1212, 4))) = v139
								v147 = int32(1280)
								base.MemoryFill(m, l1+int32(1816), v140, v147)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3096, 4))) = v139
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1808, 4))) = l1 + int32(1820)
								base.MemoryFill(m, l1+int32(3108), v140, v147)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4388, 4))) = v139
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3100, 4))) = l1 + int32(3112)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(1220))), 0, 4))) = int32(1)
								v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
								v167 = F_CopyDecodedToX509(m, v136, v166)
								mBase = m.M
								v168 = m.ExcPending
								if v168 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v136
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v15
									return int32(0)
								}
							}
						} else {
							v170 = F_wolfSSL_X509_new_ex(m, l5)
							mBase = m.M
							v171 = m.ExcPending
							if v171 != 0 {
								return int32(0)
							} else {
								if v170 != 0 {
									v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
									v173 = F_CopyDecodedToX509(m, v170, v172)
									mBase = m.M
									v174 = m.ExcPending
									if v174 != 0 {
										return int32(0)
									} else {
										if v173 == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v170
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v15
											return int32(0)
										} else {
											F_wolfSSL_X509_STORE_CTX_free(m, v15)
											mBase = m.M
											v181 = m.ExcPending
											if v181 != 0 {
												return int32(0)
											} else {
												F_wolfSSL_X509_free(m, v170)
												mBase = m.M
												v183 = m.ExcPending
												if v183 != 0 {
													return int32(0)
												} else {
													F_wolfSSL_Free(m, v20)
													mBase = m.M
													v187 = m.ExcPending
													if v187 != 0 {
														return int32(0)
													} else {
														return int32(-125)
													}
												}
											}
										}
									}
								} else {
									F_wolfSSL_X509_STORE_CTX_free(m, v15)
									mBase = m.M
									v185 = m.ExcPending
									if v185 != 0 {
										return int32(0)
									} else {
										F_wolfSSL_Free(m, v20)
										mBase = m.M
										v187 = m.ExcPending
										if v187 != 0 {
											return int32(0)
										} else {
											return int32(-125)
										}
									}
								}
							}
						}
					}
				}
			}
		} else {
			return int32(-125)
		}
	}
}
func F___secs_to_zone(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	v5 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(15921811)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v5
	return
}
func F___shlim(m *base.Module, l0 int32, l1 int64) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = l1
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8))) = base.I64_extend_i32_s(v6 - v7)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if l1 == int64(0) {
		v19 = v11
	} else {
		if base.I64_extend_i32_s(v11-v7) <= l1 {
			v19 = v11
		} else {
			v19 = v7 + base.I32_wrap_i64(l1)
		}
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v19
	return
}
func F___sin(m *base.Module, l0 float64, l1 float64, l2 int32) float64 {
	var v7 float64
	_ = v7
	var v22 float64
	_ = v22
	var v23 float64
	_ = v23
	v7 = base.F64_mul(l0, l0)
	v22 = base.F64_add(base.F64_mul(base.F64_mul(v7, base.F64_mul(v7, v7)), base.F64_add(base.F64_mul(v7, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(v7, base.F64_add(base.F64_mul(v7, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))
	v23 = base.F64_mul(l0, v7)
	if l2 == int32(0) {
		return base.F64_add(base.F64_mul(v23, base.F64_add(base.F64_mul(v7, v22), float64(-0.16666666666666632))), l0)
	} else {
		return base.F64_sub(l0, base.F64_add(base.F64_sub(base.F64_mul(v7, base.F64_sub(base.F64_mul(l1, float64(0.5)), base.F64_mul(v23, v22))), l1), base.F64_mul(v23, float64(0.16666666666666632))))
	}
}
func F___strchrnul(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v119 int32
	_ = v119
	v7 = l1 & int32(255)
	if v7 != 0 {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	return v119
L2:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v68 = int32(-2139062144)
	if (int32(16843008)-v65|v65)&v68 != v68 {
		v97 = v61
		goto L27
	} else {
		goto L28
	}
L3:
	;
	v24 = l0 + int32(1)
	if v24&int32(3) == int32(0) {
		goto L12
	} else {
		goto L13
	}
L4:
	;
	if l0&int32(3) == int32(0) {
		v61 = l0
		goto L2
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	v20 = F_strlen(m, l0)
	mBase = m.M
	return v20 + l0
L7:
	;
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v12 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	return l0
L9:
	;
	goto L10
L10:
	;
	if v12 != l1&int32(255) {
		goto L3
	} else {
		goto L11
	}
L11:
	;
	return l0
L12:
	;
	v61 = v24
	goto L2
L13:
	;
	goto L14
L14:
	;
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
	if v29 == int32(0) {
		v119 = v24
		goto L1
	} else {
		goto L15
	}
L15:
	;
	if v29 == l1&int32(255) {
		v119 = v24
		goto L1
	} else {
		goto L16
	}
L16:
	;
	v36 = l0 + int32(2)
	if v36&int32(3) == int32(0) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v61 = v36
	goto L2
L18:
	;
	goto L19
L19:
	;
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
	if v41 == int32(0) {
		v119 = v36
		goto L1
	} else {
		goto L20
	}
L20:
	;
	if v41 == l1&int32(255) {
		v119 = v36
		goto L1
	} else {
		goto L21
	}
L21:
	;
	v47 = int32(3)
	v48 = l0 + v47
	if v48&v47 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v61 = v48
	goto L2
L23:
	;
	goto L24
L24:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 1))))
	if v53 == int32(0) {
		v119 = v48
		goto L1
	} else {
		goto L25
	}
L25:
	;
	if v53 == l1&int32(255) {
		v119 = v48
		goto L1
	} else {
		goto L26
	}
L26:
	;
	v61 = l0 + int32(4)
	goto L2
L27:
	;
	v106 = v97 - int32(1)
	goto L33
L28:
	;
	v74 = v61
	v76 = v65
	goto L29
L29:
	;
	v80 = v76 ^ v7*int32(16843009)
	v83 = int32(-2139062144)
	if (int32(16843008)-v80|v80)&v83 != v83 {
		v97 = v74
		goto L27
	} else {
		goto L31
	}
L30:
	;
	v97 = v89
	goto L27
L31:
	;
	v89 = v74 + int32(4)
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
	v93 = int32(-2139062144)
	if (int32(16843008)-v90|v90)&v93 == v93 {
		v74 = v89
		v76 = v90
		goto L29
	} else {
		goto L32
	}
L32:
	;
	goto L30
L33:
	;
	v110 = v106 + int32(1)
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))))
	if v111 == int32(0) {
		v119 = v110
		goto L1
	} else {
		goto L35
	}
L34:
	;
	v119 = v110
	goto L1
L35:
	;
	if v111 != l1&int32(255) {
		v106 = v110
		goto L33
	} else {
		goto L36
	}
L36:
	;
	goto L34
}
func F__start(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v34 int32
	_ = v34
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v88 int32
	_ = v88
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v146 int64
	_ = v146
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v173 int64
	_ = v173
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v200 int32
	_ = v200
	var v203 int64
	_ = v203
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	v1 = int32(0)
	v11 = base.AtomicRmwCmpxchg32(m, v1, int32(27752748), v1, int32(1))
	if v11 == v1 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.Wasix_32v1.Proc_exit2(m, v208)
	mBase = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L2:
	;
	v14 = m.G1
	v15 = int32(4)
	v19 = F_aligned_alloc(m, v15, int32(108))
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L5:
	;
	return
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+v15)), 0, 4))) = v19
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v19
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18128740, 0, 4)))
	if base.Ui32(v24) < base.Ui32(int32(8388608)) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18128740, 0, 4))) = int32(8388608)
	goto L9
L8:
	;
	goto L9
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4))) = int32(1073741823)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 28, 4))) = int32(2)
	v34 = int32(8388608)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 48, 4))) = v34
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 52, 4))) = v34
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 92, 4))) = int32(18772168)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 72, 4))) = v19 + int32(72)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18890980, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = v44
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4))) = v19
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v19
	F___wasm_call_ctors(m)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L5
	} else {
		goto L10
	}
L10:
	;
	v50 = m.G0
	v52 = v50 - int32(32)
	m.G0 = v52
	v56 = m.Wasix_32v1.Proc_signals_sizes_get(m, v52+int32(8))
	mBase = m.M
	if v56&int32(65535) == int32(0) {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	v208 = F___original_main(m)
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L5
	} else {
		goto L62
	}
L12:
	;
	if v63 == int32(0) {
		goto L58
	} else {
		goto L59
	}
L13:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 4)))
	v63 = F___wrap_calloc(m, v61, int32(2))
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L5
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	F__Exit(m, int32(71))
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L5
	} else {
		goto L56
	}
L16:
	;
	if v63 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v65 = m.Wasix_32v1.Proc_signals_get(m, v63)
	mBase = m.M
	if v65&int32(65535) != 0 {
		goto L12
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	F__Exit(m, int32(70))
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L5
	} else {
		goto L55
	}
L20:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 4)))
	if v68 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v71 = v63
	v72 = v1
	goto L24
L22:
	;
	goto L23
L23:
	;
	if v63 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L24:
	;
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 1))))
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+int32(1))), 0, 1))))
	switch v79 {
	case 0:
		v81 = int32(0)
		goto L28
	case 1:
		goto L29
	default:
		goto L27
	}
L25:
	;
	goto L23
L26:
	;
	v154 = v72 + int32(1)
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 4)))
	if base.Ui32(v154) < base.Ui32(v155) {
		v71 = v71 + int32(2)
		v72 = v154
		goto L24
	} else {
		goto L47
	}
L27:
	;
	if v63 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L28:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 24, 8))) = int64(268435456)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 12, 4))) = v81
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773540, 0, 4)))
	if v88 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v81 = int32(9)
	goto L28
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773540, 0, 4))) = int32(8)
	goto L32
L31:
	;
	goto L32
L32:
	;
	v95 = v52 + int32(12)
	v96 = int32(0)
	v98 = m.G0
	v100 = v98 - int32(16)
	m.G0 = v100
	if base.B2i32(base.Ui32(int32(-65)) < base.Ui32(v75-int32(65)))&base.B2i32(base.Ui32(int32(3)) <= base.Ui32(v75-int32(32))) == v96 {
		goto L35
	} else {
		goto L36
	}
L33:
	;
	if int32(0) <= v129 {
		goto L26
	} else {
		goto L41
	}
L34:
	;
	m.G0 = v100 + int32(16)
	goto L33
L35:
	;
	v113 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4))) = int32(28)
	v129 = int32(-1)
	goto L34
L36:
	;
	goto L37
L37:
	;
	if v75 != int32(6) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v119 = F___libc_sigaction(m, v75, v95, v96)
	mBase = m.M
	v129 = v119
	goto L34
L39:
	;
	goto L40
L40:
	;
	F___block_all_sigs(m)
	mBase = m.M
	v121 = int32(18772204)
	F___lock(m, v121)
	mBase = m.M
	v124 = F___libc_sigaction(m, int32(6), v95, v96)
	mBase = m.M
	F___unlock(m, v121)
	mBase = m.M
	F___wasi_callback_signal(m, int32(8578681))
	mBase = m.M
	v129 = v124
	goto L34
L41:
	;
	goto L27
L42:
	;
	F__Exit(m, int32(71))
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L5
	} else {
		goto L46
	}
L43:
	;
	F_dlfree(m, v63)
	mBase = m.M
	goto L42
L44:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v139 == int32(0) {
		goto L43
	} else {
		goto L45
	}
L45:
	;
	v143 = F_malloc_usable_size(m, v63)
	mBase = m.M
	v146 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v143))
	goto L43
L46:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L47:
	;
	goto L25
L48:
	;
	v175 = int32(0)
	v179 = base.AtomicRmwCmpxchg32(m, v175, int32(18773552), v175, int32(1))
	if v179 == v175 {
		goto L52
	} else {
		goto L53
	}
L49:
	;
	F_dlfree(m, v63)
	mBase = m.M
	goto L48
L50:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v166 == int32(0) {
		goto L49
	} else {
		goto L51
	}
L51:
	;
	v170 = F_malloc_usable_size(m, v63)
	mBase = m.M
	v173 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v170))
	goto L49
L52:
	;
	F___wasi_callback_signal(m, int32(8578681))
	mBase = m.M
	goto L54
L53:
	;
	goto L54
L54:
	;
	m.G0 = v52 + int32(32)
	goto L11
L55:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L56:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L57:
	;
	F__Exit(m, int32(71))
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L5
	} else {
		goto L61
	}
L58:
	;
	F_dlfree(m, v63)
	mBase = m.M
	goto L57
L59:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v196 == int32(0) {
		goto L58
	} else {
		goto L60
	}
L60:
	;
	v200 = F_malloc_usable_size(m, v63)
	mBase = m.M
	v203 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v200))
	goto L58
L61:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L62:
	;
	F___funcs_on_exit(m)
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L5
	} else {
		goto L63
	}
L63:
	;
	F___stdio_exit(m)
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L5
	} else {
		goto L64
	}
L64:
	;
	if v208 != 0 {
		goto L1
	} else {
		goto L65
	}
L65:
	;
	return
}
func F_sbrk(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v28 int32
	_ = v28
	if l0 == int32(0) {
		return base.MemorySize(m) << (uint(int32(16)) % 32)
	} else {
		if l0&int32(65535) != 0 {
			F_abort(m)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if l0 < int32(0) {
				F_abort(m)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v14 = base.MemoryGrow(m, int32(base.Ui32(l0)>>(uint(int32(16))%32)))
				mBase = m.M
				if v14 == int32(-1) {
					v17 = m.G1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(48)
					return int32(-1)
				} else {
					return v14 << (uint(int32(16)) % 32)
				}
			}
		}
	}
}
func F_set_fixed_header_num(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))))
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 1))))
	v13 = v7 - int32(1) | v10&int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 1))) = uint8(v13)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1, 2))) = uint16(v5)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v19 = v17 + int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v22 = v19 + v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v22
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v22
	return
}
func F_set_mysys_var(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2+int32(368))), 0, 4))) = l0
	return
}
func F_strcasecmp(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	v3 = int32(0)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v6 == v3 {
		v41 = l1
		v43 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if base.Ui32(v43-int32(65)) < base.Ui32(int32(26)) {
		goto L21
	} else {
		goto L22
	}
L2:
	;
	v11 = l0 + int32(1)
	v12 = l1
	v13 = v6
	goto L3
L3:
	;
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))))
	if v16 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v41 = v36
	v43 = v3
	goto L1
L5:
	;
	v41 = v12
	v43 = v13
	goto L1
L6:
	;
	goto L7
L7:
	;
	if v13 == v16 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v35 = int32(1)
	v36 = v12 + v35
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))))
	if v37 != 0 {
		v11 = v11 + v35
		v12 = v36
		v13 = v37
		goto L3
	} else {
		goto L19
	}
L9:
	;
	if base.Ui32(v13-int32(65)) < base.Ui32(int32(26)) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	if base.Ui32(v16-int32(65)) < base.Ui32(int32(26)) {
		goto L15
	} else {
		goto L16
	}
L11:
	;
	v26 = v13 | int32(32)
	goto L13
L12:
	;
	v26 = v13
	goto L13
L13:
	;
	goto L10
L14:
	;
	if v26 == v33 {
		goto L8
	} else {
		goto L18
	}
L15:
	;
	v33 = v16 | int32(32)
	goto L17
L16:
	;
	v33 = v16
	goto L17
L17:
	;
	goto L14
L18:
	;
	v41 = v12
	v43 = v13
	goto L1
L19:
	;
	goto L4
L20:
	;
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))))
	if base.Ui32(v52-int32(65)) < base.Ui32(int32(26)) {
		goto L25
	} else {
		goto L26
	}
L21:
	;
	v51 = v43 | int32(32)
	goto L23
L22:
	;
	v51 = v43
	goto L23
L23:
	;
	goto L20
L24:
	;
	return v51 - v59
L25:
	;
	v59 = v52 | int32(32)
	goto L27
L26:
	;
	v59 = v52
	goto L27
L27:
	;
	goto L24
}
func F_strfill(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	if l1 != 0 {
		if l1 != 0 {
			base.MemoryFill(m, l0, l2, l1)
		} else {
		}
		v6 = l0 + l1
	} else {
		v6 = l0
	}
	v7 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 1))) = uint8(v7)
	return v6
}
func F_strncasecmp(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v73 int32
	_ = v73
	if l2 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v10 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	if base.Ui32(v57-int32(65)) < base.Ui32(int32(26)) {
		goto L26
	} else {
		goto L27
	}
L5:
	;
	v11 = int32(1)
	v15 = l0 + v11
	v16 = l1
	v17 = l2 - v11
	v18 = v10
	goto L8
L6:
	;
	v49 = l1
	goto L7
L7:
	;
	v55 = v49
	v57 = int32(0)
	goto L4
L8:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	if v20 == int32(0) {
		v55 = v16
		v57 = v18
		goto L4
	} else {
		goto L10
	}
L9:
	;
	v49 = v44
	goto L7
L10:
	;
	if v17 == int32(0) {
		v55 = v16
		v57 = v18
		goto L4
	} else {
		goto L11
	}
L11:
	;
	if v18 != v20 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	if base.Ui32(v18-int32(65)) < base.Ui32(int32(26)) {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	goto L14
L14:
	;
	v41 = int32(1)
	v44 = v16 + v41
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
	if v45 != 0 {
		v15 = v15 + v41
		v16 = v44
		v17 = v17 - v41
		v18 = v45
		goto L8
	} else {
		goto L24
	}
L15:
	;
	if base.Ui32(v20-int32(65)) < base.Ui32(int32(26)) {
		goto L20
	} else {
		goto L21
	}
L16:
	;
	v32 = v18 | int32(32)
	goto L18
L17:
	;
	v32 = v18
	goto L18
L18:
	;
	goto L15
L19:
	;
	if v32 != v39 {
		v55 = v16
		v57 = v18
		goto L4
	} else {
		goto L23
	}
L20:
	;
	v39 = v20 | int32(32)
	goto L22
L21:
	;
	v39 = v20
	goto L22
L22:
	;
	goto L19
L23:
	;
	goto L14
L24:
	;
	goto L9
L25:
	;
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))))
	if base.Ui32(v66-int32(65)) < base.Ui32(int32(26)) {
		goto L30
	} else {
		goto L31
	}
L26:
	;
	v65 = v57 | int32(32)
	goto L28
L27:
	;
	v65 = v57
	goto L28
L28:
	;
	goto L25
L29:
	;
	return v65 - v73
L30:
	;
	v73 = v66 | int32(32)
	goto L32
L31:
	;
	v73 = v66
	goto L32
L32:
	;
	goto L29
}
func F_strnlen(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	v3 = int32(0)
	if l0&int32(3) == v3 {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	if v151 != 0 {
		goto L35
	} else {
		goto L36
	}
L2:
	;
	v151 = int32(0)
	goto L1
L3:
	;
	v129 = v121
	v130 = v122
	goto L29
L4:
	;
	if v76 == int32(0) {
		goto L2
	} else {
		goto L20
	}
L5:
	;
	v74 = l0
	v75 = l1
	v76 = base.B2i32(l1 != v3)
	goto L4
L6:
	;
	if l1 == int32(0) {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v16 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v121 = l0
	v122 = l1
	goto L3
L9:
	;
	goto L10
L10:
	;
	v20 = int32(1)
	v21 = l1 - v20
	v22 = int32(0)
	v23 = base.B2i32(v21 != v22)
	v25 = l0 + v20
	if v25&int32(3) == v22 {
		v74 = v25
		v75 = v21
		v76 = v23
		goto L4
	} else {
		goto L11
	}
L11:
	;
	if v21 == int32(0) {
		v74 = v25
		v75 = v21
		v76 = v23
		goto L4
	} else {
		goto L12
	}
L12:
	;
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))))
	if v32 == int32(0) {
		v121 = v25
		v122 = v21
		goto L3
	} else {
		goto L13
	}
L13:
	;
	v36 = int32(2)
	v37 = l1 - v36
	v38 = int32(0)
	v39 = base.B2i32(v37 != v38)
	v41 = l0 + v36
	if v41&int32(3) == v38 {
		v74 = v41
		v75 = v37
		v76 = v39
		goto L4
	} else {
		goto L14
	}
L14:
	;
	if v37 == int32(0) {
		v74 = v41
		v75 = v37
		v76 = v39
		goto L4
	} else {
		goto L15
	}
L15:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))))
	if v48 == int32(0) {
		v121 = v41
		v122 = v37
		goto L3
	} else {
		goto L16
	}
L16:
	;
	v52 = int32(3)
	v53 = l1 - v52
	v54 = int32(0)
	v55 = base.B2i32(v53 != v54)
	v57 = l0 + v52
	if v57&v52 == v54 {
		v74 = v57
		v75 = v53
		v76 = v55
		goto L4
	} else {
		goto L17
	}
L17:
	;
	if v53 == int32(0) {
		v74 = v57
		v75 = v53
		v76 = v55
		goto L4
	} else {
		goto L18
	}
L18:
	;
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
	if v64 == int32(0) {
		v121 = v57
		v122 = v53
		goto L3
	} else {
		goto L19
	}
L19:
	;
	v68 = int32(4)
	v71 = l1 - v68
	v74 = l0 + v68
	v75 = v71
	v76 = base.B2i32(v71 != int32(0))
	goto L4
L20:
	;
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))))
	if v79 == int32(0) {
		v113 = v74
		v114 = v75
		goto L21
	} else {
		goto L22
	}
L21:
	;
	if v114 == int32(0) {
		goto L2
	} else {
		goto L28
	}
L22:
	;
	if base.Ui32(v75) < base.Ui32(int32(4)) {
		v113 = v74
		v114 = v75
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v92 = v74
	v93 = v75
	goto L24
L24:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
	v97 = v96 ^ int32(0)
	v100 = int32(-2139062144)
	if (int32(16843008)-v97|v97)&v100 != v100 {
		v121 = v92
		v122 = v93
		goto L3
	} else {
		goto L26
	}
L25:
	;
	v113 = v105
	v114 = v107
	goto L21
L26:
	;
	v104 = int32(4)
	v105 = v92 + v104
	v107 = v93 - v104
	if base.Ui32(int32(3)) < base.Ui32(v107) {
		v92 = v105
		v93 = v107
		goto L24
	} else {
		goto L27
	}
L27:
	;
	goto L25
L28:
	;
	v121 = v113
	v122 = v114
	goto L3
L29:
	;
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))))
	if int32(0) == v132 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	goto L2
L31:
	;
	v151 = v129
	goto L1
L32:
	;
	goto L33
L33:
	;
	v134 = int32(1)
	v137 = v130 - v134
	if v137 != 0 {
		v129 = v129 + v134
		v130 = v137
		goto L29
	} else {
		goto L34
	}
L34:
	;
	goto L30
L35:
	;
	v153 = v151 - l0
	goto L37
L36:
	;
	v153 = l1
	goto L37
L37:
	;
	return v153
}
