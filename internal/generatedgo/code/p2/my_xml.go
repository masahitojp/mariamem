package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_xml_enter(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	v12 = v10 - v11
	v14 = l2 + int32(2)
	if base.Ui32(v12+v14) <= base.Ui32(v9) {
		v61 = v11
		v62 = v10
		if base.Ui32(v61) < base.Ui32(v62) {
			v64 = int32(47)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))) = uint8(v64)
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
			v68 = v66 + int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4))) = v68
			v86 = v68
			if l2 != 0 {
				base.MemoryCopy(m, v86, l1, l2)
			} else {
			}
			v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
			v90 = v89 + l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4))) = v90
			v92 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))) = uint8(v92)
			v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 304, 4)))
			v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
			if v96&int32(1) != 0 {
				if v95 == int32(0) {
					v114 = v92
					return v114
				} else {
					v101 = m.T0[v95].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
					mBase = m.M
					v102 = m.ExcPending
					if v102 != 0 {
						return int32(0)
					} else {
						return v101
					}
				}
			} else {
				if v95 == int32(0) {
					v114 = v92
					return v114
				} else {
					v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
					v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
					v109 = m.T0[v95].(func(*base.Module, int32, int32, int32) int32)(m, l0, v106, v107-v106)
					mBase = m.M
					v110 = m.ExcPending
					if v110 != 0 {
						return int32(0)
					} else {
						v114 = v109
						return v114
					}
				}
			}
		} else {
			v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
			if v70&int32(4) == int32(0) {
				v86 = v62
				if l2 != 0 {
					base.MemoryCopy(m, v86, l1, l2)
				} else {
				}
				v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
				v90 = v89 + l2
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4))) = v90
				v92 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))) = uint8(v92)
				v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 304, 4)))
				v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
				if v96&int32(1) != 0 {
					if v95 == int32(0) {
						v114 = v92
						return v114
					} else {
						v101 = m.T0[v95].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
						mBase = m.M
						v102 = m.ExcPending
						if v102 != 0 {
							return int32(0)
						} else {
							return v101
						}
					}
				} else {
					if v95 == int32(0) {
						v114 = v92
						return v114
					} else {
						v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
						v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
						v109 = m.T0[v95].(func(*base.Module, int32, int32, int32) int32)(m, l0, v106, v107-v106)
						mBase = m.M
						v110 = m.ExcPending
						if v110 != 0 {
							return int32(0)
						} else {
							v114 = v109
							return v114
						}
					}
				}
			} else {
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				if v75 != 0 {
					v86 = v62
					if l2 != 0 {
						base.MemoryCopy(m, v86, l1, l2)
					} else {
					}
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
					v90 = v89 + l2
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4))) = v90
					v92 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))) = uint8(v92)
					v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 304, 4)))
					v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
					if v96&int32(1) != 0 {
						if v95 == int32(0) {
							v114 = v92
							return v114
						} else {
							v101 = m.T0[v95].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
							mBase = m.M
							v102 = m.ExcPending
							if v102 != 0 {
								return int32(0)
							} else {
								return v101
							}
						}
					} else {
						if v95 == int32(0) {
							v114 = v92
							return v114
						} else {
							v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
							v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
							v109 = m.T0[v95].(func(*base.Module, int32, int32, int32) int32)(m, l0, v106, v107-v106)
							mBase = m.M
							v110 = m.ExcPending
							if v110 != 0 {
								return int32(0)
							} else {
								v114 = v109
								return v114
							}
						}
					}
				} else {
					v76 = int32(1)
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v77 + v76
					if v77 != 0 {
						v114 = v76
						return v114
					} else {
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v81 + int32(1)
						v86 = v62
						if l2 != 0 {
							base.MemoryCopy(m, v86, l1, l2)
						} else {
						}
						v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
						v90 = v89 + l2
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4))) = v90
						v92 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))) = uint8(v92)
						v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 304, 4)))
						v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
						if v96&int32(1) != 0 {
							if v95 == int32(0) {
								v114 = v92
								return v114
							} else {
								v101 = m.T0[v95].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
								mBase = m.M
								v102 = m.ExcPending
								if v102 != 0 {
									return int32(0)
								} else {
									return v101
								}
							}
						} else {
							if v95 == int32(0) {
								v114 = v92
								return v114
							} else {
								v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
								v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
								v109 = m.T0[v95].(func(*base.Module, int32, int32, int32) int32)(m, l0, v106, v107-v106)
								mBase = m.M
								v110 = m.ExcPending
								if v110 != 0 {
									return int32(0)
								} else {
									v114 = v109
									return v114
								}
							}
						}
					}
				}
			}
		}
	} else {
		v18 = int32(1)
		if base.Ui32(int32(base.Ui32(int32(-3)-l2)>>(uint(v18)%32))) <= base.Ui32(v9) {
			v26 = int32(-1)
		} else {
			v26 = v9<<(uint(v18)%32) + v14
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4))) = v26
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 4)))
		if v28 == int32(0) {
			v32 = F_my_malloc(m, v26, int32(0))
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 4))) = v32
				if v32 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4))) = v12
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = int32(0)
					return int32(1)
				} else {
					v45 = v12 + int32(1)
					if v45 != 0 {
						base.MemoryCopy(m, v32, l0+int32(144), v45)
					} else {
					}
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 4)))
					v54 = v49
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v54
					v57 = v54 + v12
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4))) = v57
					if v54 != 0 {
						v61 = v54
						v62 = v57
						if base.Ui32(v61) < base.Ui32(v62) {
							v64 = int32(47)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))) = uint8(v64)
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
							v68 = v66 + int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4))) = v68
							v86 = v68
							if l2 != 0 {
								base.MemoryCopy(m, v86, l1, l2)
							} else {
							}
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
							v90 = v89 + l2
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4))) = v90
							v92 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))) = uint8(v92)
							v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 304, 4)))
							v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
							if v96&int32(1) != 0 {
								if v95 == int32(0) {
									v114 = v92
									return v114
								} else {
									v101 = m.T0[v95].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
									mBase = m.M
									v102 = m.ExcPending
									if v102 != 0 {
										return int32(0)
									} else {
										return v101
									}
								}
							} else {
								if v95 == int32(0) {
									v114 = v92
									return v114
								} else {
									v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
									v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
									v109 = m.T0[v95].(func(*base.Module, int32, int32, int32) int32)(m, l0, v106, v107-v106)
									mBase = m.M
									v110 = m.ExcPending
									if v110 != 0 {
										return int32(0)
									} else {
										v114 = v109
										return v114
									}
								}
							}
						} else {
							v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
							if v70&int32(4) == int32(0) {
								v86 = v62
								if l2 != 0 {
									base.MemoryCopy(m, v86, l1, l2)
								} else {
								}
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
								v90 = v89 + l2
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4))) = v90
								v92 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))) = uint8(v92)
								v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 304, 4)))
								v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
								if v96&int32(1) != 0 {
									if v95 == int32(0) {
										v114 = v92
										return v114
									} else {
										v101 = m.T0[v95].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
										mBase = m.M
										v102 = m.ExcPending
										if v102 != 0 {
											return int32(0)
										} else {
											return v101
										}
									}
								} else {
									if v95 == int32(0) {
										v114 = v92
										return v114
									} else {
										v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
										v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
										v109 = m.T0[v95].(func(*base.Module, int32, int32, int32) int32)(m, l0, v106, v107-v106)
										mBase = m.M
										v110 = m.ExcPending
										if v110 != 0 {
											return int32(0)
										} else {
											v114 = v109
											return v114
										}
									}
								}
							} else {
								v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								if v75 != 0 {
									v86 = v62
									if l2 != 0 {
										base.MemoryCopy(m, v86, l1, l2)
									} else {
									}
									v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
									v90 = v89 + l2
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4))) = v90
									v92 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))) = uint8(v92)
									v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 304, 4)))
									v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
									if v96&int32(1) != 0 {
										if v95 == int32(0) {
											v114 = v92
											return v114
										} else {
											v101 = m.T0[v95].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
											mBase = m.M
											v102 = m.ExcPending
											if v102 != 0 {
												return int32(0)
											} else {
												return v101
											}
										}
									} else {
										if v95 == int32(0) {
											v114 = v92
											return v114
										} else {
											v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
											v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
											v109 = m.T0[v95].(func(*base.Module, int32, int32, int32) int32)(m, l0, v106, v107-v106)
											mBase = m.M
											v110 = m.ExcPending
											if v110 != 0 {
												return int32(0)
											} else {
												v114 = v109
												return v114
											}
										}
									}
								} else {
									v76 = int32(1)
									v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v77 + v76
									if v77 != 0 {
										v114 = v76
										return v114
									} else {
										v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v81 + int32(1)
										v86 = v62
										if l2 != 0 {
											base.MemoryCopy(m, v86, l1, l2)
										} else {
										}
										v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
										v90 = v89 + l2
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4))) = v90
										v92 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))) = uint8(v92)
										v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 304, 4)))
										v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
										if v96&int32(1) != 0 {
											if v95 == int32(0) {
												v114 = v92
												return v114
											} else {
												v101 = m.T0[v95].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
												mBase = m.M
												v102 = m.ExcPending
												if v102 != 0 {
													return int32(0)
												} else {
													return v101
												}
											}
										} else {
											if v95 == int32(0) {
												v114 = v92
												return v114
											} else {
												v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
												v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
												v109 = m.T0[v95].(func(*base.Module, int32, int32, int32) int32)(m, l0, v106, v107-v106)
												mBase = m.M
												v110 = m.ExcPending
												if v110 != 0 {
													return int32(0)
												} else {
													v114 = v109
													return v114
												}
											}
										}
									}
								}
							}
						}
					} else {
						return int32(1)
					}
				}
			}
		} else {
			v51 = F_my_realloc(m, v28, v26, int32(0))
			mBase = m.M
			v52 = m.ExcPending
			if v52 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 4))) = v51
				v54 = v51
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v54
				v57 = v54 + v12
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4))) = v57
				if v54 != 0 {
					v61 = v54
					v62 = v57
					if base.Ui32(v61) < base.Ui32(v62) {
						v64 = int32(47)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))) = uint8(v64)
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
						v68 = v66 + int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4))) = v68
						v86 = v68
						if l2 != 0 {
							base.MemoryCopy(m, v86, l1, l2)
						} else {
						}
						v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
						v90 = v89 + l2
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4))) = v90
						v92 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))) = uint8(v92)
						v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 304, 4)))
						v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
						if v96&int32(1) != 0 {
							if v95 == int32(0) {
								v114 = v92
								return v114
							} else {
								v101 = m.T0[v95].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
								mBase = m.M
								v102 = m.ExcPending
								if v102 != 0 {
									return int32(0)
								} else {
									return v101
								}
							}
						} else {
							if v95 == int32(0) {
								v114 = v92
								return v114
							} else {
								v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
								v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
								v109 = m.T0[v95].(func(*base.Module, int32, int32, int32) int32)(m, l0, v106, v107-v106)
								mBase = m.M
								v110 = m.ExcPending
								if v110 != 0 {
									return int32(0)
								} else {
									v114 = v109
									return v114
								}
							}
						}
					} else {
						v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
						if v70&int32(4) == int32(0) {
							v86 = v62
							if l2 != 0 {
								base.MemoryCopy(m, v86, l1, l2)
							} else {
							}
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
							v90 = v89 + l2
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4))) = v90
							v92 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))) = uint8(v92)
							v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 304, 4)))
							v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
							if v96&int32(1) != 0 {
								if v95 == int32(0) {
									v114 = v92
									return v114
								} else {
									v101 = m.T0[v95].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
									mBase = m.M
									v102 = m.ExcPending
									if v102 != 0 {
										return int32(0)
									} else {
										return v101
									}
								}
							} else {
								if v95 == int32(0) {
									v114 = v92
									return v114
								} else {
									v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
									v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
									v109 = m.T0[v95].(func(*base.Module, int32, int32, int32) int32)(m, l0, v106, v107-v106)
									mBase = m.M
									v110 = m.ExcPending
									if v110 != 0 {
										return int32(0)
									} else {
										v114 = v109
										return v114
									}
								}
							}
						} else {
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							if v75 != 0 {
								v86 = v62
								if l2 != 0 {
									base.MemoryCopy(m, v86, l1, l2)
								} else {
								}
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
								v90 = v89 + l2
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4))) = v90
								v92 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))) = uint8(v92)
								v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 304, 4)))
								v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
								if v96&int32(1) != 0 {
									if v95 == int32(0) {
										v114 = v92
										return v114
									} else {
										v101 = m.T0[v95].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
										mBase = m.M
										v102 = m.ExcPending
										if v102 != 0 {
											return int32(0)
										} else {
											return v101
										}
									}
								} else {
									if v95 == int32(0) {
										v114 = v92
										return v114
									} else {
										v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
										v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
										v109 = m.T0[v95].(func(*base.Module, int32, int32, int32) int32)(m, l0, v106, v107-v106)
										mBase = m.M
										v110 = m.ExcPending
										if v110 != 0 {
											return int32(0)
										} else {
											v114 = v109
											return v114
										}
									}
								}
							} else {
								v76 = int32(1)
								v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v77 + v76
								if v77 != 0 {
									v114 = v76
									return v114
								} else {
									v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v81 + int32(1)
									v86 = v62
									if l2 != 0 {
										base.MemoryCopy(m, v86, l1, l2)
									} else {
									}
									v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
									v90 = v89 + l2
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4))) = v90
									v92 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))) = uint8(v92)
									v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 304, 4)))
									v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
									if v96&int32(1) != 0 {
										if v95 == int32(0) {
											v114 = v92
											return v114
										} else {
											v101 = m.T0[v95].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
											mBase = m.M
											v102 = m.ExcPending
											if v102 != 0 {
												return int32(0)
											} else {
												return v101
											}
										}
									} else {
										if v95 == int32(0) {
											v114 = v92
											return v114
										} else {
											v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
											v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
											v109 = m.T0[v95].(func(*base.Module, int32, int32, int32) int32)(m, l0, v106, v107-v106)
											mBase = m.M
											v110 = m.ExcPending
											if v110 != 0 {
												return int32(0)
											} else {
												v114 = v109
												return v114
											}
										}
									}
								}
							}
						}
					}
				} else {
					return int32(1)
				}
			}
		}
	}
}
func F_my_xml_error_string(m *base.Module, l0 int32) int32 {
	return l0 + int32(8)
}
func F_my_xml_parser_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 4)))
	if v3 != 0 {
		F_my_free(m, v3)
		mBase = m.M
		v5 = m.ExcPending
		if v5 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 4))) = int32(0)
			return
		}
	} else {
		return
	}
}
