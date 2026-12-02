package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN7AGGR_OP17prepare_tmp_tableEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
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
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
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
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 528, 1))))
	if v11 == int32(0) {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
		v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 727, 1))))
		if v16 != 0 {
			v25 = int32(1)
		} else {
			v17 = int32(0)
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 432, 4)))
			if v18 == v17 {
				v25 = v17
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(36))), 0, 4)))
				v25 = v23
			}
		}
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394480, 0, 4)))
		if v25 == v27 {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 736, 4)))
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 44, 4)))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 40, 4)))
			v34 = F__Z25create_internal_tmp_tableP5TABLEP6st_keyP18st_maria_columndefPS4_y(m, v10, v30, v31, v29+int32(36))
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				return int32(0)
			} else {
				if v34 != 0 {
					return int32(1)
				} else {
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 424, 4)))
					if v39 != 0 {
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 288, 4)))
						base.MemoryCopy(m, v40, v41, v39)
					} else {
					}
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 576, 4)))
					if v44 == int32(0) {
					} else {
						if v44 == int32(0) {
						} else {
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 188, 4)))
							base.MemoryFill(m, v49, int32(255), v44)
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 472, 4))) = int32(3)
					v59 = F__Z14open_tmp_tableP5TABLE(m, v10)
					mBase = m.M
					v60 = m.ExcPending
					if v60 != 0 {
						return int32(0)
					} else {
						if v59 != 0 {
							return int32(1)
						} else {
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 340, 4)))
							v65 = m.T0[v64].(func(*base.Module, int32, int32) int32)(m, v61, int32(14))
							mBase = m.M
							v66 = m.ExcPending
							if v66 != 0 {
								return int32(0)
							} else {
								v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
								v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 404, 4)))
								if v73 != 0 {
									v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
									v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 640, 4)))
									v93 = m.T0[v92].(func(*base.Module, int32, int32) int32)(m, v72, int32(1))
									mBase = m.M
									v94 = m.ExcPending
									if v94 != 0 {
										return int32(0)
									} else {
										v95 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 352, 4))) = v95
										if v93 != 0 {
											v99 = v95
										} else {
											v99 = int32(2)
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 404, 4))) = v99
										v101 = v93
										if v101 == int32(0) {
											return int32(0)
										} else {
											v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
											v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
											v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 40, 4)))
											m.T0[v109].(func(*base.Module, int32, int32, int32))(m, v106, v101, int32(0))
											mBase = m.M
											v111 = m.ExcPending
											if v111 != 0 {
												return int32(0)
											} else {
												return int32(1)
											}
										}
									}
								} else {
									v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 160, 4)))
									if v74 == int32(0) {
										v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
										v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 640, 4)))
										v93 = m.T0[v92].(func(*base.Module, int32, int32) int32)(m, v72, int32(1))
										mBase = m.M
										v94 = m.ExcPending
										if v94 != 0 {
											return int32(0)
										} else {
											v95 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 352, 4))) = v95
											if v93 != 0 {
												v99 = v95
											} else {
												v99 = int32(2)
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 404, 4))) = v99
											v101 = v93
											if v101 == int32(0) {
												return int32(0)
											} else {
												v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
												v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
												v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 40, 4)))
												m.T0[v109].(func(*base.Module, int32, int32, int32))(m, v106, v101, int32(0))
												mBase = m.M
												v111 = m.ExcPending
												if v111 != 0 {
													return int32(0)
												} else {
													return int32(1)
												}
											}
										}
									} else {
										v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 736, 4)))
										v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 72, 4)))
										if v79 == int32(0) {
											v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
											v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 640, 4)))
											v93 = m.T0[v92].(func(*base.Module, int32, int32) int32)(m, v72, int32(1))
											mBase = m.M
											v94 = m.ExcPending
											if v94 != 0 {
												return int32(0)
											} else {
												v95 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 352, 4))) = v95
												if v93 != 0 {
													v99 = v95
												} else {
													v99 = int32(2)
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 404, 4))) = v99
												v101 = v93
												if v101 == int32(0) {
													return int32(0)
												} else {
													v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
													v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
													v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 40, 4)))
													m.T0[v109].(func(*base.Module, int32, int32, int32))(m, v106, v101, int32(0))
													mBase = m.M
													v111 = m.ExcPending
													if v111 != 0 {
														return int32(0)
													} else {
														return int32(1)
													}
												}
											}
										} else {
											v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
											v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 644, 4)))
											if v83 == int32(0) {
												v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
												v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 640, 4)))
												v93 = m.T0[v92].(func(*base.Module, int32, int32) int32)(m, v72, int32(1))
												mBase = m.M
												v94 = m.ExcPending
												if v94 != 0 {
													return int32(0)
												} else {
													v95 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 352, 4))) = v95
													if v93 != 0 {
														v99 = v95
													} else {
														v99 = int32(2)
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 404, 4))) = v99
													v101 = v93
													if v101 == int32(0) {
														return int32(0)
													} else {
														v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
														v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
														v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 40, 4)))
														m.T0[v109].(func(*base.Module, int32, int32, int32))(m, v106, v101, int32(0))
														mBase = m.M
														v111 = m.ExcPending
														if v111 != 0 {
															return int32(0)
														} else {
															return int32(1)
														}
													}
												}
											} else {
												v86 = int32(0)
												v88 = F__ZN7handler13ha_index_initEjb(m, v72, v86, v86)
												mBase = m.M
												v89 = m.ExcPending
												if v89 != 0 {
													return int32(0)
												} else {
													v101 = v88
													if v101 == int32(0) {
														return int32(0)
													} else {
														v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
														v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
														v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 40, 4)))
														m.T0[v109].(func(*base.Module, int32, int32, int32))(m, v106, v101, int32(0))
														mBase = m.M
														v111 = m.ExcPending
														if v111 != 0 {
															return int32(0)
														} else {
															return int32(1)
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
		} else {
			v59 = F__Z14open_tmp_tableP5TABLE(m, v10)
			mBase = m.M
			v60 = m.ExcPending
			if v60 != 0 {
				return int32(0)
			} else {
				if v59 != 0 {
					return int32(1)
				} else {
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 340, 4)))
					v65 = m.T0[v64].(func(*base.Module, int32, int32) int32)(m, v61, int32(14))
					mBase = m.M
					v66 = m.ExcPending
					if v66 != 0 {
						return int32(0)
					} else {
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 404, 4)))
						if v73 != 0 {
							v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
							v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 640, 4)))
							v93 = m.T0[v92].(func(*base.Module, int32, int32) int32)(m, v72, int32(1))
							mBase = m.M
							v94 = m.ExcPending
							if v94 != 0 {
								return int32(0)
							} else {
								v95 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 352, 4))) = v95
								if v93 != 0 {
									v99 = v95
								} else {
									v99 = int32(2)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 404, 4))) = v99
								v101 = v93
								if v101 == int32(0) {
									return int32(0)
								} else {
									v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
									v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
									v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 40, 4)))
									m.T0[v109].(func(*base.Module, int32, int32, int32))(m, v106, v101, int32(0))
									mBase = m.M
									v111 = m.ExcPending
									if v111 != 0 {
										return int32(0)
									} else {
										return int32(1)
									}
								}
							}
						} else {
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 160, 4)))
							if v74 == int32(0) {
								v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
								v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 640, 4)))
								v93 = m.T0[v92].(func(*base.Module, int32, int32) int32)(m, v72, int32(1))
								mBase = m.M
								v94 = m.ExcPending
								if v94 != 0 {
									return int32(0)
								} else {
									v95 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 352, 4))) = v95
									if v93 != 0 {
										v99 = v95
									} else {
										v99 = int32(2)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 404, 4))) = v99
									v101 = v93
									if v101 == int32(0) {
										return int32(0)
									} else {
										v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
										v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
										v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 40, 4)))
										m.T0[v109].(func(*base.Module, int32, int32, int32))(m, v106, v101, int32(0))
										mBase = m.M
										v111 = m.ExcPending
										if v111 != 0 {
											return int32(0)
										} else {
											return int32(1)
										}
									}
								}
							} else {
								v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 736, 4)))
								v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 72, 4)))
								if v79 == int32(0) {
									v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
									v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 640, 4)))
									v93 = m.T0[v92].(func(*base.Module, int32, int32) int32)(m, v72, int32(1))
									mBase = m.M
									v94 = m.ExcPending
									if v94 != 0 {
										return int32(0)
									} else {
										v95 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 352, 4))) = v95
										if v93 != 0 {
											v99 = v95
										} else {
											v99 = int32(2)
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 404, 4))) = v99
										v101 = v93
										if v101 == int32(0) {
											return int32(0)
										} else {
											v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
											v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
											v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 40, 4)))
											m.T0[v109].(func(*base.Module, int32, int32, int32))(m, v106, v101, int32(0))
											mBase = m.M
											v111 = m.ExcPending
											if v111 != 0 {
												return int32(0)
											} else {
												return int32(1)
											}
										}
									}
								} else {
									v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
									v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 644, 4)))
									if v83 == int32(0) {
										v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
										v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 640, 4)))
										v93 = m.T0[v92].(func(*base.Module, int32, int32) int32)(m, v72, int32(1))
										mBase = m.M
										v94 = m.ExcPending
										if v94 != 0 {
											return int32(0)
										} else {
											v95 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 352, 4))) = v95
											if v93 != 0 {
												v99 = v95
											} else {
												v99 = int32(2)
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 404, 4))) = v99
											v101 = v93
											if v101 == int32(0) {
												return int32(0)
											} else {
												v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
												v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
												v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 40, 4)))
												m.T0[v109].(func(*base.Module, int32, int32, int32))(m, v106, v101, int32(0))
												mBase = m.M
												v111 = m.ExcPending
												if v111 != 0 {
													return int32(0)
												} else {
													return int32(1)
												}
											}
										}
									} else {
										v86 = int32(0)
										v88 = F__ZN7handler13ha_index_initEjb(m, v72, v86, v86)
										mBase = m.M
										v89 = m.ExcPending
										if v89 != 0 {
											return int32(0)
										} else {
											v101 = v88
											if v101 == int32(0) {
												return int32(0)
											} else {
												v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
												v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
												v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 40, 4)))
												m.T0[v109].(func(*base.Module, int32, int32, int32))(m, v106, v101, int32(0))
												mBase = m.M
												v111 = m.ExcPending
												if v111 != 0 {
													return int32(0)
												} else {
													return int32(1)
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
	} else {
		v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
		v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 404, 4)))
		if v73 != 0 {
			v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
			v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 640, 4)))
			v93 = m.T0[v92].(func(*base.Module, int32, int32) int32)(m, v72, int32(1))
			mBase = m.M
			v94 = m.ExcPending
			if v94 != 0 {
				return int32(0)
			} else {
				v95 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 352, 4))) = v95
				if v93 != 0 {
					v99 = v95
				} else {
					v99 = int32(2)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 404, 4))) = v99
				v101 = v93
				if v101 == int32(0) {
					return int32(0)
				} else {
					v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
					v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
					v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 40, 4)))
					m.T0[v109].(func(*base.Module, int32, int32, int32))(m, v106, v101, int32(0))
					mBase = m.M
					v111 = m.ExcPending
					if v111 != 0 {
						return int32(0)
					} else {
						return int32(1)
					}
				}
			}
		} else {
			v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 160, 4)))
			if v74 == int32(0) {
				v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
				v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 640, 4)))
				v93 = m.T0[v92].(func(*base.Module, int32, int32) int32)(m, v72, int32(1))
				mBase = m.M
				v94 = m.ExcPending
				if v94 != 0 {
					return int32(0)
				} else {
					v95 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 352, 4))) = v95
					if v93 != 0 {
						v99 = v95
					} else {
						v99 = int32(2)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 404, 4))) = v99
					v101 = v93
					if v101 == int32(0) {
						return int32(0)
					} else {
						v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
						v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
						v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 40, 4)))
						m.T0[v109].(func(*base.Module, int32, int32, int32))(m, v106, v101, int32(0))
						mBase = m.M
						v111 = m.ExcPending
						if v111 != 0 {
							return int32(0)
						} else {
							return int32(1)
						}
					}
				}
			} else {
				v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 736, 4)))
				v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 72, 4)))
				if v79 == int32(0) {
					v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
					v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 640, 4)))
					v93 = m.T0[v92].(func(*base.Module, int32, int32) int32)(m, v72, int32(1))
					mBase = m.M
					v94 = m.ExcPending
					if v94 != 0 {
						return int32(0)
					} else {
						v95 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 352, 4))) = v95
						if v93 != 0 {
							v99 = v95
						} else {
							v99 = int32(2)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 404, 4))) = v99
						v101 = v93
						if v101 == int32(0) {
							return int32(0)
						} else {
							v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
							v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
							v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 40, 4)))
							m.T0[v109].(func(*base.Module, int32, int32, int32))(m, v106, v101, int32(0))
							mBase = m.M
							v111 = m.ExcPending
							if v111 != 0 {
								return int32(0)
							} else {
								return int32(1)
							}
						}
					}
				} else {
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
					v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 644, 4)))
					if v83 == int32(0) {
						v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 640, 4)))
						v93 = m.T0[v92].(func(*base.Module, int32, int32) int32)(m, v72, int32(1))
						mBase = m.M
						v94 = m.ExcPending
						if v94 != 0 {
							return int32(0)
						} else {
							v95 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 352, 4))) = v95
							if v93 != 0 {
								v99 = v95
							} else {
								v99 = int32(2)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 404, 4))) = v99
							v101 = v93
							if v101 == int32(0) {
								return int32(0)
							} else {
								v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
								v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
								v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 40, 4)))
								m.T0[v109].(func(*base.Module, int32, int32, int32))(m, v106, v101, int32(0))
								mBase = m.M
								v111 = m.ExcPending
								if v111 != 0 {
									return int32(0)
								} else {
									return int32(1)
								}
							}
						}
					} else {
						v86 = int32(0)
						v88 = F__ZN7handler13ha_index_initEjb(m, v72, v86, v86)
						mBase = m.M
						v89 = m.ExcPending
						if v89 != 0 {
							return int32(0)
						} else {
							v101 = v88
							if v101 == int32(0) {
								return int32(0)
							} else {
								v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
								v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
								v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 40, 4)))
								m.T0[v109].(func(*base.Module, int32, int32, int32))(m, v106, v101, int32(0))
								mBase = m.M
								v111 = m.ExcPending
								if v111 != 0 {
									return int32(0)
								} else {
									return int32(1)
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN7Item_sp12execute_implEP3THDPP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v17 int64
	_ = v17
	var v19, v19__h uint64
	_, _ = v19, v19__h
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
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113, v113__h uint64
	_, _ = v113, v113__h
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v126 int64
	_ = v126
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v149 int64
	_ = v149
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v185 int64
	_ = v185
	var v192 int32
	_ = v192
	v5 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(288)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 248, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v5
	v17 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8))) = v17
	v19, v19__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v11, v5, v19, v19__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 8))) = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4))) = v5
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 244, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7160, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v29 == v5 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	goto L5
L2:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 40, 4)))
	if v32 == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7160, 4))) = v32
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	goto L1
L4:
	;
	m.G0 = v11 + int32(288)
	return v192
