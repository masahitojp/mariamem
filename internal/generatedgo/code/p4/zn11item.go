package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN11Item_string5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(528)
	m.G0 = v9
	if l2&int32(2) != 0 {
		v30 = v4
		v32 = int32(39)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))) = uint8(v32)
		v35 = F__ZN6String6appendEPKcm(m, l1, v9, int32(1))
		mBase = m.M
		v36 = m.ExcPending
		if v36 != 0 {
			return
		} else {
			if l2&int32(1) != 0 {
				if v30 != 0 {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
					v42 = v9 + int32(4)
					v44 = int32(512)
					base.MemoryFill(m, v42, int32(0), v44)
					v46 = int32(18519724)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 524, 4))) = v46
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 520, 4))) = v40
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 516, 4))) = v39
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16058220)
					v54 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v42, v44, v39, v40, v46)
					mBase = m.M
					v55 = m.ExcPending
					if v55 != 0 {
						return
					} else {
						v56 = F__ZN6String6appendEPKcm(m, l1, v42, v54)
						mBase = m.M
						v57 = m.ExcPending
						if v57 != 0 {
							return
						} else {
							v82 = int32(39)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))) = uint8(v82)
							v85 = F__ZN6String6appendEPKcm(m, l1, v9, int32(1))
							mBase = m.M
							v86 = m.ExcPending
							if v86 != 0 {
								return
							} else {
								m.G0 = v9 + int32(528)
								return
							}
						}
					}
				} else {
					v59 = l0 + int32(28)
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+int32(16))), 0, 4)))
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18484496, 0, 4)))
					if v63 == v65 {
						F__ZNK6String5printEPS_(m, v59, l1)
						mBase = m.M
						v68 = m.ExcPending
						if v68 != 0 {
							return
						} else {
							v82 = int32(39)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))) = uint8(v82)
							v85 = F__ZN6String6appendEPKcm(m, l1, v9, int32(1))
							mBase = m.M
							v86 = m.ExcPending
							if v86 != 0 {
								return
							} else {
								m.G0 = v9 + int32(528)
								return
							}
						}
					} else {
						F__ZNK6String21print_with_conversionEPS_PK15charset_info_st(m, v59, l1, int32(18484480))
						mBase = m.M
						v71 = m.ExcPending
						if v71 != 0 {
							return
						} else {
							v82 = int32(39)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))) = uint8(v82)
							v85 = F__ZN6String6appendEPKcm(m, l1, v9, int32(1))
							mBase = m.M
							v86 = m.ExcPending
							if v86 != 0 {
								return
							} else {
								m.G0 = v9 + int32(528)
								return
							}
						}
					}
				}
			} else {
				v73 = l0 + int32(28)
				if v30 != 0 {
					F__ZNK6String5printEPS_(m, v73, l1)
					mBase = m.M
					v75 = m.ExcPending
					if v75 != 0 {
						return
					} else {
						v82 = int32(39)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))) = uint8(v82)
						v85 = F__ZN6String6appendEPKcm(m, l1, v9, int32(1))
						mBase = m.M
						v86 = m.ExcPending
						if v86 != 0 {
							return
						} else {
							m.G0 = v9 + int32(528)
							return
						}
					}
				} else {
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					F__ZNK6String21print_with_conversionEPS_PK15charset_info_st(m, v73, l1, v76)
					mBase = m.M
					v78 = m.ExcPending
					if v78 != 0 {
						return
					} else {
						v82 = int32(39)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))) = uint8(v82)
						v85 = F__ZN6String6appendEPKcm(m, l1, v9, int32(1))
						mBase = m.M
						v86 = m.ExcPending
						if v86 != 0 {
							return
						} else {
							m.G0 = v9 + int32(528)
							return
						}
					}
				}
			}
		}
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 868, 4)))
		v15 = m.T0[v14].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return
		} else {
			if v15 == int32(0) {
				v30 = v4
				v32 = int32(39)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))) = uint8(v32)
				v35 = F__ZN6String6appendEPKcm(m, l1, v9, int32(1))
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return
				} else {
					if l2&int32(1) != 0 {
						if v30 != 0 {
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
							v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
							v42 = v9 + int32(4)
							v44 = int32(512)
							base.MemoryFill(m, v42, int32(0), v44)
							v46 = int32(18519724)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 524, 4))) = v46
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 520, 4))) = v40
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 516, 4))) = v39
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16058220)
							v54 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v42, v44, v39, v40, v46)
							mBase = m.M
							v55 = m.ExcPending
							if v55 != 0 {
								return
							} else {
								v56 = F__ZN6String6appendEPKcm(m, l1, v42, v54)
								mBase = m.M
								v57 = m.ExcPending
								if v57 != 0 {
									return
								} else {
									v82 = int32(39)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))) = uint8(v82)
									v85 = F__ZN6String6appendEPKcm(m, l1, v9, int32(1))
									mBase = m.M
									v86 = m.ExcPending
									if v86 != 0 {
										return
									} else {
										m.G0 = v9 + int32(528)
										return
									}
								}
							}
						} else {
							v59 = l0 + int32(28)
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+int32(16))), 0, 4)))
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18484496, 0, 4)))
							if v63 == v65 {
								F__ZNK6String5printEPS_(m, v59, l1)
								mBase = m.M
								v68 = m.ExcPending
								if v68 != 0 {
									return
								} else {
									v82 = int32(39)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))) = uint8(v82)
									v85 = F__ZN6String6appendEPKcm(m, l1, v9, int32(1))
									mBase = m.M
									v86 = m.ExcPending
									if v86 != 0 {
										return
									} else {
										m.G0 = v9 + int32(528)
										return
									}
								}
							} else {
								F__ZNK6String21print_with_conversionEPS_PK15charset_info_st(m, v59, l1, int32(18484480))
								mBase = m.M
								v71 = m.ExcPending
								if v71 != 0 {
									return
								} else {
									v82 = int32(39)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))) = uint8(v82)
									v85 = F__ZN6String6appendEPKcm(m, l1, v9, int32(1))
									mBase = m.M
									v86 = m.ExcPending
									if v86 != 0 {
										return
									} else {
										m.G0 = v9 + int32(528)
										return
									}
								}
							}
						}
					} else {
						v73 = l0 + int32(28)
						if v30 != 0 {
							F__ZNK6String5printEPS_(m, v73, l1)
							mBase = m.M
							v75 = m.ExcPending
							if v75 != 0 {
								return
							} else {
								v82 = int32(39)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))) = uint8(v82)
								v85 = F__ZN6String6appendEPKcm(m, l1, v9, int32(1))
								mBase = m.M
								v86 = m.ExcPending
								if v86 != 0 {
									return
								} else {
									m.G0 = v9 + int32(528)
									return
								}
							}
						} else {
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							F__ZNK6String21print_with_conversionEPS_PK15charset_info_st(m, v73, l1, v76)
							mBase = m.M
							v78 = m.ExcPending
							if v78 != 0 {
								return
							} else {
								v82 = int32(39)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))) = uint8(v82)
								v85 = F__ZN6String6appendEPKcm(m, l1, v9, int32(1))
								mBase = m.M
								v86 = m.ExcPending
								if v86 != 0 {
									return
								} else {
									m.G0 = v9 + int32(528)
									return
								}
							}
						}
					}
				}
			} else {
				v19 = int32(95)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))) = uint8(v19)
				v21 = int32(1)
				v23 = F__ZN6String6appendEPKcm(m, l1, v9, v21)
				mBase = m.M
				v24 = m.ExcPending
				if v24 != 0 {
					return
				} else {
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 4)))
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 20, 4)))
					v28 = F__ZN6String6appendEPKcm(m, l1, v26, v27)
					mBase = m.M
					v29 = m.ExcPending
					if v29 != 0 {
						return
					} else {
						v30 = v21
						v32 = int32(39)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))) = uint8(v32)
						v35 = F__ZN6String6appendEPKcm(m, l1, v9, int32(1))
						mBase = m.M
						v36 = m.ExcPending
						if v36 != 0 {
							return
						} else {
							if l2&int32(1) != 0 {
								if v30 != 0 {
									v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
									v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
									v42 = v9 + int32(4)
									v44 = int32(512)
									base.MemoryFill(m, v42, int32(0), v44)
									v46 = int32(18519724)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 524, 4))) = v46
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 520, 4))) = v40
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 516, 4))) = v39
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16058220)
									v54 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v42, v44, v39, v40, v46)
									mBase = m.M
									v55 = m.ExcPending
									if v55 != 0 {
										return
									} else {
										v56 = F__ZN6String6appendEPKcm(m, l1, v42, v54)
										mBase = m.M
										v57 = m.ExcPending
										if v57 != 0 {
											return
										} else {
											v82 = int32(39)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))) = uint8(v82)
											v85 = F__ZN6String6appendEPKcm(m, l1, v9, int32(1))
											mBase = m.M
											v86 = m.ExcPending
											if v86 != 0 {
												return
											} else {
												m.G0 = v9 + int32(528)
												return
											}
										}
									}
								} else {
									v59 = l0 + int32(28)
									v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
									v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+int32(16))), 0, 4)))
									v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18484496, 0, 4)))
									if v63 == v65 {
										F__ZNK6String5printEPS_(m, v59, l1)
										mBase = m.M
										v68 = m.ExcPending
										if v68 != 0 {
											return
										} else {
											v82 = int32(39)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))) = uint8(v82)
											v85 = F__ZN6String6appendEPKcm(m, l1, v9, int32(1))
											mBase = m.M
											v86 = m.ExcPending
											if v86 != 0 {
												return
											} else {
												m.G0 = v9 + int32(528)
												return
											}
										}
									} else {
										F__ZNK6String21print_with_conversionEPS_PK15charset_info_st(m, v59, l1, int32(18484480))
										mBase = m.M
										v71 = m.ExcPending
										if v71 != 0 {
											return
										} else {
											v82 = int32(39)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))) = uint8(v82)
											v85 = F__ZN6String6appendEPKcm(m, l1, v9, int32(1))
											mBase = m.M
											v86 = m.ExcPending
											if v86 != 0 {
												return
											} else {
												m.G0 = v9 + int32(528)
												return
											}
										}
									}
								}
							} else {
								v73 = l0 + int32(28)
								if v30 != 0 {
									F__ZNK6String5printEPS_(m, v73, l1)
									mBase = m.M
									v75 = m.ExcPending
									if v75 != 0 {
										return
									} else {
										v82 = int32(39)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))) = uint8(v82)
										v85 = F__ZN6String6appendEPKcm(m, l1, v9, int32(1))
										mBase = m.M
										v86 = m.ExcPending
										if v86 != 0 {
											return
										} else {
											m.G0 = v9 + int32(528)
											return
										}
									}
								} else {
									v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									F__ZNK6String21print_with_conversionEPS_PK15charset_info_st(m, v73, l1, v76)
									mBase = m.M
									v78 = m.ExcPending
									if v78 != 0 {
										return
									} else {
										v82 = int32(39)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))) = uint8(v82)
										v85 = F__ZN6String6appendEPKcm(m, l1, v9, int32(1))
										mBase = m.M
										v86 = m.ExcPending
										if v86 != 0 {
											return
										} else {
											m.G0 = v9 + int32(528)
											return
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
func F__ZN11Item_string7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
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
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int64
	_ = v40
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v57 int32
	_ = v57
	var v58 int64
	_ = v58
	v8 = m.G0
	v10 = v8 - int32(48)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v16 = v10 + int32(14)
	v17 = m.G1
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(372))), 0, 4)))
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 10447, 1))))
	v22 = int32(1)
	v23 = v21 ^ v22
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))) = uint8(v23)
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 10447, 1))))
	v27 = v25 ^ v22
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))) = uint8(v27)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v13 + v12
	v31 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 2))))
	v33 = v10 + int32(16)
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 104, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 76, 4)))
	v40 = m.T0[v39].(func(*base.Module, int32, int32, int32, int32) int64)(m, v14, v13, v33, v33|int32(4))
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		return int64(0)
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 8))) = v40
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 46, 2))) = uint16(v31)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 2))) = uint16(v31)
		v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(base.B2i32(int32(0) < v47))
		F__ZNK12Value_source26Converter_string_to_number25check_edom_and_truncationEP3THDNS_11Warn_filterEPKcPK15charset_info_stS5_m(m, v10+int32(16), v20, v10+int32(12), int32(8744223), v14, v13, v12)
		mBase = m.M
		v57 = m.ExcPending
		if v57 != 0 {
			return int64(0)
		} else {
			v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 8)))
			m.G0 = v10 + int32(48)
			return v58
		}
	}
}
func F__ZN11Item_sum_or3addEv(m *base.Module, l0 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h uint64
	_, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int64
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v24, v24__h uint64
	_, _ = v24, v24__h
	var v28 int64
	_ = v28
	var v29 int32
	_ = v29
	var v30, v30__h uint64
	_, _ = v30, v30__h
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v48, v48__h uint64
	_, _ = v48, v48__h
	var v49, v49__h uint64
	_, _ = v49, v49__h
	var v57 int64
	_ = v57
	var v61 int64
	_ = v61
	var v63 int64
	_ = v63
	var v66 int64
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v74 int64
	_ = v74
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 132, 4)))
	v10 = m.T0[v9].(func(*base.Module, int32) int64)(m, v7)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
		v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 74, 1))))
		if v16 == int32(0) {
			v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 1))))
			if v19 == int32(1) {
				v24, v24__h = base.Simd_p_i64x2_splat(v10)
				v28 = int64(64)
				v29 = l0 + int32(208)
				v30, v30__h = 0x0, 0x1
				for {
					v32 = int32(0)
					v38 = int32(1)
					__sv2, __sv2__h = base.Simd_p_i64x2_splat(int64(base.Ui64(base.Simd_p_i64x2_extract_lane(v24, v24__h, v32)) >> (uint(base.Simd_p_i64x2_extract_lane(v30, v30__h, v32)) % 64)))
					__sv1, __sv1__h = base.Simd_p_i64x2_replace_lane(__sv2, __sv2__h, v38, int64(base.Ui64(base.Simd_p_i64x2_extract_lane(v24, v24__h, v38))>>(uint(base.Simd_p_i64x2_extract_lane(v30, v30__h, v38))%64)))
					base.Simd_p_fx422(m, v29, __sv1, __sv1__h, 0x1, 0x1)
					v57 = v28 - int64(2)
					if v57 != int64(0) {
						v28 = v57
						v29 = v29 + int32(16)
						v30, v30__h = base.Simd_p_i64x2_add(v30, v30__h, 0x2, 0x2)
						continue
					} else {
						break
					}
					break
				}
				v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 8)))
				v63 = v61 + int64(1)
				if v63 == int64(0) {
					v66 = int64(-1)
				} else {
					v66 = v63
				}
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 8))) = v66
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 932, 4)))
				m.T0[v69].(func(*base.Module, int32))(m, l0)
				mBase = m.M
				v71 = m.ExcPending
				if v71 != 0 {
					return int32(0)
				} else {
					return int32(0)
				}
			} else {
				v74 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8))) = v74 | v10
				return int32(0)
			}
		} else {
			return int32(0)
		}
	}
}
func F__ZN11Item_sum_spC2EP3THDP23Name_resolution_contextP7sp_nameP7sp_headR4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int64
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	v8 = m.G0
	v9 = F__ZN8Item_sumC2EP3THDR4ListI4ItemE(m, l0, l1, l5)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		v15 = l5
		v16 = int32(m.ExcTag)
		v17 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v8
		v20 = F__ZN16Item_basic_valueD2Ev(m, v15)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
		} else {
			{
				m.ExcTag = uint32(v16)
				m.ExcVals[0] = uint64(v17)
				m.ExcPending = 1
			}
		}
		return
	} else {
		v13 = F__ZN7Item_spC2EP3THDP23Name_resolution_contextP7sp_name(m, v9+int32(172), l1, l2, l3)
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			v15 = v9
			v16 = int32(m.ExcTag)
			v17 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v8
			v20 = F__ZN16Item_basic_valueD2Ev(m, v15)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
			} else {
				{
					m.ExcTag = uint32(v16)
					m.ExcVals[0] = uint64(v17)
					m.ExcPending = 1
				}
			}
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(16612772)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16611832)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 184, 4))) = l4
			v28 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 144, 1))) = uint8(v28)
			v30 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 68, 2))))
			v32 = v30 | int32(1)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 68, 2))) = uint16(v32)
			return
		}
	}
}
