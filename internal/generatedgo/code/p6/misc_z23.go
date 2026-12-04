package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z23eval_node_alloc_val_bufPvm(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int64
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	v5 = int32(27550076)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v6 != v5 {
		if v6 == int32(0) {
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v12 == int32(0) {
			} else {
				v16 = F_malloc_usable_size(m, v6)
				mBase = m.M
				v19 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v16))
			}
		}
		F_dlfree(m, v6)
		mBase = m.M
	} else {
	}
	if l1 != 0 {
		v21 = F___wrap_malloc(m, l1)
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			v26 = v21
			v27 = l1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v26
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v27
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = l1
			v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
			v33 = v31 & int32(254)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v33)
			return v26
		}
	} else {
		v26 = v5
		v27 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v26
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v27
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = l1
		v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
		v33 = v31 & int32(254)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v33)
		return v26
	}
}
func F__Z23fil_assign_new_space_idPj(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v111 int32
	_ = v111
	v5 = m.G0
	v7 = v5 - int32(160)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 152, 4))) = v9
	v12 = F___pthread_mutex_lock(m, int32(18741572))
	mBase = m.M
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741648, 0, 4)))
	if base.Ui32(v14) < base.Ui32(v9) {
		v16 = v9
	} else {
		v16 = v14
	}
	v18 = v16 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 152, 4))) = v18
	v21 = base.I32_rem_u_s(v18, int32(1000000))
	if base.Ui32(v18) < base.Ui32(int32(2147483641)) {
		v61 = v18
		if base.Ui32(v61) <= base.Ui32(int32(-17)) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741648, 0, 4))) = v61
			v97 = v61
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v97
			v100 = F___pthread_mutex_unlock(m, int32(18741572))
			mBase = m.M
			m.G0 = v7 + int32(160)
			return base.B2i32(base.Ui32(v61) < base.Ui32(int32(-16)))
		} else {
			v68 = v7 + int32(12)
			base.MemoryFill(m, v68, int32(0), int32(140))
			v74 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v68)
			mBase = m.M
			v75 = m.ExcPending
			if v75 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v111 = m.ExcPending
				if v111 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = int32(8918754)
				v80 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v74, v7+int32(156))
				mBase = m.M
				v81 = m.ExcPending
				if v81 != 0 {
					m.ExcPending = 0
					m.G0 = v7
					F__ZSt9terminatev(m)
					mBase = m.M
					v111 = m.ExcPending
					if v111 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v84 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v80, v7+int32(152))
					mBase = m.M
					v85 = m.ExcPending
					if v85 != 0 {
						m.ExcPending = 0
						m.G0 = v7
						F__ZSt9terminatev(m)
						mBase = m.M
						v111 = m.ExcPending
						if v111 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = int32(8841958)
						v90 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v84, v7+int32(156))
						mBase = m.M
						v91 = m.ExcPending
						if v91 != 0 {
							m.ExcPending = 0
							m.G0 = v7
							F__ZSt9terminatev(m)
							mBase = m.M
							v111 = m.ExcPending
							if v111 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v92 = F__ZN2ib4warnD2Ev(m, v74)
							mBase = m.M
							v93 = m.ExcPending
							if v93 != 0 {
								m.ExcPending = 0
								m.G0 = v7
								F__ZSt9terminatev(m)
								mBase = m.M
								v111 = m.ExcPending
								if v111 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v97 = int32(-1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v97
								v100 = F___pthread_mutex_unlock(m, int32(18741572))
								mBase = m.M
								m.G0 = v7 + int32(160)
								return base.B2i32(base.Ui32(v61) < base.Ui32(int32(-16)))
							}
						}
					}
				}
			}
		}
	} else {
		if v21 != 0 {
			v61 = v18
			if base.Ui32(v61) <= base.Ui32(int32(-17)) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741648, 0, 4))) = v61
				v97 = v61
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v97
				v100 = F___pthread_mutex_unlock(m, int32(18741572))
				mBase = m.M
				m.G0 = v7 + int32(160)
				return base.B2i32(base.Ui32(v61) < base.Ui32(int32(-16)))
			} else {
				v68 = v7 + int32(12)
				base.MemoryFill(m, v68, int32(0), int32(140))
				v74 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v68)
				mBase = m.M
				v75 = m.ExcPending
				if v75 != 0 {
					m.ExcPending = 0
					m.G0 = v7
					F__ZSt9terminatev(m)
					mBase = m.M
					v111 = m.ExcPending
					if v111 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = int32(8918754)
					v80 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v74, v7+int32(156))
					mBase = m.M
					v81 = m.ExcPending
					if v81 != 0 {
						m.ExcPending = 0
						m.G0 = v7
						F__ZSt9terminatev(m)
						mBase = m.M
						v111 = m.ExcPending
						if v111 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v84 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v80, v7+int32(152))
						mBase = m.M
						v85 = m.ExcPending
						if v85 != 0 {
							m.ExcPending = 0
							m.G0 = v7
							F__ZSt9terminatev(m)
							mBase = m.M
							v111 = m.ExcPending
							if v111 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = int32(8841958)
							v90 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v84, v7+int32(156))
							mBase = m.M
							v91 = m.ExcPending
							if v91 != 0 {
								m.ExcPending = 0
								m.G0 = v7
								F__ZSt9terminatev(m)
								mBase = m.M
								v111 = m.ExcPending
								if v111 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v92 = F__ZN2ib4warnD2Ev(m, v74)
								mBase = m.M
								v93 = m.ExcPending
								if v93 != 0 {
									m.ExcPending = 0
									m.G0 = v7
									F__ZSt9terminatev(m)
									mBase = m.M
									v111 = m.ExcPending
									if v111 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v97 = int32(-1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v97
									v100 = F___pthread_mutex_unlock(m, int32(18741572))
									mBase = m.M
									m.G0 = v7 + int32(160)
									return base.B2i32(base.Ui32(v61) < base.Ui32(int32(-16)))
								}
							}
						}
					}
				}
			}
		} else {
			v25 = v7 + int32(12)
			base.MemoryFill(m, v25, int32(0), int32(140))
			v31 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v25)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v111 = m.ExcPending
				if v111 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = int32(8918677)
				v37 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v31, v7+int32(156))
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					m.ExcPending = 0
					m.G0 = v7
					F__ZSt9terminatev(m)
					mBase = m.M
					v111 = m.ExcPending
					if v111 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v41 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v37, v7+int32(152))
					mBase = m.M
					v42 = m.ExcPending
					if v42 != 0 {
						m.ExcPending = 0
						m.G0 = v7
						F__ZSt9terminatev(m)
						mBase = m.M
						v111 = m.ExcPending
						if v111 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = int32(8691290)
						v47 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v41, v7+int32(156))
						mBase = m.M
						v48 = m.ExcPending
						if v48 != 0 {
							m.ExcPending = 0
							m.G0 = v7
							F__ZSt9terminatev(m)
							mBase = m.M
							v111 = m.ExcPending
							if v111 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v50 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v47, int32(16876316))
							mBase = m.M
							v51 = m.ExcPending
							if v51 != 0 {
								m.ExcPending = 0
								m.G0 = v7
								F__ZSt9terminatev(m)
								mBase = m.M
								v111 = m.ExcPending
								if v111 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = int32(8842066)
								v56 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v50, v7+int32(156))
								mBase = m.M
								v57 = m.ExcPending
								if v57 != 0 {
									m.ExcPending = 0
									m.G0 = v7
									F__ZSt9terminatev(m)
									mBase = m.M
									v111 = m.ExcPending
									if v111 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v58 = F__ZN2ib4warnD2Ev(m, v31)
									mBase = m.M
									v59 = m.ExcPending
									if v59 != 0 {
										m.ExcPending = 0
										m.G0 = v7
										F__ZSt9terminatev(m)
										mBase = m.M
										v111 = m.ExcPending
										if v111 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 152, 4)))
										v61 = v60
										if base.Ui32(v61) <= base.Ui32(int32(-17)) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741648, 0, 4))) = v61
											v97 = v61
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v97
											v100 = F___pthread_mutex_unlock(m, int32(18741572))
											mBase = m.M
											m.G0 = v7 + int32(160)
											return base.B2i32(base.Ui32(v61) < base.Ui32(int32(-16)))
										} else {
											v68 = v7 + int32(12)
											base.MemoryFill(m, v68, int32(0), int32(140))
											v74 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v68)
											mBase = m.M
											v75 = m.ExcPending
											if v75 != 0 {
												m.ExcPending = 0
												m.G0 = v7
												F__ZSt9terminatev(m)
												mBase = m.M
												v111 = m.ExcPending
												if v111 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = int32(8918754)
												v80 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v74, v7+int32(156))
												mBase = m.M
												v81 = m.ExcPending
												if v81 != 0 {
													m.ExcPending = 0
													m.G0 = v7
													F__ZSt9terminatev(m)
													mBase = m.M
													v111 = m.ExcPending
													if v111 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													v84 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v80, v7+int32(152))
													mBase = m.M
													v85 = m.ExcPending
													if v85 != 0 {
														m.ExcPending = 0
														m.G0 = v7
														F__ZSt9terminatev(m)
														mBase = m.M
														v111 = m.ExcPending
														if v111 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = int32(8841958)
														v90 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v84, v7+int32(156))
														mBase = m.M
														v91 = m.ExcPending
														if v91 != 0 {
															m.ExcPending = 0
															m.G0 = v7
															F__ZSt9terminatev(m)
															mBase = m.M
															v111 = m.ExcPending
															if v111 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															v92 = F__ZN2ib4warnD2Ev(m, v74)
															mBase = m.M
															v93 = m.ExcPending
															if v93 != 0 {
																m.ExcPending = 0
																m.G0 = v7
																F__ZSt9terminatev(m)
																mBase = m.M
																v111 = m.ExcPending
																if v111 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																v97 = int32(-1)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v97
																v100 = F___pthread_mutex_unlock(m, int32(18741572))
																mBase = m.M
																m.G0 = v7 + int32(160)
																return base.B2i32(base.Ui32(v61) < base.Ui32(int32(-16)))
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
func F__Z23json_path_parts_comparePK25st_mem_root_dynamic_arrayPK19st_json_path_step_tS4_S1_S4_S4_16json_value_typesPS_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v61 int32
	_ = v61
	var v74 int32
	_ = v74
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
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v170 int32
	_ = v170
	var v177 int32
	_ = v177
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v237 int32
	_ = v237
	var v248 int32
	_ = v248
	var v261 int32
	_ = v261
	var v270 int32
	_ = v270
	var v275 int32
	_ = v275
	var v287 int32
	_ = v287
	v15 = m.G1
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(372))), 0, 4)))
	goto L1