L5:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 240, 1))))
	if v39 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7160, 4))) = v28
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4)))
	if v163 == int32(0) {
		v192 = v91
		goto L4
	} else {
		goto L46
	}
L7:
	;
	v125 = int32(m.ExcTag)
	v126 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4)))
	if v129 != 0 {
		goto L35
	} else {
		goto L36
	}
L8:
	;
	F__ZN3THD25reset_sub_statement_stateEP19Sub_statement_statej(m, l1, v11, int32(2))
	mBase = m.M
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	if v64 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L9:
	;
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395752, 0, 1))))
	if v41 != 0 {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v42 = int32(1)
	if base.Ui32(v27) <= base.Ui32(v42) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465452, 0, 4)))
	if v49 == int32(1) {
		goto L8
	} else {
		goto L15
	}
L12:
	;
	v45 = v42
	goto L14
L13:
	;
	v45 = v27
	goto L14
L14:
	;
	switch v45 - int32(1) {
	case 0, 3:
		goto L11
	default:
		goto L8
	}
L15:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2320, 4)))
	if v52 != int32(1) {
		goto L8
	} else {
		goto L16
	}
L16:
	;
	v56 = int32(0)
	F_my_error(m, int32(1418), v56, v56)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L7
	} else {
		goto L17
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7160, 4))) = v28
	v192 = int32(1)
	goto L4
L18:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412692, 0, 4)))
	v70 = l0 + int32(88)
	v72 = int32(0)
	F__Z14init_sql_allocjP11st_mem_rootjjm(m, v68, v70, int32(8192), v72, v72)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L7
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v89 = l0 + int32(84)
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v91 = F__ZN7sp_head16execute_functionEP3THDPP4ItemjP5FieldPP11sp_rcontextP11Query_arena(m, v86, l1, l2, l3, v87, v89, v90)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L7
	} else {
		goto L22
	}
L21:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v77 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 16, 2))) = uint16(v77)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 12, 4))) = int32(5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 8, 4))) = v70
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4))) = v77
	goto L20
L22:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
	if v91 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L23:
	;
	F__ZN3THD27restore_sub_statement_stateEP19Sub_statement_state(m, l1, v11)
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L7
	} else {
		goto L34
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = int32(0)
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	F__ZN11Query_arena10free_itemsEv(m, v103)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L7
	} else {
		goto L32
	}
L25:
	;
	F__ZN11sp_rcontextD2Ev(m, v93)
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L7
	} else {
		goto L31
	}
