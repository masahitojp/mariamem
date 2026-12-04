package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK19Type_collection_std21aggregate_for_min_maxEPK12Type_handlerS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 56, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 56, 4)))
		v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, l2)
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return int32(0)
		} else {
			if v7|v13 == int32(0) {
				v18 = F__ZN12Type_handler32aggregate_for_result_traditionalEPKS_S1_(m, l1, l2)
				mBase = m.M
				v19 = m.ExcPending
				if v19 != 0 {
					return int32(0)
				} else {
					return v18
				}
			} else {
				if v7 != int32(2) {
					v40 = int32(5)
					if base.B2i32(v7 != v40)&base.B2i32(v13 != v40) == int32(0) {
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 120, 4)))
						v49 = m.T0[v48].(func(*base.Module, int32) int32)(m, l1)
						mBase = m.M
						v50 = m.ExcPending
						if v50 != 0 {
							return int32(0)
						} else {
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 120, 4)))
							v55 = m.T0[v54].(func(*base.Module, int32) int32)(m, l2)
							mBase = m.M
							v56 = m.ExcPending
							if v56 != 0 {
								return int32(0)
							} else {
								if base.B2i32(v49 == int32(18769956))^base.B2i32(v55 == int32(18769956)) != 0 {
									return int32(18770004)
								} else {
									v62 = int32(5)
									v65 = base.B2i32(v13 == v62)
									if base.B2i32(v7 == v62) != v65 {
										if v13 == v62 {
											v67 = l2
										} else {
											v67 = l1
										}
										return v67
									} else {
										v69 = F__ZN12Type_handler32aggregate_for_result_traditionalEPKS_S1_(m, l1, l2)
										mBase = m.M
										v70 = m.ExcPending
										if v70 != 0 {
											return int32(0)
										} else {
											return v69
										}
									}
								}
							}
						}
					} else {
						switch v7 - int32(2) {
						case 0, 2:
							switch v13 - int32(2) {
							case 0, 2:
								v87 = int32(18769884)
							default:
								v78 = int32(18769848)
								v79 = int32(18769836)
								if l2 == v79 {
									v83 = v79
								} else {
									v83 = v78
								}
								if l1 != int32(18769836) {
									v86 = v78
								} else {
									v86 = v83
								}
								v87 = v86
							}
						default:
							v78 = int32(18769848)
							v79 = int32(18769836)
							if l2 == v79 {
								v83 = v79
							} else {
								v83 = v78
							}
							if l1 != int32(18769836) {
								v86 = v78
							} else {
								v86 = v83
							}
							v87 = v86
						}
						return v87
					}
				} else {
					if v13 != int32(2) {
						v40 = int32(5)
						if base.B2i32(v7 != v40)&base.B2i32(v13 != v40) == int32(0) {
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 120, 4)))
							v49 = m.T0[v48].(func(*base.Module, int32) int32)(m, l1)
							mBase = m.M
							v50 = m.ExcPending
							if v50 != 0 {
								return int32(0)
							} else {
								v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
								v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 120, 4)))
								v55 = m.T0[v54].(func(*base.Module, int32) int32)(m, l2)
								mBase = m.M
								v56 = m.ExcPending
								if v56 != 0 {
									return int32(0)
								} else {
									if base.B2i32(v49 == int32(18769956))^base.B2i32(v55 == int32(18769956)) != 0 {
										return int32(18770004)
									} else {
										v62 = int32(5)
										v65 = base.B2i32(v13 == v62)
										if base.B2i32(v7 == v62) != v65 {
											if v13 == v62 {
												v67 = l2
											} else {
												v67 = l1
											}
											return v67
										} else {
											v69 = F__ZN12Type_handler32aggregate_for_result_traditionalEPKS_S1_(m, l1, l2)
											mBase = m.M
											v70 = m.ExcPending
											if v70 != 0 {
												return int32(0)
											} else {
												return v69
											}
										}
									}
								}
							}
						} else {
							switch v7 - int32(2) {
							case 0, 2:
								switch v13 - int32(2) {
								case 0, 2:
									v87 = int32(18769884)
								default:
									v78 = int32(18769848)
									v79 = int32(18769836)
									if l2 == v79 {
										v83 = v79
									} else {
										v83 = v78
									}
									if l1 != int32(18769836) {
										v86 = v78
									} else {
										v86 = v83
									}
									v87 = v86
								}
							default:
								v78 = int32(18769848)
								v79 = int32(18769836)
								if l2 == v79 {
									v83 = v79
								} else {
									v83 = v78
								}
								if l1 != int32(18769836) {
									v86 = v78
								} else {
									v86 = v83
								}
								v87 = v86
							}
							return v87
						}
					} else {
						if l1 != l2 {
							if l1 == int32(18769860) {
								v29 = F__ZN12Type_handler32aggregate_for_result_traditionalEPKS_S1_(m, int32(18769752), l2)
								mBase = m.M
								v30 = m.ExcPending
								if v30 != 0 {
									return int32(0)
								} else {
									return v29
								}
							} else {
								if l2 == int32(18769860) {
									v35 = int32(18769752)
								} else {
									v35 = l2
								}
								v36 = v35
								v37 = F__ZN12Type_handler32aggregate_for_result_traditionalEPKS_S1_(m, l1, v36)
								mBase = m.M
								v38 = m.ExcPending
								if v38 != 0 {
									return int32(0)
								} else {
									return v37
								}
							}
						} else {
							v36 = l2
							v37 = F__ZN12Type_handler32aggregate_for_result_traditionalEPKS_S1_(m, l1, v36)
							mBase = m.M
							v38 = m.ExcPending
							if v38 != 0 {
								return int32(0)
							} else {
								return v37
							}
						}
					}
				}
			}
		}
	}
}
func F__ZNK19Type_handler_double9Item_sendEP4ItemP8ProtocolP8st_value(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 float64
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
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
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 128, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32) float64)(m, l1)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))))
		if v12 == int32(0) {
			v15 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))))
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 92, 4)))
			v18 = m.T0[v17].(func(*base.Module, int32, float64, int32) int32)(m, l2, v8, v15)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return int32(0)
			} else {
				return v18
			}
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 60, 4)))
			v23 = m.T0[v22].(func(*base.Module, int32) int32)(m, l2)
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return int32(0)
			} else {
				return v23
			}
		}
	}
}
func F__ZNK19Type_handler_uint2415type_limits_intEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v28 int32
	_ = v28
	v4 = base.AtomicLoad32_8u(m, int32(27751688), int32(0))
	if v4&int32(1) != 0 {
		return int32(27751656)
	} else {
		v8 = F___cxa_guard_acquire(m, int32(27751688))
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			if v8 == int32(0) {
				return int32(27751656)
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27751680, 0, 8))) = int64(34359738376)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27751672, 0, 8))) = int64(16777215)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27751664, 0, 8))) = int64(8388607)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27751656, 0, 8))) = int64(-8388608)
				F___cxa_guard_release(m, int32(27751688))
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					return int32(27751656)
				}
			}
		}
	}
}
func F__ZNK19Type_handler_vector15type_collectionEv(m *base.Module, l0 int32) int32 {
	return int32(18770608)
}
func F__ZNK19Type_handler_vector31Item_hybrid_func_fix_attributesEP3THDRK25st_mysql_const_lex_stringP30Type_handler_hybrid_field_typeP19Type_all_attributesPP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v14 = l4 + int32(4)
	v15 = F__ZN19Type_std_attributes27aggregate_attributes_stringERK25st_mysql_const_lex_stringPP4Itemj(m, v14, l2, l5, l6)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		if v15 != 0 {
			v32 = int32(1)
			m.G0 = v10 + int32(16)
			return v32
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
			if base.Ui32(v20) < base.Ui32(int32(65533)) {
				v32 = int32(0)
				m.G0 = v10 + int32(16)
				return v32
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = int32(16383)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v23
				F_my_error(m, int32(1074), int32(0), v10)
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					return int32(0)
				} else {
					v32 = int32(1)
					m.G0 = v10 + int32(16)
					return v32
				}
			}
		}
	}
}