L1:
	;
	v20 = F__Z19check_stack_overrunP3THDlPh(m, v18, int32(16000))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L2
	} else {
		goto L3
	}
L2:
	;
	return int32(0)
L3:
	;
	if v20 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(1)
L5:
	;
	goto L6
L6:
	;
	if base.Ui32(l2) < base.Ui32(l1) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	return base.B2i32(base.Ui32(l4) <= base.Ui32(l5))
L8:
	;
	goto L9
L9:
	;
	v30 = l1
	v37 = l4
	goto L14
L10:
	;
	return v287
L11:
	;
	if l6 == int32(2) {
		goto L83
	} else {
		goto L84
	}
L12:
	;
	return base.B2i32(base.Ui32(v237) <= base.Ui32(l5))
L13:
	;
	v287 = int32(0)
	goto L10
L14:
	;
	if base.Ui32(l5) < base.Ui32(v37) {
		goto L11
	} else {
		goto L16
	}
L15:
	;
	v216 = int32(20)
	v219 = v37 + v216
	v220 = F__Z23json_path_parts_comparePK25st_mem_root_dynamic_arrayPK19st_json_path_step_tS4_S1_S4_S4_16json_value_typesPS_(m, l0, v48+v216, l2, l3, v219, l5, l6, l7)
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L2
	} else {
		goto L77
	}