L26:
	;
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 6, 1))))
	if v96 != 0 {
		goto L25
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	if v93 == int32(0) {
		goto L24
	} else {
		goto L30
	}
L29:
	;
	goto L23
L30:
	;
	goto L25
L31:
	;
	goto L24
L32:
	;
	v107 = l0 + int32(88)
	F_free_root(m, v107, int32(0))
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L7
	} else {
		goto L33
	}
L33:
	;
	v111 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 32, 4))) = v111
	v113, v113__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v107, int32(16), v113, v113__h)
	base.Simd_p_v128_store(m, v107, v111, v113, v113__h)
	goto L23
L34:
	;
	goto L6
L35:
	;
	v130 = v129
	goto L38
L36:
	;
	goto L37
L37:
	;
	{
		m.ExcTag = uint32(v125)
		m.ExcVals[0] = uint64(v126)
		m.ExcPending = 1
	}
	goto L45
L38:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 24, 4)))
	if v130 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	goto L37
L40:
	;
	if v138 != 0 {
		v130 = v138
		goto L38
	} else {
		goto L44
	}
L41:
	;
	F_dlfree(m, v130)
	mBase = m.M
	goto L40
L42:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v142 == int32(0) {
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v146 = F_malloc_usable_size(m, v130)
	mBase = m.M
	v149 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v146))
	goto L41
L44:
	;
	goto L39
L45:
	;
	return int32(0)
L46:
	;
	v166 = v163
	goto L47
L47:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 24, 4)))
	if v166 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L48:
	;
	v192 = v91
	goto L4
L49:
	;
	if v174 != 0 {
		v166 = v174
		goto L47
	} else {
		goto L53
	}
L50:
	;
	F_dlfree(m, v166)
	mBase = m.M
	goto L49
L51:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v178 == int32(0) {
		goto L50
	} else {
		goto L52
	}
L52:
	;
	v182 = F_malloc_usable_size(m, v166)
	mBase = m.M
	v185 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v182))
	goto L50
L53:
	;
	goto L48
}
func F__ZN7Item_spD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16263620)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if v5 != 0 {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
		m.T0[v7].(func(*base.Module, int32))(m, v5)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			return l0
		}
	} else {
		return l0
	}
}
func F__ZN7Manager12poisonLockedERKNSt3__212basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v32 int64
	_ = v32
	var v34 int32
	_ = v34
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
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int64
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int64
	_ = v63
	var v67, v67__h uint64
	_, _ = v67, v67__h
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v75 int64
	_ = v75
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int64
	_ = v100
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int64
	_ = v136
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v152 int64
	_ = v152
	var v158 int32
	_ = v158
	var v159 int64
	_ = v159
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v177 int64
	_ = v177
	var v185 int32
	_ = v185
	var v186 int64
	_ = v186
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v207 int64
	_ = v207
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v224 int64
	_ = v224
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v258 int32
	_ = v258
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v306 int32
	_ = v306
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v379 int32
	_ = v379
	var v393 int32
	_ = v393
	var v396 int64
	_ = v396
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	v9 = m.G0
	v11 = v9 - int32(112)
	m.G0 = v11
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 531, 1))))
	if v13 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v11 + int32(112)
	return
L2:
	;
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 530, 1))))
	if v14&int32(1) != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v17 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 529, 1))) = uint8(v17)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 531, 1))) = uint8(v17)
	v22 = l0 + int32(536)
	if v22 == l1 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 8))) = int64(0)
	goto L21
L5:
	;
	v24 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 11, 1))))
	v25 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 547, 1))))
	if int32(0) <= v25 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	if int32(0) <= v24 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v40 = base.B2i32(v24 < int32(0))
	if v24 < int32(0) {
		goto L14
	} else {
		goto L15
	}
L9:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = v30
	v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8))) = v32
	goto L4
L10:
	;
	goto L11
L11:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v36 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_no_aliasILb1EEERS5_PKcm(m, v22, v34, v35)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	return
L13:
	;
	goto L4
L14:
	;
	v41 = v38
	goto L16
L15:
	;
	v41 = l1
	goto L16
L16:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v24 < int32(0) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v43 = v42
	goto L19
L18:
	;
	v43 = v24
	goto L19
L19:
	;
	v44 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_no_aliasILb0EEERS5_PKcm(m, v22, v41, v43)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L12
	} else {
		goto L20
	}
L20:
	;
	goto L4
L21:
	;
	v50 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 11, 1))))
	if int32(0) <= v50 {
		goto L25
	} else {
		goto L26
	}
L22:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 4)))
	if v194 != 0 {
		goto L75
	} else {
		goto L76
	}
L23:
	;
	v185 = int32(m.ExcTag)
	v186 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v11+int32(24))
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L12
	} else {
		goto L74
	}
L24:
	;
	v63 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 56, 8))) = v63
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 8))) = v63
	v67, v67__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v11, int32(64), v67, v67__h)
	v70 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 80, 4))) = v70
	v73 = int32(105)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 1))) = uint8(v73)
	v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 8))) = v75
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 100, 4))) = v70
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 92, 8))) = v63
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	v83 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 19, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 108, 1))) = uint8(v70)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 104, 4))) = v11 + int32(92)
	goto L29
L25:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v53
	v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8))) = v55
	goto L24
L26:
	;
	goto L27
L27:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE25__init_copy_ctor_externalEPKcm(m, v11+int32(8), v59, v60)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L23
	} else {
		goto L28
	}
L28:
	;
	goto L24
L29:
	;
	v91 = base.B2i32(v83 < int32(0))
	if v83 < int32(0) {
		goto L32
	} else {
		goto L33
	}
L30:
	;
	goto L22
L31:
	;
	v158 = int32(m.ExcTag)
	v159 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	v162 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 19, 1))))
	if v162 < int32(0) {
		goto L67
	} else {
		goto L68
	}
L32:
	;
	v92 = v82
	goto L34
L33:
	;
	v92 = v83
	goto L34
L34:
	;
	if v92 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	goto L38
L36:
	;
	v126 = v70
	v127 = v70
	goto L37
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 80, 4))) = v126
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 76, 4))) = v126
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 4))) = v127
	goto L56
L38:
	;
	if v92 < int32(0) {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	if v92 != 0 {
		goto L50
	} else {
		goto L51
	}
L40:
	;
	v99 = int32(m.ExcTag)
	v100 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	v104 = v11 + int32(104)
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 4, 1))))
	if v107 != 0 {
		goto L47
	} else {
		goto L48
	}
L41:
	;
	F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L40
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v97 = F__Znwm(m, v92)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L40
	} else {
		goto L45
	}
L44:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L45:
	;
	goto L39
L46:
	;
	{
		m.ExcTag = uint32(v99)
		m.ExcVals[0] = uint64(v100)
		m.ExcPending = 1
	}
	goto L31
L47:
	;
	goto L46
L48:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4)))
	if v109 == int32(0) {
		goto L47
	} else {
		goto L49
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 4, 4))) = v109
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 8, 4)))
	F___wrap_free(m, v114)
	mBase = m.M
	goto L47
L50:
	;
	if v83 < int32(0) {
		goto L53
	} else {
		goto L54
	}
L51:
	;
	goto L52
L52:
	;
	v126 = v92 + v97
	v127 = v97
	goto L37
L53:
	;
	v123 = v81
	goto L55
L54:
	;
	v123 = v11 + int32(8)
	goto L55
L55:
	;
	base.MemoryCopy(m, v97, v123, v92)
	goto L52
L56:
	;
	F__ZN7Manager4emitE5Frame(m, l0, v11+int32(32))
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	goto L30
L58:
	;
	v135 = int32(m.ExcTag)
	v136 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 4)))
	if v139 != 0 {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	goto L57
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 76, 4))) = v139
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 80, 4)))
	if v139 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L61:
	;
	goto L62
L62:
	;
	{
		m.ExcTag = uint32(v135)
		m.ExcVals[0] = uint64(v136)
		m.ExcPending = 1
	}
	goto L31
L63:
	;
	goto L62
L64:
	;
	F_dlfree(m, v139)
	mBase = m.M
	goto L63
L65:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v145 == int32(0) {
		goto L64
	} else {
		goto L66
	}
L66:
	;
	v149 = F_malloc_usable_size(m, v139)
	mBase = m.M
	v152 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v149))
	goto L64
L67:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	if v166 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L68:
	;
	goto L69
L69:
	;
	{
		m.ExcTag = uint32(v158)
		m.ExcVals[0] = uint64(v159)
		m.ExcPending = 1
	}
	goto L23
L70:
	;
	goto L69
L71:
	;
	F_dlfree(m, v166)
	mBase = m.M
	goto L70
L72:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v170 == int32(0) {
		goto L71
	} else {
		goto L73
	}
L73:
	;
	v174 = F_malloc_usable_size(m, v166)
	mBase = m.M
	v177 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v174))
	goto L71
