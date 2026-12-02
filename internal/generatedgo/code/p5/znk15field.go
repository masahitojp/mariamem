package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK15Field_timestamp13get_copy_funcEPK5Field(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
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
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v94 int32
	_ = v94
	v3 = int32(0)
	v6 = int32(1967)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 236, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 56, 4)))
		v15 = m.T0[v14].(func(*base.Module, int32) int32)(m, v9)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			if v15 == int32(1) {
				v62 = v6
				v63 = v3
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 240, 4)))
				v66 = m.T0[v65].(func(*base.Module, int32) int32)(m, l1)
				mBase = m.M
				v67 = m.ExcPending
				if v67 != 0 {
					return int32(0)
				} else {
					if v66 != int32(7) {
						v94 = v62
						return v94
					} else {
						v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 99, 1))))
						if v70&int32(16) == int32(0) {
							if v63 != 0 {
								v94 = int32(2992)
							} else {
								v94 = v62
							}
							return v94
						} else {
							v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 99, 1))))
							if v75&int32(16) == int32(0) {
								if v63 != 0 {
									v94 = int32(2992)
								} else {
									v94 = v62
								}
								return v94
							} else {
								v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
								v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4)))
								v82 = int32(0)
								if v82|v63 == v82 {
									v94 = v62
									return v94
								} else {
									return int32(2992)
								}
							}
						}
					}
				}
			} else {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 240, 4)))
				v21 = m.T0[v20].(func(*base.Module, int32) int32)(m, l1)
				mBase = m.M
				v22 = m.ExcPending
				if v22 != 0 {
					return int32(0)
				} else {
					if v21 == int32(13) {
						v62 = v6
						v63 = v3
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 240, 4)))
						v66 = m.T0[v65].(func(*base.Module, int32) int32)(m, l1)
						mBase = m.M
						v67 = m.ExcPending
						if v67 != 0 {
							return int32(0)
						} else {
							if v66 != int32(7) {
								v94 = v62
								return v94
							} else {
								v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 99, 1))))
								if v70&int32(16) == int32(0) {
									if v63 != 0 {
										v94 = int32(2992)
									} else {
										v94 = v62
									}
									return v94
								} else {
									v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 99, 1))))
									if v75&int32(16) == int32(0) {
										if v63 != 0 {
											v94 = int32(2992)
										} else {
											v94 = v62
										}
										return v94
									} else {
										v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
										v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4)))
										v82 = int32(0)
										if v82|v63 == v82 {
											v94 = v62
											return v94
										} else {
											return int32(2992)
										}
									}
								}
							}
						}
					} else {
						v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 240, 4)))
						v28 = m.T0[v27].(func(*base.Module, int32) int32)(m, l1)
						mBase = m.M
						v29 = m.ExcPending
						if v29 != 0 {
							return int32(0)
						} else {
							if v28 == int32(16) {
								v60 = v3
								v61 = int32(1966)
								v62 = v61
								v63 = v60
								v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 240, 4)))
								v66 = m.T0[v65].(func(*base.Module, int32) int32)(m, l1)
								mBase = m.M
								v67 = m.ExcPending
								if v67 != 0 {
									return int32(0)
								} else {
									if v66 != int32(7) {
										v94 = v62
										return v94
									} else {
										v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 99, 1))))
										if v70&int32(16) == int32(0) {
											if v63 != 0 {
												v94 = int32(2992)
											} else {
												v94 = v62
											}
											return v94
										} else {
											v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 99, 1))))
											if v75&int32(16) == int32(0) {
												if v63 != 0 {
													v94 = int32(2992)
												} else {
													v94 = v62
												}
												return v94
											} else {
												v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
												v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4)))
												v82 = int32(0)
												if v82|v63 == v82 {
													v94 = v62
													return v94
												} else {
													return int32(2992)
												}
											}
										}
									}
								}
							} else {
								v32 = int32(2984)
								v33 = int32(1)
								v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 148, 4)))
								v36 = m.T0[v35].(func(*base.Module, int32, int32) int32)(m, l0, l1)
								mBase = m.M
								v37 = m.ExcPending
								if v37 != 0 {
									return int32(0)
								} else {
									if v36 == int32(0) {
										v62 = v32
										v63 = v33
										v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 240, 4)))
										v66 = m.T0[v65].(func(*base.Module, int32) int32)(m, l1)
										mBase = m.M
										v67 = m.ExcPending
										if v67 != 0 {
											return int32(0)
										} else {
											if v66 != int32(7) {
												v94 = v62
												return v94
											} else {
												v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 99, 1))))
												if v70&int32(16) == int32(0) {
													if v63 != 0 {
														v94 = int32(2992)
													} else {
														v94 = v62
													}
													return v94
												} else {
													v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 99, 1))))
													if v75&int32(16) == int32(0) {
														if v63 != 0 {
															v94 = int32(2992)
														} else {
															v94 = v62
														}
														return v94
													} else {
														v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
														v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4)))
														v82 = int32(0)
														if v82|v63 == v82 {
															v94 = v62
															return v94
														} else {
															return int32(2992)
														}
													}
												}
											}
										}
									} else {
										v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
										v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 32, 4)))
										v42 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1882, 2))))
										if v42&int32(384) != 0 {
											v62 = v32
											v63 = v33
											v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
											v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 240, 4)))
											v66 = m.T0[v65].(func(*base.Module, int32) int32)(m, l1)
											mBase = m.M
											v67 = m.ExcPending
											if v67 != 0 {
												return int32(0)
											} else {
												if v66 != int32(7) {
													v94 = v62
													return v94
												} else {
													v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 99, 1))))
													if v70&int32(16) == int32(0) {
														if v63 != 0 {
															v94 = int32(2992)
														} else {
															v94 = v62
														}
														return v94
													} else {
														v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 99, 1))))
														if v75&int32(16) == int32(0) {
															if v63 != 0 {
																v94 = int32(2992)
															} else {
																v94 = v62
															}
															return v94
														} else {
															v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
															v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4)))
															v82 = int32(0)
															if v82|v63 == v82 {
																v94 = v62
																return v94
															} else {
																return int32(2992)
															}
														}
													}
												}
											}
										} else {
											v46 = int32(0)
											v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 152, 4)))
											v49 = m.T0[v48].(func(*base.Module, int32) int32)(m, l0)
											mBase = m.M
											v50 = m.ExcPending
											if v50 != 0 {
												return int32(0)
											} else {
												switch v49 - int32(1) {
												case 0:
													v62 = int32(2985)
													v63 = v46
												case 1:
													v60 = v46
													v61 = int32(2986)
													v62 = v61
													v63 = v60
												case 2:
													v60 = v46
													v61 = int32(2987)
													v62 = v61
													v63 = v60
												case 3:
													v60 = v46
													v61 = int32(2988)
													v62 = v61
													v63 = v60
												default:
													v60 = v46
													v61 = int32(2972)
													v62 = v61
													v63 = v60
												case 5:
													v60 = v46
													v61 = int32(2989)
													v62 = v61
													v63 = v60
												case 7:
													v60 = v46
													v61 = int32(2990)
													v62 = v61
													v63 = v60
												}
												v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
												v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 240, 4)))
												v66 = m.T0[v65].(func(*base.Module, int32) int32)(m, l1)
												mBase = m.M
												v67 = m.ExcPending
												if v67 != 0 {
													return int32(0)
												} else {
													if v66 != int32(7) {
														v94 = v62
														return v94
													} else {
														v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 99, 1))))
														if v70&int32(16) == int32(0) {
															if v63 != 0 {
																v94 = int32(2992)
															} else {
																v94 = v62
															}
															return v94
														} else {
															v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 99, 1))))
															if v75&int32(16) == int32(0) {
																if v63 != 0 {
																	v94 = int32(2992)
																} else {
																	v94 = v62
																}
																return v94
															} else {
																v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
																v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4)))
																v82 = int32(0)
																if v82|v63 == v82 {
																	v94 = v62
																	return v94
																} else {
																	return int32(2992)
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
}
func F__ZNK15Field_varstring21memcpy_field_possibleEPK5Field(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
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
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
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
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	v3 = int32(0)
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 244, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 244, 4)))
		v12 = m.T0[v11].(func(*base.Module, int32) int32)(m, l1)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			if v6 != v12 {
				v59 = v3
				return v59
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 152, 4)))
				v17 = m.T0[v16].(func(*base.Module, int32) int32)(m, l0)
				mBase = m.M
				v18 = m.ExcPending
				if v18 != 0 {
					return int32(0)
				} else {
					v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 152, 4)))
					v21 = m.T0[v20].(func(*base.Module, int32) int32)(m, l1)
					mBase = m.M
					v22 = m.ExcPending
					if v22 != 0 {
						return int32(0)
					} else {
						if v17 != v21 {
							v59 = v3
							return v59
						} else {
							v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 444, 4)))
							v26 = m.T0[v25].(func(*base.Module, int32) int32)(m, l0)
							mBase = m.M
							v27 = m.ExcPending
							if v27 != 0 {
								return int32(0)
							} else {
								v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 444, 4)))
								v30 = m.T0[v29].(func(*base.Module, int32) int32)(m, l1)
								mBase = m.M
								v31 = m.ExcPending
								if v31 != 0 {
									return int32(0)
								} else {
									if v26 != v30 {
										v59 = v3
										return v59
									} else {
										v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 564, 4)))
										v35 = m.T0[v34].(func(*base.Module, int32) int32)(m, l0)
										mBase = m.M
										v36 = m.ExcPending
										if v36 != 0 {
											return int32(0)
										} else {
											v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
											v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 564, 4)))
											v41 = m.T0[v40].(func(*base.Module, int32) int32)(m, l1)
											mBase = m.M
											v42 = m.ExcPending
											if v42 != 0 {
												return int32(0)
											} else {
												if base.B2i32(v35 == int32(0)) == base.B2i32(v41 != int32(0)) {
													v59 = v3
												} else {
													v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
													v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
													if v46 != v47 {
														v59 = v3
													} else {
														v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
														v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
														if v50 == int32(0) {
															v59 = v3
														} else {
															v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 21, 1))))
															v59 = base.B2i32(v53&int32(2) == int32(0))
														}
													}
												}
												return v59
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
func F__ZNK15Field_varstring4packEPhPKh(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	if v5 == int32(1) {
		v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		v10 = v8
	} else {
		v9 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
		v10 = v9
	}
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v10)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	if base.Ui32(v12) < base.Ui32(int32(256)) {
		v22 = l1 + int32(1)
	} else {
		v18 = int32(base.Ui32(v10) >> (uint(int32(8)) % 32))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))) = uint8(v18)
		v22 = l1 + int32(2)
	}
	if v10 == int32(0) {
	} else {
		if v10 == int32(0) {
		} else {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
			base.MemoryCopy(m, v22, l2+v27, v10)
		}
	}
	return v22 + v10
}