L16:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v48 = v30
	goto L17
L17:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	if v61&int32(2) == int32(0) {
		goto L25
	} else {
		goto L26
	}
L18:
	;
	goto L15
L19:
	;
	if v61&int32(8) == int32(0) {
		goto L73
	} else {
		goto L74
	}
L20:
	;
	v199 = F__Z23json_path_parts_comparePK25st_mem_root_dynamic_arrayPK19st_json_path_step_tS4_S1_S4_S4_16json_value_typesPS_(m, l0, v48+int32(20), l2, l3, v170, l5, l6, l7)
	mBase = m.M
	v200 = m.ExcPending
	if v200 != 0 {
		goto L2
	} else {
		goto L67
	}
L21:
	;
	if base.Ui32(v191) <= base.Ui32(l2) {
		v30 = v191
		v37 = v192
		goto L14
	} else {
		goto L66
	}
L22:
	;
	if v61&int32(8) == int32(0) {
		goto L63
	} else {
		goto L64
	}
L23:
	;
	if v113 != 0 {
		goto L22
	} else {
		goto L61
	}
L24:
	;
	v170 = v37 + int32(20)
	if v61&int32(8) != 0 {
		goto L20
	} else {
		goto L60
	}
L25:
	;
	if v44&int32(1) == int32(0) {
		goto L22
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	v113 = v61 & int32(4)
	if v44&int32(2) == int32(0) {
		goto L23
	} else {
		goto L41
	}
L28:
	;
	if v61&int32(4) != 0 {
		goto L24
	} else {
		goto L29
	}
L29:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+int32(8))), 0, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+int32(4))), 0, 4)))
	v78 = v74 - v77
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
	if v78 != v79-v80 {
		goto L22
	} else {
		goto L30
	}