L74:
	;
	{
		m.ExcTag = uint32(v185)
		m.ExcVals[0] = uint64(v186)
		m.ExcPending = 1
	}
	goto L12
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 76, 4))) = v194
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 80, 4)))
	if v194 == int32(0) {
		goto L79
	} else {
		goto L80
	}
L76:
	;
	goto L77
L77:
	;
	v209 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 19, 1))))
	if v209 < int32(0) {
		goto L82
	} else {
		goto L83
	}
L78:
	;
	goto L77
L79:
	;
	F_dlfree(m, v194)
	mBase = m.M
	goto L78
L80:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v200 == int32(0) {
		goto L79
	} else {
		goto L81
	}
L81:
	;
	v204 = F_malloc_usable_size(m, v194)
	mBase = m.M
	v207 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v204))
	goto L79
L82:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	if v213 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L83:
	;
	goto L84
L84:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v227 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 11, 1))))
	v229 = base.B2i32(v227 < int32(0))
	if v227 < int32(0) {
		goto L91
	} else {
		goto L92
	}
L85:
	;
	goto L84
L86:
	;
	F_dlfree(m, v213)
	mBase = m.M
	goto L85
L87:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v217 == int32(0) {
		goto L86
	} else {
		goto L88
	}
L88:
	;
	v221 = F_malloc_usable_size(m, v213)
	mBase = m.M
	v224 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v221))
	goto L86
L89:
	;
	F__ZN7Manager12cancelLockedEi(m, l0, v426)
	mBase = m.M
	v428 = m.ExcPending
	if v428 != 0 {
		goto L12
	} else {
		goto L141
	}
L90:
	;
	v426 = int32(15)
	goto L89
L91:
	;
	v230 = v226
	goto L93
L92:
	;
	v230 = v227
	goto L93
L93:
	;
	if v230 < int32(8) {
		goto L90
	} else {
		goto L94
	}
L94:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v227 < int32(0) {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v234 = v233
	goto L97
L96:
	;
	v234 = l1
	goto L97
L97:
	;
	v235 = v234 + v230
	v237 = v234
	v239 = v230
	goto L98
L98:
	;
	v246 = v239 - int32(7)
	v247 = int32(0)
	if v237&int32(3) == v247 {
		goto L104
	} else {
		goto L105
	}
L99:
	;
	if v393 == v235 {
		goto L90
	} else {
		goto L139
	}
L100:
	;
	if v393 == int32(0) {
		goto L90
	} else {
		goto L134
	}
L101:
	;
	v393 = int32(0)
	goto L100
L102:
	;
	v371 = v363
	v372 = v364
	goto L128
L103:
	;
	if v318 == int32(0) {
		goto L101
	} else {
		goto L119
	}
L104:
	;
	v316 = v237
	v317 = v246
	v318 = base.B2i32(v246 != v247)
	goto L103
L105:
	;
	if v246 == int32(0) {
		goto L104
	} else {
		goto L106
	}
L106:
	;
	v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 1))))
	if v258 == int32(100) {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v363 = v237
	v364 = v246
	goto L102
L108:
	;
	goto L109
L109:
	;
	v262 = int32(1)
	v263 = v246 - v262
	v264 = int32(0)
	v265 = base.B2i32(v263 != v264)
	v267 = v237 + v262
	if v267&int32(3) == v264 {
		v316 = v267
		v317 = v263
		v318 = v265
		goto L103
	} else {
		goto L110
	}
L110:
	;
	if v263 == int32(0) {
		v316 = v267
		v317 = v263
		v318 = v265
		goto L103
	} else {
		goto L111
	}
L111:
	;
	v274 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 1))))
	if v274 == int32(100) {
		v363 = v267
		v364 = v263
		goto L102
	} else {
		goto L112
	}
L112:
	;
	v278 = int32(2)
	v279 = v246 - v278
	v280 = int32(0)
	v281 = base.B2i32(v279 != v280)
	v283 = v237 + v278
	if v283&int32(3) == v280 {
		v316 = v283
		v317 = v279
		v318 = v281
		goto L103
	} else {
		goto L113
	}
L113:
	;
	if v279 == int32(0) {
		v316 = v283
		v317 = v279
		v318 = v281
		goto L103
	} else {
		goto L114
	}
L114:
	;
	v290 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 1))))
	if v290 == int32(100) {
		v363 = v283
		v364 = v279
		goto L102
	} else {
		goto L115
	}
L115:
	;
	v294 = int32(3)
	v295 = v246 - v294
	v296 = int32(0)
	v297 = base.B2i32(v295 != v296)
	v299 = v237 + v294
	if v299&v294 == v296 {
		v316 = v299
		v317 = v295
		v318 = v297
		goto L103
	} else {
		goto L116
	}
L116:
	;
	if v295 == int32(0) {
		v316 = v299
		v317 = v295
		v318 = v297
		goto L103
	} else {
		goto L117
	}
L117:
	;
	v306 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 0, 1))))
	if v306 == int32(100) {
		v363 = v299
		v364 = v295
		goto L102
	} else {
		goto L118
	}
L118:
	;
	v310 = int32(4)
	v313 = v246 - v310
	v316 = v237 + v310
	v317 = v313
	v318 = base.B2i32(v313 != int32(0))
	goto L103
L119:
	;
	v321 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 1))))
	if v321 == int32(100) {
		v355 = v316
		v356 = v317
		goto L120
	} else {
		goto L121
	}
L120:
	;
	if v356 == int32(0) {
		goto L101
	} else {
		goto L127
	}
L121:
	;
	if base.Ui32(v317) < base.Ui32(int32(4)) {
		v355 = v316
		v356 = v317
		goto L120
	} else {
		goto L122
	}
L122:
	;
	v334 = v316
	v335 = v317
	goto L123
L123:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 4)))
	v339 = v338 ^ int32(1684300900)
	v342 = int32(-2139062144)
	if (int32(16843008)-v339|v339)&v342 != v342 {
		v363 = v334
		v364 = v335
		goto L102
	} else {
		goto L125
	}
L124:
	;
	v355 = v347
	v356 = v349
	goto L120
L125:
	;
	v346 = int32(4)
	v347 = v334 + v346
	v349 = v335 - v346
	if base.Ui32(int32(3)) < base.Ui32(v349) {
		v334 = v347
		v335 = v349
		goto L123
	} else {
		goto L126
	}
L126:
	;
	goto L124
L127:
	;
	v363 = v355
	v364 = v356
	goto L102
L128:
	;
	v374 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 1))))
	if int32(100) == v374 {
		goto L130
	} else {
		goto L131
	}
L129:
	;
	goto L101
L130:
	;
	v393 = v371
	goto L100
L131:
	;
	goto L132
L132:
	;
	v376 = int32(1)
	v379 = v372 - v376
	if v379 != 0 {
		v371 = v371 + v376
		v372 = v379
		goto L128
	} else {
		goto L133
	}
L133:
	;
	goto L129
L134:
	;
	v396 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 0, 8)))
	if v396 != int64(7308895159530382692) {
		goto L135
	} else {
		goto L136
	}
L135:
	;
	v400 = v393 + int32(1)
	v401 = v235 - v400
	if int32(8) <= v401 {
		v237 = v400
		v239 = v401
		goto L98
	} else {
		goto L138
	}
L136:
	;
	goto L137
L137:
	;
	goto L99
L138:
	;
	goto L90
L139:
	;
	if v393-v234 != int32(-1) {
		v426 = int32(73)
		goto L89
	} else {
		goto L140
	}
L140:
	;
	goto L90
