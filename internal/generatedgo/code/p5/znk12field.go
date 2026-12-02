package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK12Field_medium12type_handlerEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 1))))
	if v4&int32(32) != 0 {
		v7 = int32(18767624)
	} else {
		v7 = int32(18767564)
	}
	return v7
}
func F__ZNK12Field_string12sql_rpl_typeEP6String(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	if v13 != int32(18519724) {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 104, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v22
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v21
		v26 = m.T0[v20].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v18, v17, v16, int32(8506893), v11)
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v26
			m.G0 = v11 + int32(16)
			return
		}
	} else {
		F__ZNK12Field_string8sql_typeER6String(m, l0, l1)
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			return
		} else {
			m.G0 = v11 + int32(16)
			return
		}
	}
}
func F__ZNK12Field_string8is_equalERK17Column_definition(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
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
	var v55 int64
	_ = v55
	var v58 int32
	_ = v58
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
	if v8 != int32(1) {
		v30 = F__ZN24Type_handler_json_common25has_json_valid_constraintEPK5Field(m, l0)
		mBase = m.M
		v33 = m.ExcPending
		if v33 != 0 {
			return int32(0)
		} else {
			if v30 != 0 {
				v34 = int32(18768196)
			} else {
				v34 = int32(18767864)
			}
			v36 = v34
			v37 = int32(0)
			if v7 != v36 {
				v58 = v37
				return v58
			} else {
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 88, 4)))
				v43 = base.I32_div_u_s(v40, v42)
				if v39 != v43 {
					v58 = v37
					return v58
				} else {
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
					if v41 != v45 {
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 108, 4)))
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 60, 4)))
						v49 = m.T0[v48].(func(*base.Module, int32, int32) int32)(m, v45, v41)
						mBase = m.M
						v50 = m.ExcPending
						if v50 != 0 {
							return int32(0)
						} else {
							if v49 == int32(0) {
								v58 = v37
							} else {
								v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
								v54 = v53
								v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
								v58 = base.B2i32(v55 == base.I64_extend_i32_u(v54))
							}
							return v58
						}
					} else {
						v54 = v40
						v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
						v58 = base.B2i32(v55 == base.I64_extend_i32_u(v54))
						return v58
					}
				}
			}
		}
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		if v11 == int32(0) {
			v30 = F__ZN24Type_handler_json_common25has_json_valid_constraintEPK5Field(m, l0)
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				return int32(0)
			} else {
				if v30 != 0 {
					v34 = int32(18768196)
				} else {
					v34 = int32(18767864)
				}
				v36 = v34
				v37 = int32(0)
				if v7 != v36 {
					v58 = v37
					return v58
				} else {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 88, 4)))
					v43 = base.I32_div_u_s(v40, v42)
					if v39 != v43 {
						v58 = v37
						return v58
					} else {
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
						if v41 != v45 {
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 108, 4)))
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 60, 4)))
							v49 = m.T0[v48].(func(*base.Module, int32, int32) int32)(m, v45, v41)
							mBase = m.M
							v50 = m.ExcPending
							if v50 != 0 {
								return int32(0)
							} else {
								if v49 == int32(0) {
									v58 = v37
								} else {
									v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
									v54 = v53
									v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
									v58 = base.B2i32(v55 == base.I64_extend_i32_u(v54))
								}
								return v58
							}
						} else {
							v54 = v40
							v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
							v58 = base.B2i32(v55 == base.I64_extend_i32_u(v54))
							return v58
						}
					}
				}
			}
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 668, 4)))
			if v15&int32(1) == int32(0) {
				v30 = F__ZN24Type_handler_json_common25has_json_valid_constraintEPK5Field(m, l0)
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return int32(0)
				} else {
					if v30 != 0 {
						v34 = int32(18768196)
					} else {
						v34 = int32(18767864)
					}
					v36 = v34
					v37 = int32(0)
					if v7 != v36 {
						v58 = v37
						return v58
					} else {
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 88, 4)))
						v43 = base.I32_div_u_s(v40, v42)
						if v39 != v43 {
							v58 = v37
							return v58
						} else {
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
							if v41 != v45 {
								v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 108, 4)))
								v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 60, 4)))
								v49 = m.T0[v48].(func(*base.Module, int32, int32) int32)(m, v45, v41)
								mBase = m.M
								v50 = m.ExcPending
								if v50 != 0 {
									return int32(0)
								} else {
									if v49 == int32(0) {
										v58 = v37
									} else {
										v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
										v54 = v53
										v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
										v58 = base.B2i32(v55 == base.I64_extend_i32_u(v54))
									}
									return v58
								}
							} else {
								v54 = v40
								v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
								v58 = base.B2i32(v55 == base.I64_extend_i32_u(v54))
								return v58
							}
						}
					}
				}
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
				if base.Ui32(v20) < base.Ui32(int32(4)) {
					v30 = F__ZN24Type_handler_json_common25has_json_valid_constraintEPK5Field(m, l0)
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						return int32(0)
					} else {
						if v30 != 0 {
							v34 = int32(18768196)
						} else {
							v34 = int32(18767864)
						}
						v36 = v34
						v37 = int32(0)
						if v7 != v36 {
							v58 = v37
							return v58
						} else {
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
							v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 88, 4)))
							v43 = base.I32_div_u_s(v40, v42)
							if v39 != v43 {
								v58 = v37
								return v58
							} else {
								v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
								if v41 != v45 {
									v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 108, 4)))
									v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 60, 4)))
									v49 = m.T0[v48].(func(*base.Module, int32, int32) int32)(m, v45, v41)
									mBase = m.M
									v50 = m.ExcPending
									if v50 != 0 {
										return int32(0)
									} else {
										if v49 == int32(0) {
											v58 = v37
										} else {
											v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
											v54 = v53
											v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
											v58 = base.B2i32(v55 == base.I64_extend_i32_u(v54))
										}
										return v58
									}
								} else {
									v54 = v40
									v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
									v58 = base.B2i32(v55 == base.I64_extend_i32_u(v54))
									return v58
								}
							}
						}
					}
				} else {
					v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 712, 1))))
					if base.Ui32(v24) < base.Ui32(int32(10)) {
						v36 = int32(18767876)
						v37 = int32(0)
						if v7 != v36 {
							v58 = v37
							return v58
						} else {
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
							v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 88, 4)))
							v43 = base.I32_div_u_s(v40, v42)
							if v39 != v43 {
								v58 = v37
								return v58
							} else {
								v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
								if v41 != v45 {
									v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 108, 4)))
									v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 60, 4)))
									v49 = m.T0[v48].(func(*base.Module, int32, int32) int32)(m, v45, v41)
									mBase = m.M
									v50 = m.ExcPending
									if v50 != 0 {
										return int32(0)
									} else {
										if v49 == int32(0) {
											v58 = v37
										} else {
											v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
											v54 = v53
											v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
											v58 = base.B2i32(v55 == base.I64_extend_i32_u(v54))
										}
										return v58
									}
								} else {
									v54 = v40
									v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
									v58 = base.B2i32(v55 == base.I64_extend_i32_u(v54))
									return v58
								}
							}
						}
					} else {
						v30 = F__ZN24Type_handler_json_common25has_json_valid_constraintEPK5Field(m, l0)
						mBase = m.M
						v33 = m.ExcPending
						if v33 != 0 {
							return int32(0)
						} else {
							if v30 != 0 {
								v34 = int32(18768196)
							} else {
								v34 = int32(18767864)
							}
							v36 = v34
							v37 = int32(0)
							if v7 != v36 {
								v58 = v37
								return v58
							} else {
								v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
								v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
								v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
								v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 88, 4)))
								v43 = base.I32_div_u_s(v40, v42)
								if v39 != v43 {
									v58 = v37
									return v58
								} else {
									v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
									if v41 != v45 {
										v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 108, 4)))
										v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 60, 4)))
										v49 = m.T0[v48].(func(*base.Module, int32, int32) int32)(m, v45, v41)
										mBase = m.M
										v50 = m.ExcPending
										if v50 != 0 {
											return int32(0)
										} else {
											if v49 == int32(0) {
												v58 = v37
											} else {
												v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
												v54 = v53
												v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
												v58 = base.B2i32(v55 == base.I64_extend_i32_u(v54))
											}
											return v58
										}
									} else {
										v54 = v40
										v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
										v58 = base.B2i32(v55 == base.I64_extend_i32_u(v54))
										return v58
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