L30:
	;
	v83 = int32(0)
	if v78 == v83 {
		v107 = v83
		goto L32
	} else {
		goto L33
	}
L31:
	;
	if v107 == int32(0) {
		goto L24
	} else {
		goto L40
	}
L32:
	;
	goto L31
L33:
	;
	v88 = v77
	v89 = v80
	v90 = v78
	goto L34
L34:
	;
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))))
	v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))))
	if v94 == v95 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v107 = v94 - v95
	goto L32
L36:
	;
	v97 = int32(1)
	v102 = v90 - v97
	if v102 != 0 {
		v88 = v88 + v97
		v89 = v89 + v97
		v90 = v102
		goto L34
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	goto L35
L39:
	;
	v107 = v83
	goto L32
L40:
	;
	goto L22
L41:
	;
	if v113 != 0 {
		goto L24
	} else {
		goto L42
	}
L42:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+int32(12))), 0, 4)))
	if l7 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	if int32(0) <= v118 {
		goto L54
	} else {
		goto L55
	}
L44:
	;
	if v61&int32(32) == int32(0) {
		goto L43
	} else {
		goto L45
	}
L45:
	;
	if v118 < int32(0) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 4, 4)))
	v130 = base.I32_div_s(v37-l4, int32(5))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+v130)), 0, 4)))
	v134 = v132 + v118
	goto L48
L47:
	;
	v134 = v118
	goto L48
L48:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+int32(16))), 0, 4)))
	if v137 < int32(0) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 4, 4)))
	v143 = base.I32_div_s(v37-l4, int32(5))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140+v143)), 0, 4)))
	v147 = v145 + v137
	goto L51
L50:
	;
	v147 = v137
	goto L51
L51:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 12, 4)))
	if v148 < v134 {
		goto L22
	} else {
		goto L52
	}
L52:
	;
	if v148 <= v147 {
		goto L24
	} else {
		goto L53
	}
L53:
	;
	goto L22
L54:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 12, 4)))
	if v118 == v153 {
		goto L24
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	if l7 == int32(0) {
		goto L22
	} else {
		goto L58
	}
L57:
	;
	goto L22
L58:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 12, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 4, 4)))
	v161 = base.I32_div_s(v37-l4, int32(5))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158+v161)), 0, 4)))
	if v118 != v157-v163 {
		goto L22
	} else {
		goto L59
	}
L59:
	;
	goto L24
L60:
	;
	v191 = v48 + int32(20)
	v192 = v170
	goto L21
L61:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+int32(12))), 0, 4)))
	if v177 == int32(0) {
		goto L19
	} else {
		goto L62
	}
L62:
	;
	goto L22
L63:
	;
	return int32(-1)
L64:
	;
	goto L65
L65:
	;
	v191 = v48
	v192 = v37 + int32(20)
	goto L21
L66:
	;
	v237 = v192
	goto L12
L67:
	;
	if v199 == int32(0) {
		goto L13
	} else {
		goto L68
	}
L68:
	;
	v203 = F__Z23json_path_parts_comparePK25st_mem_root_dynamic_arrayPK19st_json_path_step_tS4_S1_S4_S4_16json_value_typesPS_(m, l0, v48, l2, l3, v170, l5, l6, l7)
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L2
	} else {
		goto L69
	}
L69:
	;
	if v203 < int32(0) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v207 = v199
	goto L72
L71:
	;
	v207 = v203
	goto L72
L72:
	;
	return v207
L73:
	;
	v214 = v48 + int32(20)
	if base.Ui32(v214) <= base.Ui32(l2) {
		v48 = v214
		goto L17
	} else {
		goto L76
	}
L74:
	;
	goto L75
L75:
	;
	goto L18
L76:
	;
	v237 = v37
	goto L12
L77:
	;
	if v220 == int32(0) {
		goto L13
	} else {
		goto L78
	}