L141:
	;
	goto L1
}
func F__ZN7Manager5frameEijRKNSt3__210shared_ptrI7SessionEEyNS0_12basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int64
	_ = v15
	var v26 int64
	_ = v26
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int64
	_ = v51
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int64
	_ = v83
	v3 = l2
	v8 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(32)
	m.G0 = v13
	v15 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v8
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v8
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l3
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v3)
	v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 552, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = v8
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 8))) = v15
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 4)))
	v34 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 11, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 1))) = uint8(v8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = v13 + int32(12)
	v42 = base.B2i32(v34 < v8)
	if v34 < v8 {
		v43 = v33
	} else {
		v43 = v34
	}
	if v43 != 0 {
		if v43 < int32(0) {
			F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
			mBase = m.M
			v47 = m.ExcPending
			if v47 != 0 {
				v50 = int32(m.ExcTag)
				v51 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v13
				v55 = v13 + int32(24)
				v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 1))))
				if v58 != 0 {
				} else {
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
					if v60 == int32(0) {
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4))) = v60
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4)))
						F___wrap_free(m, v65)
						mBase = m.M
					}
				}
				{
					m.ExcTag = uint32(v50)
					m.ExcVals[0] = uint64(v51)
					m.ExcPending = 1
				}
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v48 = F__Znwm(m, v43)
			mBase = m.M
			v49 = m.ExcPending
			if v49 != 0 {
				v50 = int32(m.ExcTag)
				v51 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v13
				v55 = v13 + int32(24)
				v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 1))))
				if v58 != 0 {
				} else {
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
					if v60 == int32(0) {
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4))) = v60
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4)))
						F___wrap_free(m, v65)
						mBase = m.M
					}
				}
				{
					m.ExcTag = uint32(v50)
					m.ExcVals[0] = uint64(v51)
					m.ExcPending = 1
				}
				return
			} else {
				if v43 != 0 {
					if v34 < v8 {
						v72 = v32
					} else {
						v72 = l6
					}
					base.MemoryCopy(m, v48, v72, v43)
				} else {
				}
				v75 = v48
				v76 = v48 + v43
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v76
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v76
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v75
				v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
				if v80 != 0 {
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v81
					v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = v83
				} else {
				}
				m.G0 = v13 + int32(32)
				return
			}
		}
	} else {
		v75 = v8
		v76 = v8
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v76
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v76
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v75
		v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
		if v80 != 0 {
			v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v81
			v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = v83
		} else {
		}
		m.G0 = v13 + int32(32)
		return
	}
}
func F__ZN7analyse8send_rowER4ListI4ItemE(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = v4 + int64(1)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	if v8 != v9 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v12 = v8
	goto L4
L2:
	;
	goto L3
L3:
	;
	return int32(0)
L4:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	m.T0[v16].(func(*base.Module, int32))(m, v14)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	return int32(0)
L7:
	;
	v22 = v12 + int32(4)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	if v22 != v23 {
		v12 = v22
		goto L4
	} else {
		goto L8
	}
L8:
	;
	goto L5
}
func F__ZN7handler10index_readEPhPKhj16ha_rkey_function(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	return int32(131)
}
func F__ZN7handler11ha_truncateEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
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
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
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
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 369, 1))))
	if v4 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v7 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 369, 1))) = uint8(v7)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v12 != 0 {
		goto L6
	} else {
		goto L7
	}
L2:
	;
	goto L3
L3:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 748, 4)))
	v46 = m.T0[v45].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L19
	} else {
		goto L20
	}
L4:
	;
	goto L3
L5:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v21 = v16 + v18<<(uint(int32(5))%32)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 7560, 4)))
	if v22 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L6:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4)))
	if v13 != 0 {
		v16 = v13
		goto L5
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	v15 = F__current_thd(m)
	mBase = m.M
	v16 = v15
	goto L5
L9:
	;
	goto L8
L10:
	;
	goto L4
L11:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v25 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 10, 1))))
	if v33&int32(1) == int32(0) {
		goto L10
	} else {
		goto L17
	}
L13:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 552, 4)))
	if v26 != 0 {
		v32 = v17
		goto L12
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 7564, 1))))
	v29 = v27 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 7564, 1))) = uint8(v29)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v32 = v31
	goto L12
L16:
	;
	goto L15
L17:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 7564, 1))))
	v40 = v38 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 7564, 1))) = uint8(v40)
	goto L10
L18:
	;
	return v75
L19:
	;
	return int32(0)
L20:
	;
	if v46 != 0 {
		v75 = v46
		goto L18
	} else {
		goto L21
	}
L21:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 644, 4)))
	v55 = v52
	goto L22
L22:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 648, 4)))
	if base.Ui32(v58) <= base.Ui32(v55) {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	v75 = v70
	goto L18
L24:
	;
	v75 = int32(0)
	goto L18
L25:
	;
	goto L26
L26:
	;
	v61 = F__ZN5TABLE12hlindex_openEj(m, v56, v55)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L19
	} else {
		goto L27
	}
L27:
	;
	if v61 != 0 {
		v75 = v61
		goto L18
	} else {
		goto L28
	}
L28:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v64 = F__ZN5TABLE12hlindex_lockEj(m, v63)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L19
	} else {
		goto L29
	}
L29:
	;
	if v64 != 0 {
		v75 = v64
		goto L18
	} else {
		goto L30
	}
L30:
	;
	v66 = int32(1)
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v70 = F__ZN5TABLE23hlindexes_on_delete_allEb(m, v68, v66)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L19
	} else {
		goto L31
	}
L31:
	;
	if v70 == int32(0) {
		v55 = v55 + v66
		goto L22
	} else {
		goto L32
	}
L32:
	;
	goto L23
}
func F__ZN7handler13ha_delete_rowEPKh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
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
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int64
	_ = v60
	var v62 int64
	_ = v62
	var v64 int32
	_ = v64
	var v65 int64
	_ = v65
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v90 int64
	_ = v90
	var v91 int64
	_ = v91
	var v96 int64
	_ = v96
	var v99 int64
	_ = v99
	var v106 int32
	_ = v106
	var v107 int64
	_ = v107
	var v108 int64
	_ = v108
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int64
	_ = v122
	var v126 int64
	_ = v126
	var v127 int64
	_ = v127
	var v129 int64
	_ = v129
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v153 int64
	_ = v153
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v196 int64
	_ = v196
	var v197 int64
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v204 int32
	_ = v204
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v269 int64
	_ = v269
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v306 int32
	_ = v306
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v369 int64
	_ = v369
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v384 int32
	_ = v384
	var v385 int64
	_ = v385
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
	var v398 int32
	_ = v398
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v415 int32
	_ = v415
	var v418 int32
	_ = v418
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 369, 1))))
	if v12 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v15 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 369, 1))) = uint8(v15)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v20 != 0 {
		goto L6
	} else {
		goto L7
	}
L2:
	;
	goto L3
L3:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 32, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 3496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 3496, 4))) = v54 + int32(1)
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 32, 4)))
	v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 10112, 8)))
	v62 = v60 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 10112, 8))) = v62
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 48, 4)))
	v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4544, 8)))
	if base.Ui64(v65) < base.Ui64(v62) {
		goto L18
	} else {
		goto L19
	}
L4:
	;
	goto L3
L5:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v29 = v24 + v26<<(uint(int32(5))%32)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 7560, 4)))
	if v30 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L6:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 32, 4)))
	if v21 != 0 {
		v24 = v21
		goto L5
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	v23 = F__current_thd(m)
	mBase = m.M
	v24 = v23
	goto L5
L9:
	;
	goto L8
L10:
	;
	goto L4
L11:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v33 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 10, 1))))
	if v41&int32(1) == int32(0) {
		goto L10
	} else {
		goto L17
	}
L13:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 552, 4)))
	if v34 != 0 {
		v40 = v25
		goto L12
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 7564, 1))))
	v37 = v35 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 7564, 1))) = uint8(v37)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v40 = v39
	goto L12
L16:
	;
	goto L15
L17:
	;
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 7564, 1))))
	v48 = v46 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 7564, 1))) = uint8(v48)
	goto L10
L18:
	;
	F__ZN3THD31killed_for_exceeding_limit_rowsEv(m, v59)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L20
L20:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1064, 4)))
	if v71 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L21:
	;
	return int32(0)
L22:
	;
	goto L20
L23:
	;
	if v135 != 0 {
		v418 = v135
		goto L42
	} else {
		goto L43
	}
L24:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 660, 4)))
	v76 = m.T0[v75].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L21
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 32, 4)))
	v82 = m.G0
	v84 = v82 - int32(16)
	m.G0 = v84
	v87 = F_gettimeofday(m, v84)
	mBase = m.M
	if v87 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L27:
	;
	v135 = v76
	goto L23
L28:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 16, 8))) = v99
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 10640, 4)))
	if v106 != 0 {
		goto L34
	} else {
		goto L35
	}
L29:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8))) = v99
	m.G0 = v84 + int32(16)
	goto L28
L30:
	;
	v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 8, 8)))
	v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 8)))
	v99 = v90 + v91*int64(1000000)
	goto L29
L31:
	;
	goto L32
L32:
	;
	v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8)))
	v99 = v96 + int64(1)
	goto L29
L33:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 660, 4)))
	v116 = m.T0[v115].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L21
	} else {
		goto L37
	}
L34:
	;
	v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 8)))
	v108 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 10648, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 8))) = v107 + (v99 - v108)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 10640, 4))) = int32(0)
	goto L36
L35:
	;
	goto L36
L36:
	;
	goto L33
L37:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1064, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 32, 4)))
	v122 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 8))) = v122 + int64(1)
	v126 = F_my_timer_microseconds(m)
	mBase = m.M
	v127 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 16, 8)))
	v129 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 8, 8))) = v126 - v127 + v129
	F__Z24process_gap_time_trackerP3THDy(m, v120, v126)
	mBase = m.M
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 24, 4)))
	if v133 != 0 {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	v135 = v116
	goto L23
L39:
	;
	F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery(m, v120, v133, v126)
	mBase = m.M
	goto L41
L40:
	;
	goto L41
L41:
	;
	goto L38
L42:
	;
	return v418
L43:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 156, 4)))
	if v139 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	if v152 != 0 {
		v418 = v152
		goto L42
	} else {
		goto L50
	}
L45:
	;
	v152 = int32(0)
	goto L44
L46:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 32, 4)))
	if v142 == int32(0) {
		goto L45
	} else {
		goto L47
	}
L47:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 112, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 644, 4)))
	v148 = F__Z16mhnsw_invalidateP5TABLEPKhP6st_key(m, v138, l1)
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L21
	} else {
		goto L48
	}
L48:
	;
	if v148 != 0 {
		v152 = v148
		goto L44
	} else {
		goto L49
	}
L49:
	;
	goto L45
L50:
	;
	v153 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 480, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 480, 8))) = v153 + int64(1)
	v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1208, 1))))
	if v157 != int32(1) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	return int32(0)
L52:
	;
	goto L53
L53:
	;
	v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1210, 1))))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 32, 4)))
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 9624, 1))))
	if v165 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v172 = F__ZN3THD21binlog_setup_trx_dataEv(m, v164)
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L21
	} else {
		goto L58
	}
L55:
	;
	v166 = F__ZN3THD23binlog_write_table_mapsEv(m, v164)
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L21
	} else {
		goto L56
	}
L56:
	;
	if v166 == int32(0) {
		goto L54
	} else {
		goto L57
	}
L57:
	;
	return int32(161)
L58:
	;
	if v172 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	return int32(128)
L60:
	;
	goto L61
L61:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 1904, 4)))
	v182 = int32(1)
	v183 = (int32(base.Ui32(v178)>>(uint(int32(25))%32)) | v162) & v182
	if v183 != 0 {
		v210 = v182
		goto L63
	} else {
		goto L64
	}
L62:
	;
	if v213 != 0 {
		goto L74
	} else {
		goto L75
	}
L63:
	;
	v213 = v210
	goto L62
L64:
	;
	v187 = F_thd_get_ha_data(m, v164, int32(27468872))
	mBase = m.M
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 9620, 4)))
	if v188 == int32(2) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v213 = int32(0)
	goto L62
L66:
	;
	goto L67
L67:
	;
	v192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 2455, 1))))
	if v192 != 0 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v213 = int32(0)
	goto L62
L69:
	;
	goto L70
L70:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 496, 4)))
	if v194 != 0 {
		v210 = v182
		goto L63
	} else {
		goto L71
	}
L71:
	;
	v196 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 528, 4))))
	v197 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 272, 8)))
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 312, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 304, 4)))
	if v196 == v197+base.I64_extend_i32_s(v198-v199) {
		v210 = int32(0)
		goto L63
	} else {
		goto L72
	}
L72:
	;
	v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 500, 1))))
	v210 = base.B2i32(v204&int32(10) != int32(0))
	goto L63
L73:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 2324, 4)))
	v219 = m.G0
	v221 = v219 - int32(32)
	m.G0 = v221
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 336, 4)))
	F__Z25binlog_prepare_row_imagesP5TABLE21enum_binlog_row_image(m, v163, v218)
	mBase = m.M
	v225 = m.ExcPending
	if v225 != 0 {
		goto L21
	} else {
		goto L77
	}
L74:
	;
	v216 = int32(272)
	goto L76
L75:
	;
	v216 = int32(8)
	goto L76
L76:
	;
	goto L73
L77:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 336, 4)))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4)))
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 588, 4)))
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 424, 4)))
	v239 = v235<<(uint(int32(1))%32) + v238
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 608, 4)))
	if v240 != 0 {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4)))
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 608, 4)))
	if v312 == int32(0) {
		goto L95
	} else {
		goto L96
	}
L79:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 36, 4)))
	v242 = l1 - v241
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 268, 4)))
	v249 = v245
	v250 = v240 << (uint(int32(2)) % 32)
	v251 = v239
	goto L82
L80:
	;
	v306 = v239
	goto L81
L81:
	;
	goto L78
L82:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 4)))
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 116, 4)))
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4)))
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257+v258<<(uint(int32(2))%32))), 0, 4)))
	v263 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 100, 2))))
	v269 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+int32(base.Ui32(v263)>>(uint(int32(3))%32))&int32(8184))), 0, 8)))
	if int64(base.Ui64(v269)>>(uint(base.I64_extend_i32_u(v263))%64))&int64(1) == int64(0) {
		v293 = v251
		goto L84
	} else {
		goto L85
	}
L83:
	;
	v306 = v293
	goto L81
L84:
	;
	v297 = int32(4)
	v300 = v250 - v297
	if v300 != 0 {
		v249 = v249 + v297
		v250 = v300
		v251 = v293
		goto L82
	} else {
		goto L91
	}
L85:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 8, 4)))
	if v276 != 0 {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	if v283&int32(255) != 0 {
		v293 = v251
		goto L84
	} else {
		goto L90
	}
L87:
	;
	v277 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 102, 1))))
	v279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276+v242)), 0, 1))))
	v283 = v277 & v279
	goto L86
L88:
	;
	goto L89
L89:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 12, 4)))
	v282 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 506, 1))))
	v283 = v282
	goto L86
L90:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 4, 4)))
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 148, 4)))
	v289 = F__ZNK10Field_blob10get_lengthEPKhj(m, v286+v242, v288)
	mBase = m.M
	v293 = v289 + v251 + int32(8)
	goto L84
L91:
	;
	goto L83
L92:
	;
	m.G0 = v221 + int32(32)
	if v406 != 0 {
		goto L127
	} else {
		goto L128
	}
L93:
	;
	goto L105
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 28, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 24, 4))) = v342
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 16, 1))) = uint8(v343)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 20, 4))) = v342
	if v342 != 0 {
		v350 = v342
		v351 = v343
		goto L93
	} else {
		goto L103
	}
L95:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 48, 4)))
	if v315 != 0 {
		goto L98
	} else {
		goto L99
	}
L96:
	;
	goto L97
L97:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412552, 0, 4)))
	v340 = F_my_malloc(m, v306, int32(16))
	mBase = m.M
	v341 = m.ExcPending
	if v341 != 0 {
		goto L21
	} else {
		goto L102
	}
L98:
	;
	v316 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 28, 4))) = v316
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 24, 4))) = v315
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 16, 1))) = uint8(v316)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 20, 4))) = v315
	v350 = v315
	v351 = v316
	goto L93
L99:
	;
	goto L100
L100:
	;
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 588, 4)))
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 424, 4)))
	v332 = F_alloc_root(m, v163+int32(560), v325<<(uint(int32(2))%32)+v328<<(uint(int32(1))%32))
	mBase = m.M
	v333 = m.ExcPending
	if v333 != 0 {
		goto L21
	} else {
		goto L101
	}
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 48, 4))) = v332
	v342 = v332
	v343 = int32(0)
	goto L94
L102:
	;
	v342 = v340
	v343 = int32(1)
	goto L94
L103:
	;
	v406 = int32(128)
	goto L92
L104:
	;
	if v351 == int32(0) {
		v406 = v394
		goto L92
	} else {
		goto L121
	}
L105:
	;
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 336, 4)))
	v353 = F__Z8pack_rowP5TABLEPK9st_bitmapPhPKh(m, v163, v352, v350, l1)
	mBase = m.M
	v354 = m.ExcPending
	if v354 != 0 {
		goto L107
	} else {
		goto L108
	}
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 336, 4))) = v223
	v394 = v379
	goto L104
L107:
	;
	v384 = int32(m.ExcTag)
	v385 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v221
	F__ZN12_GLOBAL__N_115Row_data_memoryD2Ev(m, v221+int32(16))
	mBase = m.M
	v391 = m.ExcPending
	if v391 != 0 {
		goto L21
	} else {
		goto L120
	}
L108:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 8, 4))) = int32(32)
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395632, 0, 4)))
	if base.Ui32(v360) <= base.Ui32(v353) {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v362 = int32(10651)
	goto L111
L110:
	;
	v362 = int32(10652)
	goto L111
L111:
	;
	v365 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395628, 0, 1))))
	if v365 != 0 {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v366 = v362
	goto L114
L113:
	;
	v366 = int32(10652)
	goto L114
L114:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 12, 4))) = v366
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 2352, 4)))
	v369 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 8))) = v369
	v372 = F__ZN9Event_log26prepare_pending_rows_eventEP3THDP5TABLEP17binlog_cache_datajmb18Rows_event_factory(m, int32(27464520), v164, v163, v172+v216, v368, v353, v183, v221)
	mBase = m.M
	v373 = m.ExcPending
	if v373 != 0 {
		goto L107
	} else {
		goto L115
	}
L115:
	;
	if v372 == int32(0) {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v394 = int32(128)
	goto L104
L117:
	;
	goto L118
L118:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 0, 4)))
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 52, 4)))
	v379 = m.T0[v378].(func(*base.Module, int32, int32, int32) int32)(m, v372, v350, v353)
	mBase = m.M
	v380 = m.ExcPending
	if v380 != 0 {
		goto L107
	} else {
		goto L119
	}