L78:
	;
	v224 = F__Z23json_path_parts_comparePK25st_mem_root_dynamic_arrayPK19st_json_path_step_tS4_S1_S4_S4_16json_value_typesPS_(m, l0, v48, l2, l3, v219, l5, l6, l7)
	mBase = m.M
	v225 = m.ExcPending
	if v225 != 0 {
		goto L2
	} else {
		goto L79
	}
L79:
	;
	if v224 < int32(0) {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v228 = v220
	goto L82
L81:
	;
	v228 = v224
	goto L82
L82:
	;
	return v228
L83:
	;
	return int32(-2)
L84:
	;
	goto L85
L85:
	;
	v248 = v30
	goto L86
L86:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4)))
	if v261&int32(6) != int32(2) {
		goto L88
	} else {
		goto L89
	}
L87:
	;
	v287 = int32(0)
	goto L10
L88:
	;
	return int32(-2)
L89:
	;
	goto L90
L90:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248+int32(12))), 0, 4)))
	if v270 != 0 {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	return int32(-2)
L92:
	;
	goto L93
L93:
	;
	v275 = v248 + int32(20)
	if base.Ui32(v275) <= base.Ui32(l2) {
		v248 = v275
		goto L86
	} else {
		goto L94
	}
L94:
	;
	goto L87
}
func F__Z23make_columns_old_formatP3THDP15st_schema_table(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61, v61__h uint64
	_, _ = v61, v61__h
	var v62 int32
	_ = v62
	var v71 int32
	_ = v71
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v94 int64
	_ = v94
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v121 int64
	_ = v121
	var v123 int64
	_ = v123
	var v125 int64
	_ = v125
	var v128 int64
	_ = v128
	var v130 int64
	_ = v130
	var v132 int64
	_ = v132
	var v138 int64
	_ = v138
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v194 int32
	_ = v194
	v10 = m.G0
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 132, 4)))
	v19 = int32(3)
	v21 = int32(16837236)
	goto L2
L1:
	;
	return v194
L2:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4059, 1))))
	if v28&int32(2) != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v194 = int32(0)
	goto L1
L4:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	if int32(0) <= v185 {
		v19 = v185
		v21 = v21 + int32(4)
		goto L2
	} else {
		goto L32
	}
L5:
	;
	goto L9
L6:
	;
	if base.Ui32(int32(19)) < base.Ui32(v19) {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	if int32(1)<<(uint(v19)%32)&int32(802816) != 0 {
		goto L4
	} else {
		goto L8
	}
L8:
	;
	goto L5
L9:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v39 = F_alloc_root(m, v37, int32(176))
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v49 = int32(1)
	if v39 == int32(0) {
		v194 = v49
		goto L1
	} else {
		goto L15
	}
L11:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L10
L13:
	;
	return int32(0)
L14:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L15:
	;
	v52 = int32(16786520)
	v56 = v26 + v19*int32(40)
	v58 = v56 + int32(16)
	v60 = int32(0)
	v61, v61__h = 0x0, 0x0
	v62 = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4))) = v62
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 10, 1))) = uint8(v60)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 2))) = uint16(v60)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4))) = v60
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4))) = int32(16260496)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 28, 4))) = v62
	base.Simd_p_v128_store(m, v39, int32(32), v61, v61__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 48, 2))) = uint16(v60)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 68, 8))) = int64(-72057594037927932)
	v85 = int32(61)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 76, 1))) = uint8(v85)
	if v71&int32(4096) != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 28, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 32, 4)))
	F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st(m, v39, l0, v167, v168, int32(18485312))
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L13
	} else {
		goto L26
	}
L17:
	;
	v91 = int32(223)
	goto L19
L18:
	;
	v91 = int32(255)
	goto L19
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4))) = v91
	v94 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 60, 8))) = v94
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 52, 8))) = v94
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 24, 4))) = v97
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v39
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 2320, 4)))
	if v101 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v113 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 80, 4))) = v113
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4))) = int32(16261360)
	v117 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 68, 2))))
	v119 = v117 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 68, 2))) = uint16(v119)
	v121 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 84, 8))) = v121
	v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 92, 8))) = v123
	v125 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 108, 4))) = v12 + int32(44)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 100, 8))) = v125
	v128 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 112, 8))) = v128
	v130 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 120, 8))) = v130
	v132 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 144, 4))) = int32(131071)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 136, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 128, 8))) = v132
	v138 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 172, 4))) = v113
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 148, 4))) = int32(16266812)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4))) = int32(16265924)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 52, 8))) = v138
	base.Simd_p_v128_store(m, v39, int32(152), v61, v61__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 168, 1))) = uint8(v113)
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 2320, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 4))) = int32(2)
	if v151 == v113 {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 560, 4)))
	v105 = int32(1)
	if base.Ui32(v105) < base.Ui32(v104-v105) {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 512, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 512, 4))) = v109 + int32(1)
	goto L20