L119:
	;
	goto L106
L120:
	;
	{
		m.ExcTag = uint32(v384)
		m.ExcVals[0] = uint64(v385)
		m.ExcPending = 1
	}
	goto L21
L121:
	;
	goto L122
L122:
	;
	F_my_free(m, v350)
	mBase = m.M
	v398 = m.ExcPending
	if v398 != 0 {
		goto L124
	} else {
		goto L125
	}
L123:
	;
	v406 = v394
	goto L92
L124:
	;
	m.ExcPending = 0
	m.G0 = v221
	F__ZSt9terminatev(m)
	mBase = m.M
	v404 = m.ExcPending
	if v404 != 0 {
		goto L21
	} else {
		goto L126
	}
L125:
	;
	goto L123
L126:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L127:
	;
	v415 = int32(161)
	goto L129
L128:
	;
	v415 = int32(0)
	goto L129
L129:
	;
	v418 = v415
	goto L42
}
func F__ZN7handler15read_range_nextEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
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
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 36, 4)))
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 366, 1))))
	if v6 == int32(1) {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
		v12 = F__ZN7handler18ha_index_next_sameEPhPKhj(m, l0, v5, v10, v11)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			return v12
		}
	} else {
		v17 = F__ZN7handler13ha_index_nextEPh(m, l0, v5)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			if v17 != 0 {
				v40 = v17
				return v40
			} else {
				v19 = int32(0)
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4)))
				if v20 == v19 {
					v40 = v19
					return v40
				} else {
					v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 372, 1))))
					if v23&int32(1) != 0 {
						v40 = v19
						return v40
					} else {
						v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4)))
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
						v29 = F__Z7key_cmpP16st_key_part_infoPKhj(m, v26, v27, v28)
						mBase = m.M
						v30 = m.ExcPending
						if v30 != 0 {
							return int32(0)
						} else {
							if v29 != 0 {
								v32 = v29
							} else {
								v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4)))
								v32 = v31
							}
							if v32 <= int32(0) {
								v40 = v19
								return v40
							} else {
								v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 360, 4)))
								m.T0[v36].(func(*base.Module, int32))(m, l0)
								mBase = m.M
								v38 = m.ExcPending
								if v38 != 0 {
									return int32(0)
								} else {
									v40 = int32(137)
									return v40
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN7handler16records_in_rangeEjPK12st_key_rangeS2_P13st_page_range(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int64 {
	return int64(10)
}
func F__ZN7handler19index_read_last_mapEPhPKhj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	v5 = int32(0)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 112, 4)))
	v13 = v10 + v8*int32(120)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 4)))
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1867, 1))))
	if v17&int32(8) != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 736, 4)))
	v53 = m.T0[v52].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, v50)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L12
	} else {
		goto L13
	}
L2:
	;
	goto L1
L3:
	;
	v20 = int32(24)
	goto L5
L4:
	;
	v20 = int32(16)
	goto L5
L5:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+v20)), 0, 4)))
	if v22 == int32(0) {
		v50 = v5
		goto L2
	} else {
		goto L6
	}
L6:
	;
	if l3 == int32(0) {
		v50 = v5
		goto L2
	} else {
		goto L7
	}
L7:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 72, 4)))
	v34 = v27 + int32(16)
	v36 = l3
	v37 = int32(0)
	goto L8
L8:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v39 = v38 + v37
	if base.Ui32(v27+v22*int32(28)) <= base.Ui32(v34+int32(12)) {
		v50 = v39
		goto L2
	} else {
		goto L10
	}
L9:
	;
	v50 = v39
	goto L2
L10:
	;
	v46 = int32(base.Ui32(v36) >> (uint(int32(1)) % 32))
	if v46 != 0 {
		v34 = v34 + int32(28)
		v36 = v46
		v37 = v39
		goto L8
	} else {
		goto L11
	}
L11:
	;
	goto L9
L12:
	;
	return int32(0)
L13:
	;
	return v53
}
func F__ZN7handler21multi_range_read_initEP15st_range_seq_ifPvjjP17st_handler_buffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16, v16__h uint64
	_, _ = v16, v16__h
	var v22 int32
	_ = v22
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32, int32, int32) int32)(m, l2, l3, l4)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4))) = v9
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
		v15 = int32(0)
		v16, v16__h = base.Simd_p_v128_load(m, l1, v15)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 365, 1))) = uint8(v15)
		v22 = int32(base.Ui32(l4)>>(uint(int32(3))%32)) & int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 1))) = uint8(v22)
		base.Simd_p_v128_store(m, l0, int32(264), v16, v16__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v14
		return v15
	}
}
func F__ZN7handler25ha_release_auto_incrementEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int64
	_ = v10
	var v14, v14__h uint64
	_, _ = v14, v14__h
	var v17 int64
	_ = v17
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v41 int64
	_ = v41
	var v46, v46__h uint64
	_, _ = v46, v46__h
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 708, 4)))
	m.T0[v5].(func(*base.Module, int32))(m, l0)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1128, 4))) = int32(0)
		v10 = int64(0)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 424, 8))) = v10
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1096, 8))) = v10
		v14, v14__h = 0x0, 0x0
		base.Simd_p_v128_store(m, l0, int32(1104), v14, v14__h)
		v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 8)))
		if v17 != v10 {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 8))) = int64(0)
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 10036, 4)))
			if v26 != 0 {
				v27 = v26
				for {
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 4)))
					if v27 == int32(0) {
					} else {
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v34 == int32(0) {
						} else {
							v38 = F_malloc_usable_size(m, v27)
							mBase = m.M
							v41 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v38))
						}
					}
					F_dlfree(m, v27)
					mBase = m.M
					if v30 != 0 {
						v27 = v30
						continue
					} else {
						break
					}
					break
				}
			} else {
			}
			v46, v46__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v23+int32(10036), int32(0), v46, v46__h)
		} else {
		}
		return
	}
}
func F__ZN7handler26commit_inplace_alter_tableEP5TABLEP18Alter_inplace_infob(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	v5 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4))) = v5
	return v5
}
func F__ZN7handler26register_query_cache_tableEP3THDPKcjPPFcS1_S3_jPyES4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(0)
	return int32(1)
}
func F__ZN7handler8ha_checkEP3THDP15st_ha_check_opt(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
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
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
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
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v156 int32
	_ = v156
	v9 = m.G0
	v11 = v9 - int32(544)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 420, 4)))
	if base.Ui32(int32(120304)) <= base.Ui32(v15) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v11 + int32(544)
	return v156
L2:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 716, 4)))
	v38 = m.T0[v37].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L8
	} else {
		goto L11
	}
L3:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))))
	if v18&int32(2) == int32(0) {
		goto L2
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v23 = F__ZN7handler20ha_check_for_upgradeEP15st_ha_check_opt(m, l0, l2)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v156 = int32(0)
	goto L1
L7:
	;
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))))
	if v29&int32(2) == int32(0) {
		goto L2
	} else {
		goto L10
	}
L8:
	;
	return int32(0)
L9:
	;
	switch v23 + int32(13) {
	case 0:
		goto L2
	default:
		v156 = v23
		goto L1
	case 13:
		goto L7
	}
L10:
	;
	v156 = int32(0)
	goto L1
L11:
	;
	if v38 != 0 {
		v156 = v38
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 644, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 648, 4)))
	if base.Ui32(v42) < base.Ui32(v43) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v50 = v42
	v52 = v40
	goto L16
L14:
	;
	v78 = v41
	v79 = v40
	goto L15
L15:
	;
	v80 = int32(0)
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4)))
	if v81 != l0 {
		v156 = v80
		goto L1
	} else {
		goto L25
	}
L16:
	;
	v53 = int32(-2)
	v54 = F__ZN5TABLE12hlindex_openEj(m, v52, v50)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L8
	} else {
		goto L18
	}
L17:
	;
	v78 = v69
	v79 = v68
	goto L15
L18:
	;
	if v54 != 0 {
		v156 = v53
		goto L1
	} else {
		goto L19
	}
L19:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v57 = F__ZN5TABLE12hlindex_lockEj(m, v56)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L8
	} else {
		goto L20
	}
L20:
	;
	if v57 != 0 {
		v156 = v53
		goto L1
	} else {
		goto L21
	}
L21:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 156, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 716, 4)))
	v64 = m.T0[v63].(func(*base.Module, int32, int32, int32) int32)(m, v61, l1, l2)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L8
	} else {
		goto L22
	}
L22:
	;
	if v64 != 0 {
		v156 = v64
		goto L1
	} else {
		goto L23
	}
L23:
	;
	v67 = v50 + int32(1)
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 648, 4)))
	if base.Ui32(v67) < base.Ui32(v70) {
		v50 = v67
		v52 = v68
		goto L16
	} else {
		goto L24
	}