L23:
	;
	v163 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 70, 2))))
	v165 = v163 | int32(4)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 70, 2))) = uint16(v165)
	goto L16
L24:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 560, 4)))
	if v156 == int32(1) {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 528, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 528, 4))) = v159 + int32(1)
	goto L23
L26:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 2320, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 560, 4)))
	if v176 == int32(12) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v179 = v172 + int32(1608)
	goto L29
L28:
	;
	v179 = v175
	goto L29
L29:
	;
	v180 = F__ZN13st_select_lex16add_item_to_listEP3THDP4Item(m, v179, l0, v39)
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L13
	} else {
		goto L30
	}
L30:
	;
	if v180 != 0 {
		v194 = v49
		goto L1
	} else {
		goto L31
	}
L31:
	;
	goto L4
L32:
	;
	goto L3
}
func F__Z23pars_info_bind_functionP11pars_info_tPKcPFmPvS3_ES3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v147 int32
	_ = v147
	if l0 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 4, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 8, 4))) = l3
	return
L2:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 8, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 12, 4)))
	if base.Ui32(v129) <= base.Ui32(v128) {
		goto L29
	} else {
		goto L30
	}
L3:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 8, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+int32(24))), 0, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+int32(36))), 0, 4)))
	v91 = v89 + int32(16)
	if base.Ui32(v86) < base.Ui32(v91) {
		goto L23
	} else {
		goto L24
	}
L4:
	;
	if v71 != 0 {
		v125 = v71
		goto L2
	} else {
		goto L22
	}
L5:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 4, 0, 4)))
	v71 = v12
	goto L4
L6:
	;
	goto L7
L7:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v13 == int32(0) {
		goto L3
	} else {
		goto L8
	}
L8:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(8))), 0, 4)))
	if v18 == int32(0) {
		v125 = v13
		goto L2
	} else {
		goto L9
	}
L9:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	v27 = v22
	v29 = v18
	goto L10
L10:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))))
	if v35 == int32(0) {
		v58 = v34
		v59 = v35
		goto L13
	} else {
		goto L14
	}
L11:
	;
	v71 = v13
	goto L4
L12:
	;
	if v59-v58 == int32(0) {
		v147 = v27
		goto L1
	} else {
		goto L20
	}
L13:
	;
	goto L12
L14:
	;
	if v34 != v35 {
		v58 = v34
		v59 = v35
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v39 = int32(1)
	v43 = v31 + v39
	v44 = l1 + v39
	goto L16
L16:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))))
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))))
	if v48 == int32(0) {
		v58 = v47
		v59 = v48
		goto L13
	} else {
		goto L18
	}
L17:
	;
	v58 = v47
	v59 = v48
	goto L13
L18:
	;
	v51 = int32(1)
	if v47 == v48 {
		v43 = v43 + v51
		v44 = v44 + v51
		goto L16
	} else {
		goto L19
	}
L19:
	;
	goto L17
L20:
	;
	v65 = v29 - int32(1)
	if v65 != 0 {
		v27 = v27 + v21
		v29 = v65
		goto L10
	} else {
		goto L21
	}
L21:
	;
	goto L11
L22:
	;
	goto L3
L23:
	;
	v94 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v82, int32(16))
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	v101 = v83
	v102 = v89
	v103 = v91
	goto L25
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+int32(36))), 0, 4))) = v103
	v107 = v101 + v102
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 4))) = int32(12419)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 12, 4))) = v82
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 8, 4))) = int32(12420)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4))) = int32(12421)
	v117 = F__Z16ib_vector_createP10ib_alloc_tmm(m, v107, int32(12), int32(8))
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L26
	} else {
		goto L28
	}
L26:
	;
	return
L27:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94+int32(36))), 0, 4)))
	v101 = v94
	v102 = v98
	v103 = v98 + int32(16)
	goto L25
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v117
	v125 = v117
	goto L2
L29:
	;
	F__Z16ib_vector_resizeP11ib_vector_t(m, v125)
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L26
	} else {
		goto L32
	}
L30:
	;
	v134 = v128
	goto L31
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 8, 4))) = v134 + int32(1)
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 4, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 16, 4)))
	v141 = v138 + v139*v134
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4))) = l1
	v147 = v141
	goto L1
L32:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 8, 4)))
	v134 = v133
	goto L31
}
func F__Z23trx_rseg_format_upgradeP11buf_block_tP5mtr_t(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v14 int64
	_ = v14
	var v17 int64
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v56 int32
	_ = v56
	var v60 int64
	_ = v60
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v88 int32
	_ = v88
	var v93 int64
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v128 int64
	_ = v128
	var v131 int64
	_ = v131
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v170 int32
	_ = v170
	var v174 int64
	_ = v174
	var v175 int32
	_ = v175
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v202 int32
	_ = v202
	var v207 int64
	_ = v207
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v242 int32
	_ = v242
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v285 int32
	_ = v285
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 38, 4))) = int32(0)
	v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v14) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
	if v88&int32(1) == int32(0) {
		goto L19
	} else {
		goto L20
	}
L2:
	;
	v17 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8))), uint64(v17))
	goto L1
L3:
	;
	goto L4
L4:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
	v22 = v20 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))) = uint8(v22)
	if v20&int32(3) == int32(1) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	goto L1
L6:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v28 == int32(0) {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v36 = v33
	v37 = v28 << (uint(int32(3)) % 32)
	goto L8
L8:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	if v40 != l0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L5
L10:
	;
	v72 = int32(8)
	v75 = v37 - v72
	if v75 != 0 {
		v36 = v36 + v72
		v37 = v75
		goto L8
	} else {
		goto L18
	}
L11:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+int32(4))), 0, 4)))
	if v44&int32(6) == int32(0) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	if v44&int32(16) != 0 {
		goto L5
	} else {
		goto L13
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+int32(4))), 0, 4))) = v44 | int32(16)
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
	if v56&int32(8) != 0 {
		goto L5
	} else {
		goto L14
	}
L14:
	;
	v60 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8)))))
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
	if base.Ui64(v60) < base.Ui64(int64(2)) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v68 = int32(8)
	goto L17
L16:
	;
	v68 = int32(0)
	goto L17
L17:
	;
	v69 = v61&int32(247) | v68
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))) = uint8(v69)
	goto L1
L18:
	;
	goto L9
L19:
	;
	v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v96 = F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm(m, l1, v93, l0, int32(2), int32(38))
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	goto L21
L21:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v114 = int32(base.Ui32(v110)>>(uint(int32(2))%32)) & int32(1073741820)
	v116 = v114 + int32(80)
	v119 = v110 - v114 - int32(88)
	if v119 != 0 {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	return
L23:
	;
	v98 = int32(4)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 2))) = uint16(v98)
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 516, 4))) = v96 - v100 - int32(6)
	v105 = int32(42)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))) = uint16(v105)
	goto L21
L24:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	base.MemoryFill(m, v120+v116, int32(0), v119)
	goto L26
L25:
	;
	goto L26
L26:
	;
	v128 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v128) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v202 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
	if v202&int32(1) == int32(0) {
		goto L45
	} else {
		goto L46
	}
L28:
	;
	v131 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8))), uint64(v131))
	goto L27
L29:
	;
	goto L30
L30:
	;
	v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
	v136 = v134 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))) = uint8(v136)
	if v134&int32(3) == int32(1) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	goto L27
L32:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v142 == int32(0) {
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v150 = v147
	v151 = v142 << (uint(int32(3)) % 32)
	goto L34
L34:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4)))
	if v154 != l0 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	goto L31
L36:
	;
	v186 = int32(8)
	v189 = v151 - v186
	if v189 != 0 {
		v150 = v150 + v186
		v151 = v189
		goto L34
	} else {
		goto L44
	}
L37:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+int32(4))), 0, 4)))
	if v158&int32(6) == int32(0) {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	if v158&int32(16) != 0 {
		goto L31
	} else {
		goto L39
	}
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+int32(4))), 0, 4))) = v158 | int32(16)
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
	if v170&int32(8) != 0 {
		goto L31
	} else {
		goto L40
	}
L40:
	;
	v174 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8)))))
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
	if base.Ui64(v174) < base.Ui64(int64(2)) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v182 = int32(8)
	goto L43
L42:
	;
	v182 = int32(0)
	goto L43
L43:
	;
	v183 = v175&int32(247) | v182
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))) = uint8(v183)
	goto L27
L44:
	;
	goto L35