L24:
	;
	goto L17
L25:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395732, 0, 4)))
	if v84 != 0 {
		v156 = v80
		goto L1
	} else {
		goto L26
	}
L26:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 420, 4)))
	if v85 == int32(120304) {
		v156 = v80
		goto L1
	} else {
		goto L27
	}
L27:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 734, 1))))
	if v88 != 0 {
		v156 = v80
		goto L1
	} else {
		goto L28
	}
L28:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 368, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(27399392)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = int32(0)
	v94 = int32(16)
	v95 = v11 + v94
	v98 = m.G0
	v100 = v98 - v94
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 12, 4))) = v11
	if v89 != 0 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v125 = int32(16)
	v129 = F_my_open(m, v11+v125, int32(335544320), v125)
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L8
	} else {
		goto L39
	}
L30:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 12, 4)))
	v103 = v95
	v104 = v89
	v105 = v102
	goto L33
L31:
	;
	v118 = v95
	goto L32
L32:
	;
	v123 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))) = uint8(v123)
	goto L29
L33:
	;
	v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v108)
	if v108 != 0 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	v118 = v103
	goto L32
L35:
	;
	v110 = int32(1)
	v103 = v103 + v110
	v104 = v104 + v110
	goto L33
L36:
	;
	goto L37
L37:
	;
	v115 = v105 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 12, 4))) = v115
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
	if v117 != 0 {
		v104 = v117
		v105 = v115
		goto L33
	} else {
		goto L38
	}
L38:
	;
	goto L34
L39:
	;
	if v129 < int32(0) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v156 = int32(1)
	goto L1
L41:
	;
	goto L42
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = int32(120304)
	v141 = F_my_pwrite(m, v129, v11+int32(12), int32(4), int64(51), int32(20))
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L8
	} else {
		goto L43
	}
L43:
	;
	if v141 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 420, 4))) = int32(120304)
	goto L46
L45:
	;
	goto L46
L46:
	;
	v149 = F_my_close(m, v129, int32(16))
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L8
	} else {
		goto L47
	}
L47:
	;
	v156 = base.B2i32(v141 != int32(0))
	goto L1
}
func F__ZN7handler8ha_resetEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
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
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int64
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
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
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	v2 = int32(0)
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 344, 4))) = v2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 340, 4))) = v4 + int32(216)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 336, 4))) = v4 + int32(192)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1064, 4))) = v2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 412, 4))) = v2
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1208, 2))) = uint16(v2)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 369, 2))) = uint16(v2)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 556, 4)))
	m.T0[v22].(func(*base.Module, int32))(m, l0)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		return int32(0)
	} else {
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 560, 4)))
		m.T0[v28].(func(*base.Module, int32))(m, l0)
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			return int32(0)
		} else {
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
			if l0 != v31 {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 32, 4)))
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 4)))
				F__ZN5TABLE16unlock_hlindexesEv(m, v35)
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return int32(0)
				} else {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 704, 4)))
					v41 = m.T0[v40].(func(*base.Module, int32, int32, int32) int32)(m, v31, v34, int32(2))
					mBase = m.M
					v42 = m.ExcPending
					if v42 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1212, 4))) = int32(2)
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 700, 4)))
						v47 = m.T0[v46].(func(*base.Module, int32) int64)(m, v31)
						mBase = m.M
						v48 = m.ExcPending
						if v48 != 0 {
							return int32(0)
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16, 8))) = v47
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 228, 4)))
							v53 = m.T0[v52].(func(*base.Module, int32) int32)(m, v50)
							mBase = m.M
							v54 = m.ExcPending
							if v54 != 0 {
								return int32(0)
							} else {
								v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
								if v55 != 0 {
									v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
									v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 16, 4)))
									m.T0[v57].(func(*base.Module, int32))(m, v55)
									mBase = m.M
									v59 = m.ExcPending
									if v59 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = l0
										v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 696, 4)))
										v65 = m.T0[v64].(func(*base.Module, int32) int32)(m, l0)
										mBase = m.M
										v66 = m.ExcPending
										if v66 != 0 {
											return int32(0)
										} else {
											return v65
										}
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = l0
									v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 696, 4)))
									v65 = m.T0[v64].(func(*base.Module, int32) int32)(m, l0)
									mBase = m.M
									v66 = m.ExcPending
									if v66 != 0 {
										return int32(0)
									} else {
										return v65
									}
								}
							}
						}
					}
				}
			} else {
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 696, 4)))
				v65 = m.T0[v64].(func(*base.Module, int32) int32)(m, l0)
				mBase = m.M
				v66 = m.ExcPending
				if v66 != 0 {
					return int32(0)
				} else {
					return v65
				}
			}
		}
	}
}
func F__ZN7handler8truncateEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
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
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 744, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		if v5 != 0 {
			v14 = v5
			return v14
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 752, 4)))
			v12 = m.T0[v11].(func(*base.Module, int32, int64) int32)(m, l0, int64(0))
			mBase = m.M
			v13 = m.ExcPending
			if v13 != 0 {
				return int32(0)
			} else {
				v14 = v12
				return v14
			}
		}
	}
}
func F__ZN7sys_var5checkEP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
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
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v111 int64
	_ = v111
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(640)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if v11 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v9 + int32(640)
	return v147
L2:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 556, 4)))
	if v27 == int32(5) {
		goto L12
	} else {
		goto L13
	}
L3:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4)))
	v14 = m.T0[v13].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	if v18 == int32(0) {
		v147 = v4
		goto L1
	} else {
		goto L9
	}
L6:
	;
	return int32(0)
L7:
	;
	if v14 != 0 {
		goto L2
	} else {
		goto L8
	}
L8:
	;
	goto L5
L9:
	;
	v21 = m.T0[v18].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L6
	} else {
		goto L10
	}
L10:
	;
	if v21 == int32(0) {
		v147 = v4
		goto L1
	} else {
		goto L11
	}
L11:
	;
	goto L2
L12:
	;
	v147 = int32(1)
	goto L1
L13:
	;
	goto L14
L14:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 536, 4))) = v32
	v34 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 552, 4))) = v34
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 544, 8))) = int64(343597383760)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 556, 2))) = uint16(v34)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 540, 4))) = v9 + int32(560)
	goto L15
L15:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if v43 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L16:
	;
	v129 = int32(1)
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 556, 1))))
	if v130 != v129 {
		v147 = v129
		goto L1
	} else {
		goto L40
	}
L17:
	;
	v110 = int32(m.ExcTag)
	v111 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v9
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 556, 1))))
	if v114 == int32(1) {
		goto L32
	} else {
		goto L33
	}
L18:
	;
	v86 = v9 + int32(12)
	v88 = int32(512)
	base.MemoryFill(m, v86, int32(0), v88)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 532, 4))) = v81
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 528, 4))) = v83
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 524, 4))) = v84
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = int32(16058220)
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v97 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v86, v88, v84, v83, v81)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L17
	} else {
		goto L30
	}
L19:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 544, 8))) = int64(7)
	v48 = int32(8728343)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 540, 4))) = v48
	v50 = int32(18519836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 536, 4))) = v50
	v81 = v50
	v83 = int32(7)
	v84 = v48
	goto L18
L20:
	;
	goto L21
L21:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 148, 4)))
	v59 = m.T0[v58].(func(*base.Module, int32, int32) int32)(m, v43, v9+int32(536))
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L17
	} else {
		goto L22
	}
L22:
	;
	if v59 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 8, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4)))
	v81 = v61
	v83 = v62
	v84 = v63
	goto L18
L24:
	;
	goto L25
L25:
	;
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 556, 1))))
	if v64 == int32(1) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v67 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 556, 1))) = uint8(v67)
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 540, 4)))
	F_my_free(m, v69)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L17
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 544, 8))) = int64(4)
	v74 = int32(8760815)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 540, 4))) = v74
	v76 = int32(18519836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 536, 4))) = v76
	v81 = v76
	v83 = int32(4)
	v84 = v74
	goto L18
L29:
	;
	goto L28
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v86
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v95
	F_my_error(m, int32(1231), int32(0), v9)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L17
	} else {
		goto L31
	}
L31:
	;
	goto L16
L32:
	;
	v117 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 556, 1))) = uint8(v117)
	goto L35
L33:
	;
	goto L34
L34:
	;
	{
		m.ExcTag = uint32(v110)
		m.ExcVals[0] = uint64(v111)
		m.ExcPending = 1
	}
	goto L6
L35:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 540, 4)))
	F_my_free(m, v119)
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	goto L34
L37:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L6
	} else {
		goto L39
	}
L38:
	;
	goto L36
L39:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L40:
	;
	v133 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 556, 1))) = uint8(v133)
	goto L41
L41:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 540, 4)))
	F_my_free(m, v135)
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	v147 = v129
	goto L1
L43:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L6
	} else {
		goto L45
	}
L44:
	;
	goto L42
L45:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