L45:
	;
	v207 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui32(v119) < base.Ui32(int32(16512)) {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	goto L47
L47:
	;
	return
L48:
	;
	v213 = int32(3)
	goto L50
L49:
	;
	v213 = int32(4)
	goto L50
L50:
	;
	v215 = base.B2i32(base.Ui32(v119) < base.Ui32(int32(128)))
	if base.Ui32(v119) < base.Ui32(int32(128)) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v216 = int32(2)
	goto L53
L52:
	;
	v216 = v213
	goto L53
L53:
	;
	v217 = F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm(m, l1, v207, l0, v216, v116)
	mBase = m.M
	v218 = m.ExcPending
	if v218 != 0 {
		goto L22
	} else {
		goto L54
	}
L54:
	;
	if base.Ui32(v119) < base.Ui32(int32(128)) {
		v272 = v217
		v273 = v119
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v276 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 1, 1))) = uint8(v276)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 1))) = uint8(v273)
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 516, 4))) = v272 - v279 - int32(6)
	v285 = v110 - int32(8)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))) = uint16(v285)
	goto L47
L56:
	;
	if base.Ui32(v119) <= base.Ui32(int32(16511)) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v221 = int32(128)
	v222 = v119 - v221
	v226 = int32(base.Ui32(v222)>>(uint(int32(8))%32)) | v221
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 1))) = uint8(v226)
	v272 = v217 + int32(1)
	v273 = v222
	goto L55
L58:
	;
	goto L59
L59:
	;
	if base.Ui32(v119) <= base.Ui32(int32(2113663)) {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	v268 = int32(base.Ui32(v264) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 1, 1))) = uint8(v268)
	v272 = v265 + int32(2)
	v273 = v264
	goto L55
L61:
	;
	v233 = v119 - int32(16512)
	v237 = int32(base.Ui32(v233)>>(uint(int32(16))%32)) | int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 1))) = uint8(v237)
	v264 = v233
	v265 = v217
	goto L60
L62:
	;
	goto L63
L63:
	;
	if base.Ui32(v119) <= base.Ui32(int32(270549119)) {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 1))) = uint8(v258)
	v262 = int32(base.Ui32(v257) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 1))) = uint8(v262)
	v264 = v257
	v265 = v259
	goto L60
L65:
	;
	v242 = v119 - int32(2113664)
	v257 = v242
	v258 = int32(base.Ui32(v242)>>(uint(int32(24))%32)) | int32(-32)
	v259 = v217 + int32(1)
	goto L64
L66:
	;
	goto L67
L67:
	;
	v250 = v119 - int32(270549120)
	v252 = int32(base.Ui32(v250) >> (uint(int32(24)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 1, 1))) = uint8(v252)
	v257 = v250
	v258 = int32(240)
	v259 = v217 + int32(2)
	goto L64
}
func F__Z23ut_dbg_assertion_failedPKcS0_j(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8954320, 0, 4)))
	F__Z18ut_print_timestampP8_IO_FILE(m, v11)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = l2
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = l1
		v19 = F_fprintf(m, v11, int32(8933060), v8+int32(16))
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return
		} else {
			if l0 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = l0
				v23 = F_fprintf(m, v11, int32(8935499), v8)
				mBase = m.M
				v24 = m.ExcPending
				if v24 != 0 {
					return
				} else {
					v26 = F_fputs(m, int32(8947856), v11)
					mBase = m.M
					v27 = m.ExcPending
					if v27 != 0 {
						return
					} else {
						v28 = F_fflush(m, v11)
						mBase = m.M
						v29 = m.ExcPending
						if v29 != 0 {
							return
						} else {
							v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8965744, 0, 4)))
							v32 = F_fflush(m, v31)
							mBase = m.M
							v33 = m.ExcPending
							if v33 != 0 {
								return
							} else {
								F_abort(m)
								mBase = m.M
								v35 = m.ExcPending
								if v35 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							}
						}
					}
				}
			} else {
				v26 = F_fputs(m, int32(8947856), v11)
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					return
				} else {
					v28 = F_fflush(m, v11)
					mBase = m.M
					v29 = m.ExcPending
					if v29 != 0 {
						return
					} else {
						v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8965744, 0, 4)))
						v32 = F_fflush(m, v31)
						mBase = m.M
						v33 = m.ExcPending
						if v33 != 0 {
							return
						} else {
							F_abort(m)
							mBase = m.M
							v35 = m.ExcPending
							if v35 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						}
					}
				}
			}
		}
	}
}
