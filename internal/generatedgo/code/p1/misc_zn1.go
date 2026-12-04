package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN10Copy_field3setEP5FieldS1_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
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
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 240, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return
	} else {
		if v9 == int32(6) {
			v13 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v13
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v13
			v105 = int32(2975)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v105
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = l1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = l2
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v20
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 156, 4)))
			v24 = m.T0[v23].(func(*base.Module, int32) int32)(m, l2)
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v24
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v27
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 156, 4)))
				v32 = m.T0[v31].(func(*base.Module, int32) int32)(m, v29)
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v32
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = int64(0)
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
					if v37 == int32(0) {
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 484, 4)))
						if v41 == int32(0) {
							v78 = int32(0)
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
							v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4)))
							if v80 == v78 {
								v90 = v78
							} else {
								v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v83
								v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 102, 1))))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v85
								v90 = int32(2982)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v90
							if l3 != 0 {
								v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
								if v93&int32(16) != 0 {
									v102 = int32(2983)
									v103 = v90
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v102
									if v103 != 0 {
									} else {
										v105 = v102
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v105
									}
									return
								} else {
									v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
									v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 24, 4)))
									v99 = m.T0[v98].(func(*base.Module, int32, int32) int32)(m, l2, l1)
									mBase = m.M
									v100 = m.ExcPending
									if v100 != 0 {
										return
									} else {
										v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
										v102 = v99
										v103 = v101
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v102
										if v103 != 0 {
										} else {
											v105 = v102
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v105
										}
										return
									}
								}
							} else {
								v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
								v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 24, 4)))
								v99 = m.T0[v98].(func(*base.Module, int32, int32) int32)(m, l2, l1)
								mBase = m.M
								v100 = m.ExcPending
								if v100 != 0 {
									return
								} else {
									v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
									v102 = v99
									v103 = v101
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v102
									if v103 != 0 {
									} else {
										v105 = v102
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v105
									}
									return
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v37
							v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 102, 1))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v45
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4)))
							if v48 != 0 {
								v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v49
								v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 102, 1))))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v51
								if v37 != 0 {
									v90 = int32(2976)
								} else {
									v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v54 + int32(506)
									v90 = int32(2977)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v90
								if l3 != 0 {
									v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
									if v93&int32(16) != 0 {
										v102 = int32(2983)
										v103 = v90
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v102
										if v103 != 0 {
										} else {
											v105 = v102
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v105
										}
										return
									} else {
										v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
										v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 24, 4)))
										v99 = m.T0[v98].(func(*base.Module, int32, int32) int32)(m, l2, l1)
										mBase = m.M
										v100 = m.ExcPending
										if v100 != 0 {
											return
										} else {
											v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
											v102 = v99
											v103 = v101
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v102
											if v103 != 0 {
											} else {
												v105 = v102
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v105
											}
											return
										}
									}
								} else {
									v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
									v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 24, 4)))
									v99 = m.T0[v98].(func(*base.Module, int32, int32) int32)(m, l2, l1)
									mBase = m.M
									v100 = m.ExcPending
									if v100 != 0 {
										return
									} else {
										v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
										v102 = v99
										v103 = v101
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v102
										if v103 != 0 {
										} else {
											v105 = v102
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v105
										}
										return
									}
								}
							} else {
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 240, 4)))
								v62 = m.T0[v61].(func(*base.Module, int32) int32)(m, v47)
								mBase = m.M
								v63 = m.ExcPending
								if v63 != 0 {
									return
								} else {
									if v62 == int32(7) {
										v90 = int32(2978)
									} else {
										v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
										v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 12, 4)))
										v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 128, 4)))
										if v67 == v69 {
											v90 = int32(2979)
										} else {
											v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											if v72 != 0 {
												v90 = int32(2980)
											} else {
												v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v73 + int32(506)
												v90 = int32(2981)
											}
										}
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v90
									if l3 != 0 {
										v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
										if v93&int32(16) != 0 {
											v102 = int32(2983)
											v103 = v90
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v102
											if v103 != 0 {
											} else {
												v105 = v102
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v105
											}
											return
										} else {
											v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
											v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 24, 4)))
											v99 = m.T0[v98].(func(*base.Module, int32, int32) int32)(m, l2, l1)
											mBase = m.M
											v100 = m.ExcPending
											if v100 != 0 {
												return
											} else {
												v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
												v102 = v99
												v103 = v101
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v102
												if v103 != 0 {
												} else {
													v105 = v102
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v105
												}
												return
											}
										}
									} else {
										v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
										v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 24, 4)))
										v99 = m.T0[v98].(func(*base.Module, int32, int32) int32)(m, l2, l1)
										mBase = m.M
										v100 = m.ExcPending
										if v100 != 0 {
											return
										} else {
											v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
											v102 = v99
											v103 = v101
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v102
											if v103 != 0 {
											} else {
												v105 = v102
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v105
											}
											return
										}
									}
								}
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v37
						v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 102, 1))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v45
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4)))
						if v48 != 0 {
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v49
							v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 102, 1))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v51
							if v37 != 0 {
								v90 = int32(2976)
							} else {
								v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v54 + int32(506)
								v90 = int32(2977)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v90
							if l3 != 0 {
								v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
								if v93&int32(16) != 0 {
									v102 = int32(2983)
									v103 = v90
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v102
									if v103 != 0 {
									} else {
										v105 = v102
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v105
									}
									return
								} else {
									v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
									v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 24, 4)))
									v99 = m.T0[v98].(func(*base.Module, int32, int32) int32)(m, l2, l1)
									mBase = m.M
									v100 = m.ExcPending
									if v100 != 0 {
										return
									} else {
										v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
										v102 = v99
										v103 = v101
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v102
										if v103 != 0 {
										} else {
											v105 = v102
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v105
										}
										return
									}
								}
							} else {
								v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
								v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 24, 4)))
								v99 = m.T0[v98].(func(*base.Module, int32, int32) int32)(m, l2, l1)
								mBase = m.M
								v100 = m.ExcPending
								if v100 != 0 {
									return
								} else {
									v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
									v102 = v99
									v103 = v101
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v102
									if v103 != 0 {
									} else {
										v105 = v102
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v105
									}
									return
								}
							}
						} else {
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 240, 4)))
							v62 = m.T0[v61].(func(*base.Module, int32) int32)(m, v47)
							mBase = m.M
							v63 = m.ExcPending
							if v63 != 0 {
								return
							} else {
								if v62 == int32(7) {
									v90 = int32(2978)
								} else {
									v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
									v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 12, 4)))
									v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 128, 4)))
									if v67 == v69 {
										v90 = int32(2979)
									} else {
										v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										if v72 != 0 {
											v90 = int32(2980)
										} else {
											v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v73 + int32(506)
											v90 = int32(2981)
										}
									}
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v90
								if l3 != 0 {
									v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
									if v93&int32(16) != 0 {
										v102 = int32(2983)
										v103 = v90
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v102
										if v103 != 0 {
										} else {
											v105 = v102
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v105
										}
										return
									} else {
										v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
										v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 24, 4)))
										v99 = m.T0[v98].(func(*base.Module, int32, int32) int32)(m, l2, l1)
										mBase = m.M
										v100 = m.ExcPending
										if v100 != 0 {
											return
										} else {
											v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
											v102 = v99
											v103 = v101
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v102
											if v103 != 0 {
											} else {
												v105 = v102
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v105
											}
											return
										}
									}
								} else {
									v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
									v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 24, 4)))
									v99 = m.T0[v98].(func(*base.Module, int32, int32) int32)(m, l2, l1)
									mBase = m.M
									v100 = m.ExcPending
									if v100 != 0 {
										return
									} else {
										v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
										v102 = v99
										v103 = v101
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v102
										if v103 != 0 {
										} else {
											v105 = v102
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v105
										}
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
func F__ZN10Tablespace12delete_filesEv(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int64
	_ = v61
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	v5 = m.G0
	v7 = v5 - int32(160)
	m.G0 = v7
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27550020, 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27550024, 0, 4)))
	if v10 != v12 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v18 = v10 + int32(4)
	goto L4
L2:
	;
	goto L3
L3:
	;
	m.G0 = v7 + int32(160)
	return
L4:
	;
	F__ZN8Datafile5closeEv(m, v18-int32(4))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	return
L7:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v27 = F__Z29os_file_delete_if_exists_funcPKcPb(m, v24, v7+int32(155))
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L6
	} else {
		goto L9
	}
L8:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27550024, 0, 4)))
	if v74 != v18+int32(204) {
		v18 = v18 + int32(208)
		goto L4
	} else {
		goto L21
	}
L9:
	;
	if v27 == int32(0) {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 155, 1))))
	if v31&int32(1) == int32(0) {
		goto L8
	} else {
		goto L11
	}
L11:
	;
	v37 = v7 + int32(12)
	base.MemoryFill(m, v37, int32(0), int32(140))
	v43 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v37)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L6
	} else {
		goto L12
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = int32(8913870)
	goto L13
L13:
	;
	v49 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v43, v7+int32(156))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	F__ZN2ib4infoD2Ev(m, v43)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L6
	} else {
		goto L20
	}
L15:
	;
	v60 = int32(m.ExcTag)
	v61 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v7
	F__ZN2ib4infoD2Ev(m, v43)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L6
	} else {
		goto L19
	}
L16:
	;
	v51 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v49, v18)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = int32(8913920)
	v57 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v51, v7+int32(156))
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L15
	} else {
		goto L18
	}
L18:
	;
	goto L14
L19:
	;
	{
		m.ExcTag = uint32(v60)
		m.ExcVals[0] = uint64(v61)
		m.ExcPending = 1
	}
	goto L6
L20:
	;
	goto L8
L21:
	;
	goto L5
}
func F__ZN10trx_rseg_t6reinitEj(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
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
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v57 int64
	_ = v57
	var v66 int64
	_ = v66
	var v74 int32
	_ = v74
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if v8 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8824017), int32(8594867), int32(333))
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L23
	} else {
		goto L25
	}
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = int32(0)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	if v14 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8869434), int32(8704795), int32(398))
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L23
	} else {
		goto L24
	}
L5:
	;
	v16 = l0 + int32(80)
	v18 = v14
	goto L8
L6:
	;
	goto L7
L7:
	;
	v66 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = v66
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v66
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = int32(1)
	v74 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(56), 4))), uint32(v74))
	return
L8:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v24 == int32(0) {
		goto L1
	} else {
		goto L10
	}
L9:
	;
	goto L7
L10:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 208, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v29 = v18 + v28
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
	if v30 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	if v36 != 0 {
		goto L15
	} else {
		goto L16
	}
L12:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+v28)), 0, 4))) = v32
	v36 = v32
	goto L11
L13:
	;
	goto L14
L14:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v34
	v36 = v34
	goto L11
L15:
	;
	v38 = v36 + v28
	goto L17
L16:
	;
	v38 = v16
	goto L17
L17:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4))) = v39
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 8))) = int64(0)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v43 - int32(1)
	if v18 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	if v27 != 0 {
		v18 = v27
		goto L8
	} else {
		goto L22
	}
L19:
	;
	F_dlfree(m, v18)
	mBase = m.M
	goto L18
L20:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v50 == int32(0) {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v54 = F_malloc_usable_size(m, v18)
	mBase = m.M
	v57 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v54))
	goto L19
L22:
	;
	goto L9
L23:
	;
	return
L24:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L25:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN11Column_stat17store_stat_fieldsEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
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
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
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
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int64
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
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
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int64
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int64
	_ = v104
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int64
	_ = v112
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
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v158 int64
	_ = v158
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v215 int32
	_ = v215
	v2 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(800)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4))) = v2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 2))) = uint16(v2)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 8))) = int64(3289944948736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v10 + int32(34)
	v29 = int32(3)
	goto L2
L1:
	;
	v202 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 1))))
	if v202 == int32(1) {
		goto L65
	} else {
		goto L66
	}
L2:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 116, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v29<<(uint(int32(2))%32))), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3236, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 120, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	if int32(base.Ui32(v40)>>(uint(v29)%32))&int32(1) != 0 {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4)))
	if v191 == int32(0) {
		goto L1
	} else {
		goto L64
	}
L4:
	;
	goto L3
L5:
	;
	v188 = v29 + int32(1)
	if v188 != int32(11) {
		v29 = v188
		goto L2
	} else {
		goto L63
	}
L6:
	;
	v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))))
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 102, 1))))
	v182 = v180 | v181
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))) = uint8(v182)
	goto L5
L7:
	;
	if v37 != 0 {
		v179 = v37
		goto L6
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	if v37 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	goto L5
L11:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))))
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 102, 1))))
	v48 = v44 & (v45 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))) = uint8(v48)
	goto L13
L12:
	;
	goto L13
L13:
	;
	goto L15
L14:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4)))
	if v176 == int32(0) {
		goto L5
	} else {
		goto L62
	}
L15:
	;
	switch v29 - int32(3) {
	case 0:
		goto L25
	case 1:
		goto L24
	case 2:
		goto L23
	case 3:
		goto L22
	case 4:
		goto L21
	case 5:
		goto L20
	case 6:
		goto L19
	case 7:
		goto L18
	default:
		goto L5
	}
L17:
	;
	v157 = int32(m.ExcTag)
	v158 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 1))))
	if v161 == int32(1) {
		goto L53
	} else {
		goto L54
	}
L18:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 32, 4)))
	if v146 == int32(0) {
		goto L4
	} else {
		goto L51
	}
L19:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 32, 4)))
	if v132 == int32(0) {
		goto L14
	} else {
		goto L48
	}
L20:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 32, 4)))
	if v120 != 0 {
		goto L43
	} else {
		goto L44
	}
L21:
	;
	v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 24, 8)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 68, 4)))
	v118 = m.T0[v117].(func(*base.Module, int32, float64) int32)(m, v36, base.F64_div(base.F64_convert_i64_u(v112), float64(100000)))
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L17
	} else {
		goto L42
	}
L22:
	;
	v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 8)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 68, 4)))
	v110 = m.T0[v109].(func(*base.Module, int32, float64) int32)(m, v36, base.F64_div(base.F64_convert_i64_u(v104), float64(100000)))
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L17
	} else {
		goto L41
	}
L23:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 68, 4)))
	v102 = m.T0[v101].(func(*base.Module, int32, float64) int32)(m, v36, base.F64_div(base.F64_convert_i32_u(v96), float64(100000)))
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L17
	} else {
		goto L40
	}
L24:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3236, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 240, 4)))
	v77 = m.T0[v76].(func(*base.Module, int32) int32)(m, v74)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L17
	} else {
		goto L33
	}
L25:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3236, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 240, 4)))
	v55 = m.T0[v54].(func(*base.Module, int32) int32)(m, v52)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L17
	} else {
		goto L26
	}
L26:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	if v55 == int32(16) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 116, 4)))
	v62 = m.T0[v61].(func(*base.Module, int32) int64)(m, v57)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L17
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 100, 4)))
	v72 = m.T0[v71].(func(*base.Module, int32, int32, int32) int32)(m, v57, v36, v10+int32(12))
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L17
	} else {
		goto L32
	}
L30:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 72, 4)))
	v67 = m.T0[v66].(func(*base.Module, int32, int64, int32) int32)(m, v36, v62, int32(1))
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L17
	} else {
		goto L31
	}
L31:
	;
	goto L5
L32:
	;
	goto L5
L33:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
	if v77 == int32(16) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 116, 4)))
	v84 = m.T0[v83].(func(*base.Module, int32) int64)(m, v79)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L17
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 100, 4)))
	v94 = m.T0[v93].(func(*base.Module, int32, int32, int32) int32)(m, v79, v36, v10+int32(12))
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L17
	} else {
		goto L39
	}
L37:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 72, 4)))
	v89 = m.T0[v88].(func(*base.Module, int32, int64, int32) int32)(m, v36, v84, int32(1))
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L17
	} else {
		goto L38
	}
L38:
	;
	goto L5
L39:
	;
	goto L5
L40:
	;
	goto L5
L41:
	;
	goto L5
L42:
	;
	goto L5
L43:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 40, 4)))
	v123 = m.T0[v122].(func(*base.Module, int32) int32)(m, v120)
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L17
	} else {
		goto L46
	}
L44:
	;
	v126 = int32(0)
	goto L45
L45:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 68, 4)))
	v130 = m.T0[v129].(func(*base.Module, int32, float64) int32)(m, v36, base.F64_convert_i32_u(v126))
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L17
	} else {
		goto L47
	}
L46:
	;
	v126 = v123
	goto L45
L47:
	;
	goto L5
L48:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 16, 4)))
	v137 = m.T0[v136].(func(*base.Module, int32) int32)(m, v132)
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L17
	} else {
		goto L49
	}
L49:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 68, 4)))
	v144 = m.T0[v143].(func(*base.Module, int32, float64) int32)(m, v36, base.F64_convert_i32_s(v137+int32(1)))
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L17
	} else {
		goto L50
	}
L50:
	;
	goto L5
L51:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 12, 4)))
	m.T0[v150].(func(*base.Module, int32, int32))(m, v146, v36)
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L17
	} else {
		goto L52
	}
L52:
	;
	goto L1
L53:
	;
	v164 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 1))) = uint8(v164)
	goto L56
L54:
	;
	goto L55
L55:
	;
	{
		m.ExcTag = uint32(v157)
		m.ExcVals[0] = uint64(v158)
		m.ExcPending = 1
	}
	goto L60
L56:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
	F_my_free(m, v166)
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	goto L55
L58:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	goto L57
L60:
	;
	return
L61:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L62:
	;
	v179 = v176
	goto L6
L63:
	;
	goto L1
L64:
	;
	v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 1))))
	v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 102, 1))))
	v196 = v194 | v195
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 1))) = uint8(v196)
	goto L1
L65:
	;
	v205 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 1))) = uint8(v205)
	goto L68
L66:
	;
	goto L67
L67:
	;
	m.G0 = v10 + int32(800)
	return
L68:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
	F_my_free(m, v207)
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	goto L67
L70:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L60
	} else {
		goto L72
	}
L71:
	;
	goto L69
L72:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN11FVectorNode4saveEP5TABLE(m *base.Module, l0 int32, l1 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h uint64
	_, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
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
	var v23 int64
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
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
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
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
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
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
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101, v101__h uint64
	_, _ = v101, v101__h
	var v110, v110__h uint64
	_, _ = v110, v110__h
	var v115, v115__h uint64
	_, _ = v115, v115__h
	var v118, v118__h uint64
	_, _ = v118, v118__h
	var v122, v122__h uint64
	_, _ = v122, v122__h
	var v126 int32
	_ = v126
	var v129, v129__h uint64
	_, _ = v129, v129__h
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v186 int32
	_ = v186
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v266 int32
	_ = v266
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v334 int32
	_ = v334
	v3 = int32(0)
	v15 = m.G0
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 424, 4)))
	if v17 != 0 {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 288, 4)))
		base.MemoryCopy(m, v18, v19, v17)
	} else {
	}
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v23 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 72, 4)))
	v27 = m.T0[v26].(func(*base.Module, int32, int64, int32) int32)(m, v22, v23, int32(0))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		return int32(0)
	} else {
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4)))
		v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
		if v34&int32(2) != 0 {
			if v33 == int32(0) {
			} else {
				v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
				v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 102, 1))))
				v41 = v39 | v40
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))) = uint8(v41)
			}
			v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
			v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4)))
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 460, 4)))
			v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
			v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 60, 4)))
			v77 = m.T0[v76].(func(*base.Module, int32, int32, int32) int32)(m, v65, v66+int32(8), v70<<(uint(int32(1))%32)+int32(4))
			mBase = m.M
			v78 = m.ExcPending
			if v78 != 0 {
				return int32(0)
			} else {
				v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 476, 4)))
				v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
				if base.Ui32(int32(4)) <= base.Ui32(v82) {
					v85 = int32(4)
					v89 = v82 + int32(1)
					v91 = v89 & int32(3)
					if v91 != 0 {
						v93 = v91
					} else {
						v93 = v85
					}
					v94 = v89 - v93
					v97 = v79 + v85
					v98 = v94
					v101, v101__h = 0x0, 0x0
					for {
						v110, v110__h, v115, v115__h, v118, v118__h, v122, v122__h = base.Simd_p_fx326(m, v97, v81, v101, v101__h, 0x100000001, 0x100000001)
						v126 = v98 - int32(4)
						if v126 != 0 {
							v97 = v97 + int32(32)
							v98 = v126
							v101, v101__h = v122, v122__h
							continue
						} else {
							break
						}
						break
					}
					v129, v129__h = base.Simd_p_fx96(m, v122, v122__h)
					__sv1, __sv1__h = base.Simd_p_fx97(m, v129, v129__h)
					v140 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
					v144 = v94
				} else {
					v140 = v3
					v144 = v3
				}
				v159 = v144<<(uint(int32(3))%32) + v79 + int32(4)
				v160 = v82 - v144 + int32(1)
				v162 = v140
				for {
					v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
					v173 = v162 + v171*v81
					v174 = int32(1)
					v175 = v173 + v174
					v179 = v160 - v174
					if v179 != 0 {
						v159 = v159 + int32(8)
						v160 = v179
						v162 = v175
						continue
					} else {
						break
					}
					break
				}
				if base.Ui32(v175) < base.Ui32(int32(4097)) {
					v186 = v15 - (v173+int32(16))&int32(-16)
					m.G0 = v186
					v194 = int32(0)
					v195 = v79
					v196 = v186
					v199 = v196
					v204 = v194
					v205 = v195
					for {
						v212 = v204 << (uint(int32(3)) % 32)
						v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205+v212)), 4, 4)))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 1))) = uint8(v214)
						v217 = v199 + int32(1)
						v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v219 = v218 + v212
						v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 4, 4)))
						if v220 != 0 {
							v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 476, 4)))
							v223 = int32(0)
							v227 = v217
							v228 = v222
							v229 = v223
							v234 = v223
							v235 = v219
							for {
								if v228 != 0 {
									v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 4)))
									v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239+v229)), 0, 4)))
									base.MemoryCopy(m, v227, v241+int32(14), v228)
								} else {
								}
								v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 476, 4)))
								v249 = v227 + v248
								v251 = v234 + int32(1)
								v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								v255 = v252 + v204<<(uint(int32(3))%32)
								v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 4, 4)))
								if base.Ui32(v251) < base.Ui32(v256) {
									v227 = v249
									v228 = v248
									v229 = v229 + int32(4)
									v234 = v251
									v235 = v255
									continue
								} else {
									break
								}
								break
							}
							v260 = v249
							v266 = v252
						} else {
							v260 = v217
							v266 = v218
						}
						v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
						if base.Ui32(v204) < base.Ui32(v272) {
							v199 = v260
							v204 = v204 + int32(1)
							v205 = v266
							continue
						} else {
							break
						}
						break
					}
					v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
					v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 12, 4)))
					v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 4)))
					v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 60, 4)))
					v280 = m.T0[v279].(func(*base.Module, int32, int32, int32) int32)(m, v277, v196, v175)
					mBase = m.M
					v281 = m.ExcPending
					if v281 != 0 {
						return int32(0)
					} else {
						v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
						if v283&int32(1) != 0 {
							v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
							v289 = F__ZN7handler10ha_rnd_posEPhS0_(m, v282, v286, l0+int32(14))
							mBase = m.M
							v290 = m.ExcPending
							if v290 != 0 {
								return int32(0)
							} else {
								if v289 != 0 {
									v328 = v289
									if base.Ui32(int32(4097)) <= base.Ui32(v175) {
										F_my_free(m, v196)
										mBase = m.M
										v334 = m.ExcPending
										if v334 != 0 {
											return int32(0)
										} else {
											m.G0 = v15
											return v328
										}
									} else {
										m.G0 = v15
										return v328
									}
								} else {
									v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
									v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
									v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
									v294 = F__ZN7handler13ha_update_rowEPKhS1_(m, v291, v292, v293)
									mBase = m.M
									v295 = m.ExcPending
									if v295 != 0 {
										return int32(0)
									} else {
										if v294 != int32(169) {
											v299 = v294
										} else {
											v299 = int32(0)
										}
										v328 = v299
										if base.Ui32(int32(4097)) <= base.Ui32(v175) {
											F_my_free(m, v196)
											mBase = m.M
											v334 = m.ExcPending
											if v334 != 0 {
												return int32(0)
											} else {
												m.G0 = v15
												return v328
											}
										} else {
											m.G0 = v15
											return v328
										}
									}
								}
							}
						} else {
							v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
							v301 = F__ZN7handler12ha_write_rowEPKh(m, v282, v300)
							mBase = m.M
							v302 = m.ExcPending
							if v302 != 0 {
								return int32(0)
							} else {
								v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
								v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 4)))
								v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 316, 4)))
								m.T0[v306].(func(*base.Module, int32, int32))(m, v303, v304)
								mBase = m.M
								v308 = m.ExcPending
								if v308 != 0 {
									return int32(0)
								} else {
									v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 476, 4)))
									if v310 != 0 {
										v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
										v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 124, 4)))
										base.MemoryCopy(m, l0+int32(14), v314, v310)
									} else {
									}
									v316 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
									v318 = v316 | int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))) = uint8(v318)
									v321 = v309 + int32(4)
									v322 = F___pthread_mutex_lock(m, v321)
									mBase = m.M
									v325 = F_my_hash_insert(m, v309+int32(352), l0)
									mBase = m.M
									v326 = m.ExcPending
									if v326 != 0 {
										return int32(0)
									} else {
										v327 = F___pthread_mutex_unlock(m, v321)
										mBase = m.M
										v328 = v301
										if base.Ui32(int32(4097)) <= base.Ui32(v175) {
											F_my_free(m, v196)
											mBase = m.M
											v334 = m.ExcPending
											if v334 != 0 {
												return int32(0)
											} else {
												m.G0 = v15
												return v328
											}
										} else {
											m.G0 = v15
											return v328
										}
									}
								}
							}
						}
					}
				} else {
					v191 = F_my_malloc(m, v175, int32(65552))
					mBase = m.M
					v192 = m.ExcPending
					if v192 != 0 {
						return int32(0)
					} else {
						v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v194 = int32(0)
						v195 = v193
						v196 = v191
						v199 = v196
						v204 = v194
						v205 = v195
						for {
							v212 = v204 << (uint(int32(3)) % 32)
							v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205+v212)), 4, 4)))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 1))) = uint8(v214)
							v217 = v199 + int32(1)
							v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v219 = v218 + v212
							v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 4, 4)))
							if v220 != 0 {
								v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 476, 4)))
								v223 = int32(0)
								v227 = v217
								v228 = v222
								v229 = v223
								v234 = v223
								v235 = v219
								for {
									if v228 != 0 {
										v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 4)))
										v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239+v229)), 0, 4)))
										base.MemoryCopy(m, v227, v241+int32(14), v228)
									} else {
									}
									v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 476, 4)))
									v249 = v227 + v248
									v251 = v234 + int32(1)
									v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									v255 = v252 + v204<<(uint(int32(3))%32)
									v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 4, 4)))
									if base.Ui32(v251) < base.Ui32(v256) {
										v227 = v249
										v228 = v248
										v229 = v229 + int32(4)
										v234 = v251
										v235 = v255
										continue
									} else {
										break
									}
									break
								}
								v260 = v249
								v266 = v252
							} else {
								v260 = v217
								v266 = v218
							}
							v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
							if base.Ui32(v204) < base.Ui32(v272) {
								v199 = v260
								v204 = v204 + int32(1)
								v205 = v266
								continue
							} else {
								break
							}
							break
						}
						v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
						v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 12, 4)))
						v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 4)))
						v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 60, 4)))
						v280 = m.T0[v279].(func(*base.Module, int32, int32, int32) int32)(m, v277, v196, v175)
						mBase = m.M
						v281 = m.ExcPending
						if v281 != 0 {
							return int32(0)
						} else {
							v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
							if v283&int32(1) != 0 {
								v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
								v289 = F__ZN7handler10ha_rnd_posEPhS0_(m, v282, v286, l0+int32(14))
								mBase = m.M
								v290 = m.ExcPending
								if v290 != 0 {
									return int32(0)
								} else {
									if v289 != 0 {
										v328 = v289
										if base.Ui32(int32(4097)) <= base.Ui32(v175) {
											F_my_free(m, v196)
											mBase = m.M
											v334 = m.ExcPending
											if v334 != 0 {
												return int32(0)
											} else {
												m.G0 = v15
												return v328
											}
										} else {
											m.G0 = v15
											return v328
										}
									} else {
										v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
										v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
										v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
										v294 = F__ZN7handler13ha_update_rowEPKhS1_(m, v291, v292, v293)
										mBase = m.M
										v295 = m.ExcPending
										if v295 != 0 {
											return int32(0)
										} else {
											if v294 != int32(169) {
												v299 = v294
											} else {
												v299 = int32(0)
											}
											v328 = v299
											if base.Ui32(int32(4097)) <= base.Ui32(v175) {
												F_my_free(m, v196)
												mBase = m.M
												v334 = m.ExcPending
												if v334 != 0 {
													return int32(0)
												} else {
													m.G0 = v15
													return v328
												}
											} else {
												m.G0 = v15
												return v328
											}
										}
									}
								}
							} else {
								v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
								v301 = F__ZN7handler12ha_write_rowEPKh(m, v282, v300)
								mBase = m.M
								v302 = m.ExcPending
								if v302 != 0 {
									return int32(0)
								} else {
									v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
									v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
									v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 4)))
									v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 316, 4)))
									m.T0[v306].(func(*base.Module, int32, int32))(m, v303, v304)
									mBase = m.M
									v308 = m.ExcPending
									if v308 != 0 {
										return int32(0)
									} else {
										v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 476, 4)))
										if v310 != 0 {
											v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
											v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 124, 4)))
											base.MemoryCopy(m, l0+int32(14), v314, v310)
										} else {
										}
										v316 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
										v318 = v316 | int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))) = uint8(v318)
										v321 = v309 + int32(4)
										v322 = F___pthread_mutex_lock(m, v321)
										mBase = m.M
										v325 = F_my_hash_insert(m, v309+int32(352), l0)
										mBase = m.M
										v326 = m.ExcPending
										if v326 != 0 {
											return int32(0)
										} else {
											v327 = F___pthread_mutex_unlock(m, v321)
											mBase = m.M
											v328 = v301
											if base.Ui32(int32(4097)) <= base.Ui32(v175) {
												F_my_free(m, v196)
												mBase = m.M
												v334 = m.ExcPending
												if v334 != 0 {
													return int32(0)
												} else {
													m.G0 = v15
													return v328
												}
											} else {
												m.G0 = v15
												return v328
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
			if v33 != 0 {
				v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
				v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 102, 1))))
				v47 = v43 & (v44 ^ int32(-1))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))) = uint8(v47)
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
				v51 = v50
			} else {
				v51 = v32
			}
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 476, 4)))
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 472, 4)))
			v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 60, 4)))
			v60 = m.T0[v59].(func(*base.Module, int32, int32, int32) int32)(m, v51, l0+v53+int32(14), v57)
			mBase = m.M
			v61 = m.ExcPending
			if v61 != 0 {
				return int32(0)
			} else {
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
				v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4)))
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 460, 4)))
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
				v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 60, 4)))
				v77 = m.T0[v76].(func(*base.Module, int32, int32, int32) int32)(m, v65, v66+int32(8), v70<<(uint(int32(1))%32)+int32(4))
				mBase = m.M
				v78 = m.ExcPending
				if v78 != 0 {
					return int32(0)
				} else {
					v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 476, 4)))
					v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
					if base.Ui32(int32(4)) <= base.Ui32(v82) {
						v85 = int32(4)
						v89 = v82 + int32(1)
						v91 = v89 & int32(3)
						if v91 != 0 {
							v93 = v91
						} else {
							v93 = v85
						}
						v94 = v89 - v93
						v97 = v79 + v85
						v98 = v94
						v101, v101__h = 0x0, 0x0
						for {
							v110, v110__h, v115, v115__h, v118, v118__h, v122, v122__h = base.Simd_p_fx326(m, v97, v81, v101, v101__h, 0x100000001, 0x100000001)
							v126 = v98 - int32(4)
							if v126 != 0 {
								v97 = v97 + int32(32)
								v98 = v126
								v101, v101__h = v122, v122__h
								continue
							} else {
								break
							}
							break
						}
						v129, v129__h = base.Simd_p_fx96(m, v122, v122__h)
						__sv2, __sv2__h = base.Simd_p_fx97(m, v129, v129__h)
						v140 = base.Simd_p_i32x4_extract_lane(__sv2, __sv2__h, int32(0))
						v144 = v94
					} else {
						v140 = v3
						v144 = v3
					}
					v159 = v144<<(uint(int32(3))%32) + v79 + int32(4)
					v160 = v82 - v144 + int32(1)
					v162 = v140
					for {
						v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
						v173 = v162 + v171*v81
						v174 = int32(1)
						v175 = v173 + v174
						v179 = v160 - v174
						if v179 != 0 {
							v159 = v159 + int32(8)
							v160 = v179
							v162 = v175
							continue
						} else {
							break
						}
						break
					}
					if base.Ui32(v175) < base.Ui32(int32(4097)) {
						v186 = v15 - (v173+int32(16))&int32(-16)
						m.G0 = v186
						v194 = int32(0)
						v195 = v79
						v196 = v186
						v199 = v196
						v204 = v194
						v205 = v195
						for {
							v212 = v204 << (uint(int32(3)) % 32)
							v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205+v212)), 4, 4)))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 1))) = uint8(v214)
							v217 = v199 + int32(1)
							v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v219 = v218 + v212
							v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 4, 4)))
							if v220 != 0 {
								v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 476, 4)))
								v223 = int32(0)
								v227 = v217
								v228 = v222
								v229 = v223
								v234 = v223
								v235 = v219
								for {
									if v228 != 0 {
										v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 4)))
										v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239+v229)), 0, 4)))
										base.MemoryCopy(m, v227, v241+int32(14), v228)
									} else {
									}
									v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 476, 4)))
									v249 = v227 + v248
									v251 = v234 + int32(1)
									v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									v255 = v252 + v204<<(uint(int32(3))%32)
									v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 4, 4)))
									if base.Ui32(v251) < base.Ui32(v256) {
										v227 = v249
										v228 = v248
										v229 = v229 + int32(4)
										v234 = v251
										v235 = v255
										continue
									} else {
										break
									}
									break
								}
								v260 = v249
								v266 = v252
							} else {
								v260 = v217
								v266 = v218
							}
							v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
							if base.Ui32(v204) < base.Ui32(v272) {
								v199 = v260
								v204 = v204 + int32(1)
								v205 = v266
								continue
							} else {
								break
							}
							break
						}
						v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
						v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 12, 4)))
						v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 4)))
						v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 60, 4)))
						v280 = m.T0[v279].(func(*base.Module, int32, int32, int32) int32)(m, v277, v196, v175)
						mBase = m.M
						v281 = m.ExcPending
						if v281 != 0 {
							return int32(0)
						} else {
							v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
							if v283&int32(1) != 0 {
								v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
								v289 = F__ZN7handler10ha_rnd_posEPhS0_(m, v282, v286, l0+int32(14))
								mBase = m.M
								v290 = m.ExcPending
								if v290 != 0 {
									return int32(0)
								} else {
									if v289 != 0 {
										v328 = v289
										if base.Ui32(int32(4097)) <= base.Ui32(v175) {
											F_my_free(m, v196)
											mBase = m.M
											v334 = m.ExcPending
											if v334 != 0 {
												return int32(0)
											} else {
												m.G0 = v15
												return v328
											}
										} else {
											m.G0 = v15
											return v328
										}
									} else {
										v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
										v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
										v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
										v294 = F__ZN7handler13ha_update_rowEPKhS1_(m, v291, v292, v293)
										mBase = m.M
										v295 = m.ExcPending
										if v295 != 0 {
											return int32(0)
										} else {
											if v294 != int32(169) {
												v299 = v294
											} else {
												v299 = int32(0)
											}
											v328 = v299
											if base.Ui32(int32(4097)) <= base.Ui32(v175) {
												F_my_free(m, v196)
												mBase = m.M
												v334 = m.ExcPending
												if v334 != 0 {
													return int32(0)
												} else {
													m.G0 = v15
													return v328
												}
											} else {
												m.G0 = v15
												return v328
											}
										}
									}
								}
							} else {
								v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
								v301 = F__ZN7handler12ha_write_rowEPKh(m, v282, v300)
								mBase = m.M
								v302 = m.ExcPending
								if v302 != 0 {
									return int32(0)
								} else {
									v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
									v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
									v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 4)))
									v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 316, 4)))
									m.T0[v306].(func(*base.Module, int32, int32))(m, v303, v304)
									mBase = m.M
									v308 = m.ExcPending
									if v308 != 0 {
										return int32(0)
									} else {
										v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 476, 4)))
										if v310 != 0 {
											v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
											v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 124, 4)))
											base.MemoryCopy(m, l0+int32(14), v314, v310)
										} else {
										}
										v316 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
										v318 = v316 | int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))) = uint8(v318)
										v321 = v309 + int32(4)
										v322 = F___pthread_mutex_lock(m, v321)
										mBase = m.M
										v325 = F_my_hash_insert(m, v309+int32(352), l0)
										mBase = m.M
										v326 = m.ExcPending
										if v326 != 0 {
											return int32(0)
										} else {
											v327 = F___pthread_mutex_unlock(m, v321)
											mBase = m.M
											v328 = v301
											if base.Ui32(int32(4097)) <= base.Ui32(v175) {
												F_my_free(m, v196)
												mBase = m.M
												v334 = m.ExcPending
												if v334 != 0 {
													return int32(0)
												} else {
													m.G0 = v15
													return v328
												}
											} else {
												m.G0 = v15
												return v328
											}
										}
									}
								}
							}
						}
					} else {
						v191 = F_my_malloc(m, v175, int32(65552))
						mBase = m.M
						v192 = m.ExcPending
						if v192 != 0 {
							return int32(0)
						} else {
							v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v194 = int32(0)
							v195 = v193
							v196 = v191
							v199 = v196
							v204 = v194
							v205 = v195
							for {
								v212 = v204 << (uint(int32(3)) % 32)
								v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205+v212)), 4, 4)))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 1))) = uint8(v214)
								v217 = v199 + int32(1)
								v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								v219 = v218 + v212
								v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 4, 4)))
								if v220 != 0 {
									v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 476, 4)))
									v223 = int32(0)
									v227 = v217
									v228 = v222
									v229 = v223
									v234 = v223
									v235 = v219
									for {
										if v228 != 0 {
											v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 4)))
											v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239+v229)), 0, 4)))
											base.MemoryCopy(m, v227, v241+int32(14), v228)
										} else {
										}
										v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 476, 4)))
										v249 = v227 + v248
										v251 = v234 + int32(1)
										v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										v255 = v252 + v204<<(uint(int32(3))%32)
										v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 4, 4)))
										if base.Ui32(v251) < base.Ui32(v256) {
											v227 = v249
											v228 = v248
											v229 = v229 + int32(4)
											v234 = v251
											v235 = v255
											continue
										} else {
											break
										}
										break
									}
									v260 = v249
									v266 = v252
								} else {
									v260 = v217
									v266 = v218
								}
								v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
								if base.Ui32(v204) < base.Ui32(v272) {
									v199 = v260
									v204 = v204 + int32(1)
									v205 = v266
									continue
								} else {
									break
								}
								break
							}
							v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
							v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 12, 4)))
							v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 4)))
							v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 60, 4)))
							v280 = m.T0[v279].(func(*base.Module, int32, int32, int32) int32)(m, v277, v196, v175)
							mBase = m.M
							v281 = m.ExcPending
							if v281 != 0 {
								return int32(0)
							} else {
								v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
								if v283&int32(1) != 0 {
									v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
									v289 = F__ZN7handler10ha_rnd_posEPhS0_(m, v282, v286, l0+int32(14))
									mBase = m.M
									v290 = m.ExcPending
									if v290 != 0 {
										return int32(0)
									} else {
										if v289 != 0 {
											v328 = v289
											if base.Ui32(int32(4097)) <= base.Ui32(v175) {
												F_my_free(m, v196)
												mBase = m.M
												v334 = m.ExcPending
												if v334 != 0 {
													return int32(0)
												} else {
													m.G0 = v15
													return v328
												}
											} else {
												m.G0 = v15
												return v328
											}
										} else {
											v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
											v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
											v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
											v294 = F__ZN7handler13ha_update_rowEPKhS1_(m, v291, v292, v293)
											mBase = m.M
											v295 = m.ExcPending
											if v295 != 0 {
												return int32(0)
											} else {
												if v294 != int32(169) {
													v299 = v294
												} else {
													v299 = int32(0)
												}
												v328 = v299
												if base.Ui32(int32(4097)) <= base.Ui32(v175) {
													F_my_free(m, v196)
													mBase = m.M
													v334 = m.ExcPending
													if v334 != 0 {
														return int32(0)
													} else {
														m.G0 = v15
														return v328
													}
												} else {
													m.G0 = v15
													return v328
												}
											}
										}
									}
								} else {
									v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
									v301 = F__ZN7handler12ha_write_rowEPKh(m, v282, v300)
									mBase = m.M
									v302 = m.ExcPending
									if v302 != 0 {
										return int32(0)
									} else {
										v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
										v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
										v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 4)))
										v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 316, 4)))
										m.T0[v306].(func(*base.Module, int32, int32))(m, v303, v304)
										mBase = m.M
										v308 = m.ExcPending
										if v308 != 0 {
											return int32(0)
										} else {
											v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 476, 4)))
											if v310 != 0 {
												v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
												v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 124, 4)))
												base.MemoryCopy(m, l0+int32(14), v314, v310)
											} else {
											}
											v316 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
											v318 = v316 | int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))) = uint8(v318)
											v321 = v309 + int32(4)
											v322 = F___pthread_mutex_lock(m, v321)
											mBase = m.M
											v325 = F_my_hash_insert(m, v309+int32(352), l0)
											mBase = m.M
											v326 = m.ExcPending
											if v326 != 0 {
												return int32(0)
											} else {
												v327 = F___pthread_mutex_unlock(m, v321)
												mBase = m.M
												v328 = v301
												if base.Ui32(int32(4097)) <= base.Ui32(v175) {
													F_my_free(m, v196)
													mBase = m.M
													v334 = m.ExcPending
													if v334 != 0 {
														return int32(0)
													} else {
														m.G0 = v15
														return v328
													}
												} else {
													m.G0 = v15
													return v328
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
func F__ZN11GeomTypeStrC2ERK12Type_handlerRK20Type_geom_attributes(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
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
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int64
	_ = v115
	var v118 int64
	_ = v118
	var v120 int32
	_ = v120
	var v126 int64
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v158 int64
	_ = v158
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	v4 = int32(0)
	v8 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v4
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 2))) = uint16(v4)
	v13 = int32(96)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 18, 1))) = uint8(v13)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = int64(274877906945)
	v18 = l0 + int32(18)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v20 == int32(0) {
		v49 = int32(1)
		v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if base.Ui32(v49) < base.Ui32(v52) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v49 + int32(1)
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v59 = int32(32)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v49)), 0, 1))) = uint8(v59)
			v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v91 = v89 + int32(14)
			v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			if base.Ui32(v92) <= base.Ui32(v91) {
				v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				if base.Ui32(v94) <= base.Ui32(int32(4095)) {
					v100 = v94<<(uint(int32(1))%32) + int32(128)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v100
					v102 = v100
				} else {
					v102 = v94
				}
				v104 = F__ZN13Binary_string11realloc_rawEm(m, l0, v102+v91)
				mBase = m.M
				v105 = m.ExcPending
				if v105 != 0 {
					v157 = int32(m.ExcTag)
					v158 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					F__ZN13Binary_stringD2Ev(m, l0)
					mBase = m.M
					v164 = m.ExcPending
					if v164 != 0 {
					} else {
						{
							m.ExcTag = uint32(v157)
							m.ExcVals[0] = uint64(v158)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					if v104 != 0 {
					} else {
						v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v109 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v91)), 0, 1))) = uint8(v109)
						v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v113 = v111 + v112
						v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8802188, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 6, 8))) = v115
						v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8802182, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 8))) = v118
						v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v120 + int32(14)
					}
					v126 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))))
					v127 = F__ZN13Binary_string16append_ulonglongEy(m, l0, v126)
					mBase = m.M
					v128 = m.ExcPending
					if v128 != 0 {
						v157 = int32(m.ExcTag)
						v158 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						F__ZN13Binary_stringD2Ev(m, l0)
						mBase = m.M
						v164 = m.ExcPending
						if v164 != 0 {
						} else {
							{
								m.ExcTag = uint32(v157)
								m.ExcVals[0] = uint64(v158)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						if base.Ui32(v129) < base.Ui32(v130) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v129 + int32(1)
							v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v137 = int32(96)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+v129)), 0, 1))) = uint8(v137)
							v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v183 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+v181)), 0, 1))) = uint8(v183)
							return l0
						} else {
							v140 = v129 + int32(1)
							v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							if base.Ui32(v141) <= base.Ui32(int32(4095)) {
								v147 = v141<<(uint(int32(1))%32) + int32(128)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v147
								v149 = v147
							} else {
								v149 = v141
							}
							v151 = F__ZN13Binary_string11realloc_rawEm(m, l0, v140+v149)
							mBase = m.M
							v152 = m.ExcPending
							if v152 != 0 {
								v157 = int32(m.ExcTag)
								v158 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v8
								F__ZN13Binary_stringD2Ev(m, l0)
								mBase = m.M
								v164 = m.ExcPending
								if v164 != 0 {
								} else {
									{
										m.ExcTag = uint32(v157)
										m.ExcVals[0] = uint64(v158)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								if v151 != 0 {
								} else {
									v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v168 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+v140)), 0, 1))) = uint8(v168)
									v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v170 + int32(1)
									v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v176 = int32(96)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+v174)), 0, 1))) = uint8(v176)
								}
								v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v183 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+v181)), 0, 1))) = uint8(v183)
								return l0
							}
						}
					}
				}
			} else {
				v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v109 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v91)), 0, 1))) = uint8(v109)
				v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v113 = v111 + v112
				v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8802188, 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 6, 8))) = v115
				v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8802182, 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 8))) = v118
				v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v120 + int32(14)
				v126 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))))
				v127 = F__ZN13Binary_string16append_ulonglongEy(m, l0, v126)
				mBase = m.M
				v128 = m.ExcPending
				if v128 != 0 {
					v157 = int32(m.ExcTag)
					v158 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					F__ZN13Binary_stringD2Ev(m, l0)
					mBase = m.M
					v164 = m.ExcPending
					if v164 != 0 {
					} else {
						{
							m.ExcTag = uint32(v157)
							m.ExcVals[0] = uint64(v158)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					if base.Ui32(v129) < base.Ui32(v130) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v129 + int32(1)
						v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v137 = int32(96)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+v129)), 0, 1))) = uint8(v137)
						v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v183 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+v181)), 0, 1))) = uint8(v183)
						return l0
					} else {
						v140 = v129 + int32(1)
						v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						if base.Ui32(v141) <= base.Ui32(int32(4095)) {
							v147 = v141<<(uint(int32(1))%32) + int32(128)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v147
							v149 = v147
						} else {
							v149 = v141
						}
						v151 = F__ZN13Binary_string11realloc_rawEm(m, l0, v140+v149)
						mBase = m.M
						v152 = m.ExcPending
						if v152 != 0 {
							v157 = int32(m.ExcTag)
							v158 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v8
							F__ZN13Binary_stringD2Ev(m, l0)
							mBase = m.M
							v164 = m.ExcPending
							if v164 != 0 {
							} else {
								{
									m.ExcTag = uint32(v157)
									m.ExcVals[0] = uint64(v158)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							if v151 != 0 {
							} else {
								v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v168 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+v140)), 0, 1))) = uint8(v168)
								v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v170 + int32(1)
								v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v176 = int32(96)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+v174)), 0, 1))) = uint8(v176)
							}
							v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v183 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+v181)), 0, 1))) = uint8(v183)
							return l0
						}
					}
				}
			}
		} else {
			v62 = v49 + int32(1)
			v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			if base.Ui32(v63) <= base.Ui32(int32(4095)) {
				v69 = v63<<(uint(int32(1))%32) + int32(128)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v69
				v71 = v69
			} else {
				v71 = v63
			}
			v73 = F__ZN13Binary_string11realloc_rawEm(m, l0, v62+v71)
			mBase = m.M
			v74 = m.ExcPending
			if v74 != 0 {
				v157 = int32(m.ExcTag)
				v158 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				F__ZN13Binary_stringD2Ev(m, l0)
				mBase = m.M
				v164 = m.ExcPending
				if v164 != 0 {
				} else {
					{
						m.ExcTag = uint32(v157)
						m.ExcVals[0] = uint64(v158)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				if v73 != 0 {
				} else {
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v77 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75+v62)), 0, 1))) = uint8(v77)
					v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v79 + int32(1)
					v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v85 = int32(32)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+v83)), 0, 1))) = uint8(v85)
				}
				v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v91 = v89 + int32(14)
				v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if base.Ui32(v92) <= base.Ui32(v91) {
					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					if base.Ui32(v94) <= base.Ui32(int32(4095)) {
						v100 = v94<<(uint(int32(1))%32) + int32(128)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v100
						v102 = v100
					} else {
						v102 = v94
					}
					v104 = F__ZN13Binary_string11realloc_rawEm(m, l0, v102+v91)
					mBase = m.M
					v105 = m.ExcPending
					if v105 != 0 {
						v157 = int32(m.ExcTag)
						v158 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						F__ZN13Binary_stringD2Ev(m, l0)
						mBase = m.M
						v164 = m.ExcPending
						if v164 != 0 {
						} else {
							{
								m.ExcTag = uint32(v157)
								m.ExcVals[0] = uint64(v158)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						if v104 != 0 {
						} else {
							v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v109 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v91)), 0, 1))) = uint8(v109)
							v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v113 = v111 + v112
							v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8802188, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 6, 8))) = v115
							v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8802182, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 8))) = v118
							v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v120 + int32(14)
						}
						v126 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))))
						v127 = F__ZN13Binary_string16append_ulonglongEy(m, l0, v126)
						mBase = m.M
						v128 = m.ExcPending
						if v128 != 0 {
							v157 = int32(m.ExcTag)
							v158 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v8
							F__ZN13Binary_stringD2Ev(m, l0)
							mBase = m.M
							v164 = m.ExcPending
							if v164 != 0 {
							} else {
								{
									m.ExcTag = uint32(v157)
									m.ExcVals[0] = uint64(v158)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							if base.Ui32(v129) < base.Ui32(v130) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v129 + int32(1)
								v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v137 = int32(96)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+v129)), 0, 1))) = uint8(v137)
								v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v183 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+v181)), 0, 1))) = uint8(v183)
								return l0
							} else {
								v140 = v129 + int32(1)
								v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
								if base.Ui32(v141) <= base.Ui32(int32(4095)) {
									v147 = v141<<(uint(int32(1))%32) + int32(128)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v147
									v149 = v147
								} else {
									v149 = v141
								}
								v151 = F__ZN13Binary_string11realloc_rawEm(m, l0, v140+v149)
								mBase = m.M
								v152 = m.ExcPending
								if v152 != 0 {
									v157 = int32(m.ExcTag)
									v158 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v8
									F__ZN13Binary_stringD2Ev(m, l0)
									mBase = m.M
									v164 = m.ExcPending
									if v164 != 0 {
									} else {
										{
											m.ExcTag = uint32(v157)
											m.ExcVals[0] = uint64(v158)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									if v151 != 0 {
									} else {
										v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v168 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+v140)), 0, 1))) = uint8(v168)
										v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v170 + int32(1)
										v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v176 = int32(96)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+v174)), 0, 1))) = uint8(v176)
									}
									v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									v183 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+v181)), 0, 1))) = uint8(v183)
									return l0
								}
							}
						}
					}
				} else {
					v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v109 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v91)), 0, 1))) = uint8(v109)
					v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v113 = v111 + v112
					v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8802188, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 6, 8))) = v115
					v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8802182, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 8))) = v118
					v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v120 + int32(14)
					v126 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))))
					v127 = F__ZN13Binary_string16append_ulonglongEy(m, l0, v126)
					mBase = m.M
					v128 = m.ExcPending
					if v128 != 0 {
						v157 = int32(m.ExcTag)
						v158 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						F__ZN13Binary_stringD2Ev(m, l0)
						mBase = m.M
						v164 = m.ExcPending
						if v164 != 0 {
						} else {
							{
								m.ExcTag = uint32(v157)
								m.ExcVals[0] = uint64(v158)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						if base.Ui32(v129) < base.Ui32(v130) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v129 + int32(1)
							v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v137 = int32(96)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+v129)), 0, 1))) = uint8(v137)
							v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v183 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+v181)), 0, 1))) = uint8(v183)
							return l0
						} else {
							v140 = v129 + int32(1)
							v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							if base.Ui32(v141) <= base.Ui32(int32(4095)) {
								v147 = v141<<(uint(int32(1))%32) + int32(128)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v147
								v149 = v147
							} else {
								v149 = v141
							}
							v151 = F__ZN13Binary_string11realloc_rawEm(m, l0, v140+v149)
							mBase = m.M
							v152 = m.ExcPending
							if v152 != 0 {
								v157 = int32(m.ExcTag)
								v158 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v8
								F__ZN13Binary_stringD2Ev(m, l0)
								mBase = m.M
								v164 = m.ExcPending
								if v164 != 0 {
								} else {
									{
										m.ExcTag = uint32(v157)
										m.ExcVals[0] = uint64(v158)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								if v151 != 0 {
								} else {
									v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v168 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+v140)), 0, 1))) = uint8(v168)
									v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v170 + int32(1)
									v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v176 = int32(96)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+v174)), 0, 1))) = uint8(v176)
								}
								v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v183 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+v181)), 0, 1))) = uint8(v183)
								return l0
							}
						}
					}
				}
			}
		}
	} else {
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v26 = v20 + int32(1)
		if base.Ui32(int32(64)) <= base.Ui32(v26) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(128)
			v33 = F__ZN13Binary_string11realloc_rawEm(m, l0, v20+int32(129))
			mBase = m.M
			v34 = m.ExcPending
			if v34 != 0 {
				v157 = int32(m.ExcTag)
				v158 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				F__ZN13Binary_stringD2Ev(m, l0)
				mBase = m.M
				v164 = m.ExcPending
				if v164 != 0 {
				} else {
					{
						m.ExcTag = uint32(v157)
						m.ExcVals[0] = uint64(v158)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				if v33 != 0 {
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v49 = v35
				} else {
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v37 = v36
					v39 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v37)), 0, 1))) = uint8(v39)
					if v20 != 0 {
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						base.MemoryCopy(m, v41+v42, v24, v20)
					} else {
					}
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v46 = v45 + v20
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v46
					v49 = v46
				}
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if base.Ui32(v49) < base.Ui32(v52) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v49 + int32(1)
					v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v59 = int32(32)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v49)), 0, 1))) = uint8(v59)
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v91 = v89 + int32(14)
					v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					if base.Ui32(v92) <= base.Ui32(v91) {
						v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						if base.Ui32(v94) <= base.Ui32(int32(4095)) {
							v100 = v94<<(uint(int32(1))%32) + int32(128)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v100
							v102 = v100
						} else {
							v102 = v94
						}
						v104 = F__ZN13Binary_string11realloc_rawEm(m, l0, v102+v91)
						mBase = m.M
						v105 = m.ExcPending
						if v105 != 0 {
							v157 = int32(m.ExcTag)
							v158 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v8
							F__ZN13Binary_stringD2Ev(m, l0)
							mBase = m.M
							v164 = m.ExcPending
							if v164 != 0 {
							} else {
								{
									m.ExcTag = uint32(v157)
									m.ExcVals[0] = uint64(v158)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							if v104 != 0 {
							} else {
								v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v109 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v91)), 0, 1))) = uint8(v109)
								v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v113 = v111 + v112
								v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8802188, 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 6, 8))) = v115
								v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8802182, 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 8))) = v118
								v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v120 + int32(14)
							}
							v126 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))))
							v127 = F__ZN13Binary_string16append_ulonglongEy(m, l0, v126)
							mBase = m.M
							v128 = m.ExcPending
							if v128 != 0 {
								v157 = int32(m.ExcTag)
								v158 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v8
								F__ZN13Binary_stringD2Ev(m, l0)
								mBase = m.M
								v164 = m.ExcPending
								if v164 != 0 {
								} else {
									{
										m.ExcTag = uint32(v157)
										m.ExcVals[0] = uint64(v158)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								if base.Ui32(v129) < base.Ui32(v130) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v129 + int32(1)
									v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v137 = int32(96)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+v129)), 0, 1))) = uint8(v137)
									v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									v183 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+v181)), 0, 1))) = uint8(v183)
									return l0
								} else {
									v140 = v129 + int32(1)
									v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
									if base.Ui32(v141) <= base.Ui32(int32(4095)) {
										v147 = v141<<(uint(int32(1))%32) + int32(128)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v147
										v149 = v147
									} else {
										v149 = v141
									}
									v151 = F__ZN13Binary_string11realloc_rawEm(m, l0, v140+v149)
									mBase = m.M
									v152 = m.ExcPending
									if v152 != 0 {
										v157 = int32(m.ExcTag)
										v158 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v8
										F__ZN13Binary_stringD2Ev(m, l0)
										mBase = m.M
										v164 = m.ExcPending
										if v164 != 0 {
										} else {
											{
												m.ExcTag = uint32(v157)
												m.ExcVals[0] = uint64(v158)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										if v151 != 0 {
										} else {
											v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v168 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+v140)), 0, 1))) = uint8(v168)
											v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v170 + int32(1)
											v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v176 = int32(96)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+v174)), 0, 1))) = uint8(v176)
										}
										v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v183 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+v181)), 0, 1))) = uint8(v183)
										return l0
									}
								}
							}
						}
					} else {
						v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v109 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v91)), 0, 1))) = uint8(v109)
						v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v113 = v111 + v112
						v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8802188, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 6, 8))) = v115
						v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8802182, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 8))) = v118
						v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v120 + int32(14)
						v126 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))))
						v127 = F__ZN13Binary_string16append_ulonglongEy(m, l0, v126)
						mBase = m.M
						v128 = m.ExcPending
						if v128 != 0 {
							v157 = int32(m.ExcTag)
							v158 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v8
							F__ZN13Binary_stringD2Ev(m, l0)
							mBase = m.M
							v164 = m.ExcPending
							if v164 != 0 {
							} else {
								{
									m.ExcTag = uint32(v157)
									m.ExcVals[0] = uint64(v158)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							if base.Ui32(v129) < base.Ui32(v130) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v129 + int32(1)
								v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v137 = int32(96)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+v129)), 0, 1))) = uint8(v137)
								v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v183 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+v181)), 0, 1))) = uint8(v183)
								return l0
							} else {
								v140 = v129 + int32(1)
								v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
								if base.Ui32(v141) <= base.Ui32(int32(4095)) {
									v147 = v141<<(uint(int32(1))%32) + int32(128)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v147
									v149 = v147
								} else {
									v149 = v141
								}
								v151 = F__ZN13Binary_string11realloc_rawEm(m, l0, v140+v149)
								mBase = m.M
								v152 = m.ExcPending
								if v152 != 0 {
									v157 = int32(m.ExcTag)
									v158 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v8
									F__ZN13Binary_stringD2Ev(m, l0)
									mBase = m.M
									v164 = m.ExcPending
									if v164 != 0 {
									} else {
										{
											m.ExcTag = uint32(v157)
											m.ExcVals[0] = uint64(v158)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									if v151 != 0 {
									} else {
										v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v168 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+v140)), 0, 1))) = uint8(v168)
										v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v170 + int32(1)
										v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v176 = int32(96)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+v174)), 0, 1))) = uint8(v176)
									}
									v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									v183 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+v181)), 0, 1))) = uint8(v183)
									return l0
								}
							}
						}
					}
				} else {
					v62 = v49 + int32(1)
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					if base.Ui32(v63) <= base.Ui32(int32(4095)) {
						v69 = v63<<(uint(int32(1))%32) + int32(128)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v69
						v71 = v69
					} else {
						v71 = v63
					}
					v73 = F__ZN13Binary_string11realloc_rawEm(m, l0, v62+v71)
					mBase = m.M
					v74 = m.ExcPending
					if v74 != 0 {
						v157 = int32(m.ExcTag)
						v158 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						F__ZN13Binary_stringD2Ev(m, l0)
						mBase = m.M
						v164 = m.ExcPending
						if v164 != 0 {
						} else {
							{
								m.ExcTag = uint32(v157)
								m.ExcVals[0] = uint64(v158)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						if v73 != 0 {
						} else {
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v77 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75+v62)), 0, 1))) = uint8(v77)
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v79 + int32(1)
							v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v85 = int32(32)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+v83)), 0, 1))) = uint8(v85)
						}
						v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v91 = v89 + int32(14)
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						if base.Ui32(v92) <= base.Ui32(v91) {
							v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							if base.Ui32(v94) <= base.Ui32(int32(4095)) {
								v100 = v94<<(uint(int32(1))%32) + int32(128)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v100
								v102 = v100
							} else {
								v102 = v94
							}
							v104 = F__ZN13Binary_string11realloc_rawEm(m, l0, v102+v91)
							mBase = m.M
							v105 = m.ExcPending
							if v105 != 0 {
								v157 = int32(m.ExcTag)
								v158 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v8
								F__ZN13Binary_stringD2Ev(m, l0)
								mBase = m.M
								v164 = m.ExcPending
								if v164 != 0 {
								} else {
									{
										m.ExcTag = uint32(v157)
										m.ExcVals[0] = uint64(v158)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								if v104 != 0 {
								} else {
									v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v109 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v91)), 0, 1))) = uint8(v109)
									v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									v113 = v111 + v112
									v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8802188, 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 6, 8))) = v115
									v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8802182, 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 8))) = v118
									v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v120 + int32(14)
								}
								v126 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))))
								v127 = F__ZN13Binary_string16append_ulonglongEy(m, l0, v126)
								mBase = m.M
								v128 = m.ExcPending
								if v128 != 0 {
									v157 = int32(m.ExcTag)
									v158 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v8
									F__ZN13Binary_stringD2Ev(m, l0)
									mBase = m.M
									v164 = m.ExcPending
									if v164 != 0 {
									} else {
										{
											m.ExcTag = uint32(v157)
											m.ExcVals[0] = uint64(v158)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									if base.Ui32(v129) < base.Ui32(v130) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v129 + int32(1)
										v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v137 = int32(96)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+v129)), 0, 1))) = uint8(v137)
										v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v183 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+v181)), 0, 1))) = uint8(v183)
										return l0
									} else {
										v140 = v129 + int32(1)
										v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
										if base.Ui32(v141) <= base.Ui32(int32(4095)) {
											v147 = v141<<(uint(int32(1))%32) + int32(128)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v147
											v149 = v147
										} else {
											v149 = v141
										}
										v151 = F__ZN13Binary_string11realloc_rawEm(m, l0, v140+v149)
										mBase = m.M
										v152 = m.ExcPending
										if v152 != 0 {
											v157 = int32(m.ExcTag)
											v158 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v8
											F__ZN13Binary_stringD2Ev(m, l0)
											mBase = m.M
											v164 = m.ExcPending
											if v164 != 0 {
											} else {
												{
													m.ExcTag = uint32(v157)
													m.ExcVals[0] = uint64(v158)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											if v151 != 0 {
											} else {
												v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v168 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+v140)), 0, 1))) = uint8(v168)
												v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v170 + int32(1)
												v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v176 = int32(96)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+v174)), 0, 1))) = uint8(v176)
											}
											v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											v183 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+v181)), 0, 1))) = uint8(v183)
											return l0
										}
									}
								}
							}
						} else {
							v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v109 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v91)), 0, 1))) = uint8(v109)
							v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v113 = v111 + v112
							v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8802188, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 6, 8))) = v115
							v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8802182, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 8))) = v118
							v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v120 + int32(14)
							v126 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))))
							v127 = F__ZN13Binary_string16append_ulonglongEy(m, l0, v126)
							mBase = m.M
							v128 = m.ExcPending
							if v128 != 0 {
								v157 = int32(m.ExcTag)
								v158 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v8
								F__ZN13Binary_stringD2Ev(m, l0)
								mBase = m.M
								v164 = m.ExcPending
								if v164 != 0 {
								} else {
									{
										m.ExcTag = uint32(v157)
										m.ExcVals[0] = uint64(v158)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								if base.Ui32(v129) < base.Ui32(v130) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v129 + int32(1)
									v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v137 = int32(96)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+v129)), 0, 1))) = uint8(v137)
									v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									v183 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+v181)), 0, 1))) = uint8(v183)
									return l0
								} else {
									v140 = v129 + int32(1)
									v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
									if base.Ui32(v141) <= base.Ui32(int32(4095)) {
										v147 = v141<<(uint(int32(1))%32) + int32(128)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v147
										v149 = v147
									} else {
										v149 = v141
									}
									v151 = F__ZN13Binary_string11realloc_rawEm(m, l0, v140+v149)
									mBase = m.M
									v152 = m.ExcPending
									if v152 != 0 {
										v157 = int32(m.ExcTag)
										v158 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v8
										F__ZN13Binary_stringD2Ev(m, l0)
										mBase = m.M
										v164 = m.ExcPending
										if v164 != 0 {
										} else {
											{
												m.ExcTag = uint32(v157)
												m.ExcVals[0] = uint64(v158)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										if v151 != 0 {
										} else {
											v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v168 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+v140)), 0, 1))) = uint8(v168)
											v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v170 + int32(1)
											v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v176 = int32(96)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+v174)), 0, 1))) = uint8(v176)
										}
										v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v183 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+v181)), 0, 1))) = uint8(v183)
										return l0
									}
								}
							}
						}
					}
				}
			}
		} else {
			v37 = v18
			v39 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v37)), 0, 1))) = uint8(v39)
			if v20 != 0 {
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				base.MemoryCopy(m, v41+v42, v24, v20)
			} else {
			}
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v46 = v45 + v20
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v46
			v49 = v46
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			if base.Ui32(v49) < base.Ui32(v52) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v49 + int32(1)
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v59 = int32(32)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v49)), 0, 1))) = uint8(v59)
				v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v91 = v89 + int32(14)
				v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if base.Ui32(v92) <= base.Ui32(v91) {
					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					if base.Ui32(v94) <= base.Ui32(int32(4095)) {
						v100 = v94<<(uint(int32(1))%32) + int32(128)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v100
						v102 = v100
					} else {
						v102 = v94
					}
					v104 = F__ZN13Binary_string11realloc_rawEm(m, l0, v102+v91)
					mBase = m.M
					v105 = m.ExcPending
					if v105 != 0 {
						v157 = int32(m.ExcTag)
						v158 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						F__ZN13Binary_stringD2Ev(m, l0)
						mBase = m.M
						v164 = m.ExcPending
						if v164 != 0 {
						} else {
							{
								m.ExcTag = uint32(v157)
								m.ExcVals[0] = uint64(v158)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						if v104 != 0 {
						} else {
							v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v109 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v91)), 0, 1))) = uint8(v109)
							v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v113 = v111 + v112
							v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8802188, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 6, 8))) = v115
							v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8802182, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 8))) = v118
							v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v120 + int32(14)
						}
						v126 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))))
						v127 = F__ZN13Binary_string16append_ulonglongEy(m, l0, v126)
						mBase = m.M
						v128 = m.ExcPending
						if v128 != 0 {
							v157 = int32(m.ExcTag)
							v158 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v8
							F__ZN13Binary_stringD2Ev(m, l0)
							mBase = m.M
							v164 = m.ExcPending
							if v164 != 0 {
							} else {
								{
									m.ExcTag = uint32(v157)
									m.ExcVals[0] = uint64(v158)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							if base.Ui32(v129) < base.Ui32(v130) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v129 + int32(1)
								v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v137 = int32(96)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+v129)), 0, 1))) = uint8(v137)
								v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v183 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+v181)), 0, 1))) = uint8(v183)
								return l0
							} else {
								v140 = v129 + int32(1)
								v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
								if base.Ui32(v141) <= base.Ui32(int32(4095)) {
									v147 = v141<<(uint(int32(1))%32) + int32(128)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v147
									v149 = v147
								} else {
									v149 = v141
								}
								v151 = F__ZN13Binary_string11realloc_rawEm(m, l0, v140+v149)
								mBase = m.M
								v152 = m.ExcPending
								if v152 != 0 {
									v157 = int32(m.ExcTag)
									v158 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v8
									F__ZN13Binary_stringD2Ev(m, l0)
									mBase = m.M
									v164 = m.ExcPending
									if v164 != 0 {
									} else {
										{
											m.ExcTag = uint32(v157)
											m.ExcVals[0] = uint64(v158)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									if v151 != 0 {
									} else {
										v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v168 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+v140)), 0, 1))) = uint8(v168)
										v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v170 + int32(1)
										v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v176 = int32(96)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+v174)), 0, 1))) = uint8(v176)
									}
									v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									v183 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+v181)), 0, 1))) = uint8(v183)
									return l0
								}
							}
						}
					}
				} else {
					v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v109 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v91)), 0, 1))) = uint8(v109)
					v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v113 = v111 + v112
					v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8802188, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 6, 8))) = v115
					v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8802182, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 8))) = v118
					v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v120 + int32(14)
					v126 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))))
					v127 = F__ZN13Binary_string16append_ulonglongEy(m, l0, v126)
					mBase = m.M
					v128 = m.ExcPending
					if v128 != 0 {
						v157 = int32(m.ExcTag)
						v158 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						F__ZN13Binary_stringD2Ev(m, l0)
						mBase = m.M
						v164 = m.ExcPending
						if v164 != 0 {
						} else {
							{
								m.ExcTag = uint32(v157)
								m.ExcVals[0] = uint64(v158)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						if base.Ui32(v129) < base.Ui32(v130) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v129 + int32(1)
							v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v137 = int32(96)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+v129)), 0, 1))) = uint8(v137)
							v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v183 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+v181)), 0, 1))) = uint8(v183)
							return l0
						} else {
							v140 = v129 + int32(1)
							v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							if base.Ui32(v141) <= base.Ui32(int32(4095)) {
								v147 = v141<<(uint(int32(1))%32) + int32(128)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v147
								v149 = v147
							} else {
								v149 = v141
							}
							v151 = F__ZN13Binary_string11realloc_rawEm(m, l0, v140+v149)
							mBase = m.M
							v152 = m.ExcPending
							if v152 != 0 {
								v157 = int32(m.ExcTag)
								v158 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v8
								F__ZN13Binary_stringD2Ev(m, l0)
								mBase = m.M
								v164 = m.ExcPending
								if v164 != 0 {
								} else {
									{
										m.ExcTag = uint32(v157)
										m.ExcVals[0] = uint64(v158)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								if v151 != 0 {
								} else {
									v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v168 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+v140)), 0, 1))) = uint8(v168)
									v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v170 + int32(1)
									v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v176 = int32(96)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+v174)), 0, 1))) = uint8(v176)
								}
								v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v183 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+v181)), 0, 1))) = uint8(v183)
								return l0
							}
						}
					}
				}
			} else {
				v62 = v49 + int32(1)
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				if base.Ui32(v63) <= base.Ui32(int32(4095)) {
					v69 = v63<<(uint(int32(1))%32) + int32(128)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v69
					v71 = v69
				} else {
					v71 = v63
				}
				v73 = F__ZN13Binary_string11realloc_rawEm(m, l0, v62+v71)
				mBase = m.M
				v74 = m.ExcPending
				if v74 != 0 {
					v157 = int32(m.ExcTag)
					v158 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					F__ZN13Binary_stringD2Ev(m, l0)
					mBase = m.M
					v164 = m.ExcPending
					if v164 != 0 {
					} else {
						{
							m.ExcTag = uint32(v157)
							m.ExcVals[0] = uint64(v158)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					if v73 != 0 {
					} else {
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v77 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75+v62)), 0, 1))) = uint8(v77)
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v79 + int32(1)
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v85 = int32(32)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+v83)), 0, 1))) = uint8(v85)
					}
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v91 = v89 + int32(14)
					v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					if base.Ui32(v92) <= base.Ui32(v91) {
						v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						if base.Ui32(v94) <= base.Ui32(int32(4095)) {
							v100 = v94<<(uint(int32(1))%32) + int32(128)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v100
							v102 = v100
						} else {
							v102 = v94
						}
						v104 = F__ZN13Binary_string11realloc_rawEm(m, l0, v102+v91)
						mBase = m.M
						v105 = m.ExcPending
						if v105 != 0 {
							v157 = int32(m.ExcTag)
							v158 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v8
							F__ZN13Binary_stringD2Ev(m, l0)
							mBase = m.M
							v164 = m.ExcPending
							if v164 != 0 {
							} else {
								{
									m.ExcTag = uint32(v157)
									m.ExcVals[0] = uint64(v158)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							if v104 != 0 {
							} else {
								v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v109 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v91)), 0, 1))) = uint8(v109)
								v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v113 = v111 + v112
								v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8802188, 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 6, 8))) = v115
								v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8802182, 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 8))) = v118
								v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v120 + int32(14)
							}
							v126 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))))
							v127 = F__ZN13Binary_string16append_ulonglongEy(m, l0, v126)
							mBase = m.M
							v128 = m.ExcPending
							if v128 != 0 {
								v157 = int32(m.ExcTag)
								v158 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v8
								F__ZN13Binary_stringD2Ev(m, l0)
								mBase = m.M
								v164 = m.ExcPending
								if v164 != 0 {
								} else {
									{
										m.ExcTag = uint32(v157)
										m.ExcVals[0] = uint64(v158)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								if base.Ui32(v129) < base.Ui32(v130) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v129 + int32(1)
									v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v137 = int32(96)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+v129)), 0, 1))) = uint8(v137)
									v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									v183 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+v181)), 0, 1))) = uint8(v183)
									return l0
								} else {
									v140 = v129 + int32(1)
									v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
									if base.Ui32(v141) <= base.Ui32(int32(4095)) {
										v147 = v141<<(uint(int32(1))%32) + int32(128)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v147
										v149 = v147
									} else {
										v149 = v141
									}
									v151 = F__ZN13Binary_string11realloc_rawEm(m, l0, v140+v149)
									mBase = m.M
									v152 = m.ExcPending
									if v152 != 0 {
										v157 = int32(m.ExcTag)
										v158 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v8
										F__ZN13Binary_stringD2Ev(m, l0)
										mBase = m.M
										v164 = m.ExcPending
										if v164 != 0 {
										} else {
											{
												m.ExcTag = uint32(v157)
												m.ExcVals[0] = uint64(v158)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										if v151 != 0 {
										} else {
											v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v168 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+v140)), 0, 1))) = uint8(v168)
											v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v170 + int32(1)
											v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v176 = int32(96)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+v174)), 0, 1))) = uint8(v176)
										}
										v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v183 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+v181)), 0, 1))) = uint8(v183)
										return l0
									}
								}
							}
						}
					} else {
						v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v109 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v91)), 0, 1))) = uint8(v109)
						v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v113 = v111 + v112
						v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8802188, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 6, 8))) = v115
						v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8802182, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 8))) = v118
						v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v120 + int32(14)
						v126 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))))
						v127 = F__ZN13Binary_string16append_ulonglongEy(m, l0, v126)
						mBase = m.M
						v128 = m.ExcPending
						if v128 != 0 {
							v157 = int32(m.ExcTag)
							v158 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v8
							F__ZN13Binary_stringD2Ev(m, l0)
							mBase = m.M
							v164 = m.ExcPending
							if v164 != 0 {
							} else {
								{
									m.ExcTag = uint32(v157)
									m.ExcVals[0] = uint64(v158)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							if base.Ui32(v129) < base.Ui32(v130) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v129 + int32(1)
								v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v137 = int32(96)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+v129)), 0, 1))) = uint8(v137)
								v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v183 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+v181)), 0, 1))) = uint8(v183)
								return l0
							} else {
								v140 = v129 + int32(1)
								v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
								if base.Ui32(v141) <= base.Ui32(int32(4095)) {
									v147 = v141<<(uint(int32(1))%32) + int32(128)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v147
									v149 = v147
								} else {
									v149 = v141
								}
								v151 = F__ZN13Binary_string11realloc_rawEm(m, l0, v140+v149)
								mBase = m.M
								v152 = m.ExcPending
								if v152 != 0 {
									v157 = int32(m.ExcTag)
									v158 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v8
									F__ZN13Binary_stringD2Ev(m, l0)
									mBase = m.M
									v164 = m.ExcPending
									if v164 != 0 {
									} else {
										{
											m.ExcTag = uint32(v157)
											m.ExcVals[0] = uint64(v158)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									if v151 != 0 {
									} else {
										v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v168 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+v140)), 0, 1))) = uint8(v168)
										v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v170 + int32(1)
										v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v176 = int32(96)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+v174)), 0, 1))) = uint8(v176)
									}
									v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									v183 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+v181)), 0, 1))) = uint8(v183)
									return l0
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN11Host_errorsC2Ev(m *base.Module, l0 int32) int32 {
	base.MemoryFill(m, l0, int32(0), int32(84))
	return l0
}
func F__ZN11Sql_cmd_dml7executeEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int64
	_ = v13
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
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
	var v45 int64
	_ = v45
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v85 int64
	_ = v85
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
	var v95 int32
	_ = v95
	var v97 int64
	_ = v97
	var v102 int64
	_ = v102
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
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v11
	v13 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = v13
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8))) = v13
	v18 = v11 + int32(120)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 132, 4)))
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
	if v21 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v9 + int32(16)
	return v137
L2:
	;
	v102 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18549580, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7164, 8))) = base.I64_rotl(v102, int64(32))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	if v106 != 0 {
		goto L33
	} else {
		goto L34
	}
L3:
	;
	v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18549640, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7164, 8))) = base.I64_rotl(v45, int64(32))
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
	if v49 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L4:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	v25 = m.T0[v24].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4)))
	v32 = m.T0[v31].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L7
	} else {
		goto L10
	}
L7:
	;
	return int32(0)
L8:
	;
	if v25 == int32(0) {
		goto L3
	} else {
		goto L9
	}
L9:
	;
	goto L2
L10:
	;
	if v32 != 0 {
		goto L2
	} else {
		goto L11
	}
L11:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 52, 4)))
	v40 = m.T0[v39].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L7
	} else {
		goto L12
	}
L12:
	;
	v42 = F__Z21open_tables_for_queryP3THDP10TABLE_LISTPjjP23DML_prelocking_strategy(m, l1, v35, l0+int32(12), v40)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L7
	} else {
		goto L13
	}
L13:
	;
	if v42 != 0 {
		goto L2
	} else {
		goto L14
	}
L14:
	;
	goto L3
L15:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v56 = F__Z11lock_tablesP3THDP10TABLE_LISTjj(m, l1, v53, v54, int32(0))
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L7
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	F__ZN18st_select_lex_unit9set_limitEP13st_select_lex(m, v18, v20)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L7
	} else {
		goto L20
	}
L18:
	;
	if v56 != 0 {
		goto L2
	} else {
		goto L19
	}
L19:
	;
	goto L17
L20:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 556, 4)))
	if v61 == int32(5) {
		goto L2
	} else {
		goto L21
	}
L21:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 48, 4)))
	v66 = m.T0[v65].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L7
	} else {
		goto L22
	}
L22:
	;
	if v66 != 0 {
		goto L2
	} else {
		goto L23
	}
L23:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 4)))
	switch v69 - int32(4) {
	case 0:
		goto L26
	case 1, 2:
		goto L24
	case 3:
		goto L25
	default:
		goto L27
	}
L24:
	;
	F__ZN3THD19push_final_warningsEv(m, l1)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L7
	} else {
		goto L30
	}
L25:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = int64(0)
	v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10064, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8))) = v85
	goto L24
L26:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4072, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 20, 4)))
	m.T0[v80].(func(*base.Module, int32, int32, int32))(m, v76, v9+int32(8), v9)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L7
	} else {
		goto L29
	}
L27:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v69-int32(71)) {
		goto L24
	} else {
		goto L28
	}
L28:
	;
	goto L26
L29:
	;
	goto L24
L30:
	;
	v90 = F__ZN18st_select_lex_unit7cleanupEv(m, v18)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L7
	} else {
		goto L31
	}
L31:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 24, 4)))
	m.T0[v93].(func(*base.Module, int32, int32))(m, l0, l1)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L7
	} else {
		goto L32
	}
L32:
	;
	v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18549580, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7164, 8))) = base.I64_rotl(v97, int64(32))
	v137 = v90
	goto L1
L33:
	;
	v109 = v106
	goto L36
L34:
	;
	goto L35
L35:
	;
	v122 = F__ZN18st_select_lex_unit7cleanupEv(m, v18)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L7
	} else {
		goto L40
	}
L36:
	;
	v113 = F__ZN18st_select_lex_unit7cleanupEv(m, v109)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L7
	} else {
		goto L38
	}
L37:
	;
	goto L35
L38:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
	if v115 != 0 {
		v109 = v115
		goto L36
	} else {
		goto L39
	}
L39:
	;
	goto L37
L40:
	;
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
	if v124 == int32(1) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 24, 4)))
	m.T0[v128].(func(*base.Module, int32, int32))(m, l0, l1)
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L7
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 556, 4)))
	v137 = base.B2i32(v132 == int32(5))
	goto L1
L44:
	;
	goto L43
}
func F__ZN11Sql_cmd_dml7prepareEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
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
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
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
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v6
	v9 = v6 + int32(120)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4)))
	v12 = m.T0[v11].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 132, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 12, 4)))
	if v58 != 0 {
		goto L14
	} else {
		goto L15
	}
L2:
	;
	return int32(0)
L3:
	;
	if v12 != 0 {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4162, 1))))
	v19 = v17 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4162, 1))) = uint8(v19)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 52, 4)))
	v27 = m.T0[v26].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v29 = F__Z21open_tables_for_queryP3THDP10TABLE_LISTPjjP23DML_prelocking_strategy(m, l1, v22, l0+int32(12), v27)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L2
	} else {
		goto L6
	}
L6:
	;
	if v29 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 556, 4)))
	if v32 == int32(5) {
		goto L1
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 44, 4)))
	v41 = m.T0[v40].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L2
	} else {
		goto L12
	}
L10:
	;
	v35 = F__ZN18st_select_lex_unit7cleanupEv(m, v9)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L2
	} else {
		goto L11
	}
L11:
	;
	return int32(1)
L12:
	;
	if v41 != 0 {
		goto L1
	} else {
		goto L13
	}
L13:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4162, 1))))
	v46 = v44 & int32(251)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4162, 1))) = uint8(v46)
	v48 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v48)
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 1592, 1))))
	v52 = v50 | v48
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 1592, 1))) = uint8(v52)
	return int32(0)
L14:
	;
	v59 = v58
	goto L17
L15:
	;
	goto L16
L16:
	;
	v72 = F__ZN18st_select_lex_unit7cleanupEv(m, v9)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L2
	} else {
		goto L21
	}
L17:
	;
	v64 = F__ZN18st_select_lex_unit7cleanupEv(m, v59)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L2
	} else {
		goto L19
	}
L18:
	;
	goto L16
L19:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	if v66 != 0 {
		v59 = v66
		goto L17
	} else {
		goto L20
	}
L20:
	;
	goto L18
L21:
	;
	return int32(1)
}
func F__ZN11TABLE_SHARE30init_from_sql_statement_stringEP3THDbPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26, v26__h uint64
	_, _ = v26, v26__h
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v50 int64
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int64
	_ = v62
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int64
	_ = v70
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int64
	_ = v93
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v170 int64
	_ = v170
	var v172 int32
	_ = v172
	var v175, v175__h uint64
	_, _ = v175, v175__h
	var v181 int32
	_ = v181
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v224 int32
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
	var v235 int64
	_ = v235
	var v237 int32
	_ = v237
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v266 int32
	_ = v266
	var v274 int32
	_ = v274
	var v275 int64
	_ = v275
	var v291 int32
	_ = v291
	var v292 int64
	_ = v292
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v311 int32
	_ = v311
	var v312 int64
	_ = v312
	var v318 int32
	_ = v318
	var v327 int32
	_ = v327
	var v335 int32
	_ = v335
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	v5 = int32(0)
	v17 = m.G0
	v19 = v17 - int32(5040)
	m.G0 = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2484, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4968, 8))) = int64(0)
	v25 = v19 + int32(4976)
	v26, v26__h = 0x0, 0x0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 48, 4))) = v5
	base.Simd_p_v128_store(m, v25, int32(32), v26, v26__h)
	base.Simd_p_v128_store(m, v25, int32(16), v26, v26__h)
	base.Simd_p_v128_store(m, v25, v5, v26, v26__h)
	goto L1
L1:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 5028, 8))) = int64(12884901889)
	v39 = v19 + int32(4968)
	goto L6
L2:
	;
	v342 = F__ZN3LEXD2Ev(m, v42)
	mBase = m.M
	v343 = m.ExcPending
	if v343 != 0 {
		goto L90
	} else {
		goto L92
	}
L3:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v62
	v335 = v327
	goto L2
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 636, 4))) = int32(1)
	v327 = int32(0)
	goto L3
L5:
	;
	v327 = int32(1)
	goto L3
L6:
	;
	v42 = F__ZN3LEXC2Ev(m, v19+int32(56))
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v311 = int32(m.ExcTag)
	v312 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v19
	F__ZN10Yacc_stateD2Ev(m, v39)
	mBase = m.M
	v318 = m.ExcPending
	if v318 != 0 {
		goto L90
	} else {
		goto L91
	}
L9:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 432, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+int32(36))), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 8))) = int64(0)
	v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 100, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 8))) = v50
	goto L10
L10:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v53 = F_strmake_root(m, v52, l2, l3)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v291 = int32(m.ExcTag)
	v292 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v19
	v295 = F__ZN3LEXD2Ev(m, v42)
	mBase = m.M
	v296 = m.ExcPending
	if v296 != 0 {
		goto L8
	} else {
		goto L89
	}
L13:
	;
	v55 = int32(128)
	if v53 == int32(0) {
		v335 = v55
		goto L2
	} else {
		goto L14
	}
L14:
	;
	v60 = F__ZN16Lex_input_stream4initEP3THDPcm(m, v19+int32(4852), l1, v53, l3)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L12
	} else {
		goto L15
	}
L15:
	;
	if v60 != 0 {
		v335 = v55
		goto L2
	} else {
		goto L16
	}
L16:
	;
	v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = int64(1073741952)
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2484, 4))) = v66
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))) = v42
	v70 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1904, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1904, 8))) = v70&int64(-4398046773249) | int64(4398046511104)
	goto L17
L17:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
	F__ZN3THD44charset_collation_context_create_table_in_dbEPKc(m, v19+int32(20), l1, v78)
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v274 = int32(m.ExcTag)
	v275 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v19
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v62
	{
		m.ExcTag = uint32(v274)
		m.ExcVals[0] = uint64(v275)
		m.ExcPending = 1
	}
	goto L12
L20:
	;
	v82 = l0 + int32(344)
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 100, 4)))
	if v84 == v85 {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	F__Z9lex_startP3THD(m, l1)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L19
	} else {
		goto L27
	}
L22:
	;
	goto L21
L23:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 4, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
	if v87 == v88 {
		goto L22
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	v91 = l1 + int32(5216)
	v92 = F___pthread_mutex_lock(m, v91)
	mBase = m.M
	v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 100, 8))) = v93
	v95 = F___pthread_mutex_unlock(m, v91)
	mBase = m.M
	goto L22
L26:
	;
	goto L25
L27:
	;
	v99 = int32(0)
	v103 = F__Z9parse_sqlP3THDP12Parser_stateP19Object_creation_ctxb(m, l1, v19+int32(4852), v99)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L19
	} else {
		goto L29
	}
L28:
	;
	F_my_free(m, v216)
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L19
	} else {
		goto L78
	}
L29:
	;
	if v103 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v215 = int32(1)
	v216 = v99
	goto L28
L31:
	;
	goto L32
L32:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 4, 4)))
	if v107 == int32(147) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 3528, 4)))
	if v113&int32(4) != 0 {
		goto L36
	} else {
		goto L37
	}
L34:
	;
	if v107 == int32(1) {
		goto L33
	} else {
		goto L35
	}
L35:
	;
	v215 = int32(1)
	v216 = v99
	goto L28
L36:
	;
	v215 = int32(1)
	v216 = v99
	goto L28
L37:
	;
	goto L38
L38:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 132, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 368, 4)))
	if v118 != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v215 = int32(1)
	v216 = v99
	goto L28
L40:
	;
	goto L41
L41:
	;
	if v113&int32(2) != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v215 = int32(1)
	v216 = v99
	goto L28
L43:
	;
	goto L44
L44:
	;
	v123 = int32(1)
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 3328, 4)))
	if v124&v123 != 0 {
		v215 = v123
		v216 = v99
		goto L28
	} else {
		goto L45
	}
L45:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 2536, 4)))
	if v127 != 0 {
		v215 = v123
		v216 = v99
		goto L28
	} else {
		goto L46
	}
L46:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 3304, 4)))
	if v128&int32(4) != 0 {
		v215 = v123
		v216 = v99
		goto L28
	} else {
		goto L47
	}
L47:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 3260, 4)))
	if v131 != 0 {
		v215 = v123
		v216 = v99
		goto L28
	} else {
		goto L48
	}
L48:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 3264, 4)))
	if v132 != 0 {
		v215 = v123
		v216 = v99
		goto L28
	} else {
		goto L49
	}
L49:
	;
	if v128&int32(4096) != 0 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 4072, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 12, 4)))
	v138 = m.T0[v137].(func(*base.Module, int32) int32)(m, v135)
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L19
	} else {
		goto L53
	}
L51:
	;
	v152 = v124
	goto L52
L52:
	;
	if v152&int32(32) != 0 {
		v215 = v123
		v216 = v99
		goto L28
	} else {
		goto L59
	}
L53:
	;
	v141 = v106 + int32(3340)
	v143 = F__ZN19Storage_engine_name33resolve_storage_engine_with_errorEP3THDPP10handlertonb(m, v138, l1, v141, int32(0))
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L19
	} else {
		goto L54
	}
L54:
	;
	if v143 != 0 {
		v215 = v123
		v216 = v99
		goto L28
	} else {
		goto L55
	}
L55:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
	if v145 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 3328, 4)))
	v152 = v149
	goto L52
L57:
	;
	if v145 == v47 {
		goto L56
	} else {
		goto L58
	}
L58:
	;
	v215 = v123
	v216 = v99
	goto L28
L59:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v164 = F__ZN14HA_CREATE_INFO36resolve_to_charset_collation_contextEP3THDRK48Lex_extended_charset_extended_collation_attrs_stS4_RK25Charset_collation_context(m, v155+int32(3200), l1, v155+int32(3532), v155+int32(3548), v19+int32(20))
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L19
	} else {
		goto L60
	}
L60:
	;
	if v164 != 0 {
		goto L5
	} else {
		goto L61
	}
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10620, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 3340, 4))) = v47
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 4)))
	if v169 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v170 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 3204, 8))) = v170
	goto L64
L63:
	;
	goto L64
L64:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4))) = v172
	base.Simd_p_fx322(m, l0, v42)
	F__Z30promote_first_timestamp_columnP4ListI12Create_fieldE(m, v42+int32(4232))
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L19
	} else {
		goto L65
	}
L65:
	;
	v193 = F__Z22mysql_create_frm_imageP3THDP14HA_CREATE_INFOP10Alter_infoiPP6st_keyPjP34st_mysql_const_unsigned_lex_string(m, l1, v42+int32(3200), v42+int32(4168), int32(0), v19+int32(52), v19+int32(48), v19+int32(40))
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L19
	} else {
		goto L66
	}
L66:
	;
	if v193 != 0 {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	goto L70
L68:
	;
	goto L69
L69:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4)))
	if v199 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L70:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 16, 4)))
	m.T0[v196].(func(*base.Module, int32))(m, v193)
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	goto L69
L72:
	;
	goto L19
L73:
	;
	goto L71
L74:
	;
	v202 = int32(0)
	v215 = base.B2i32(v193 == v202)
	v216 = v202
	goto L28
L75:
	;
	goto L76
L76:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 8))) = int64(0)
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4)))
	v209 = F__ZN11TABLE_SHARE26init_from_binary_frm_imageEP3THDbPKhmS3_m(m, l0, l1, int32(0), v199, v208)
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L19
	} else {
		goto L77
	}
L77:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4)))
	v215 = base.B2i32(v209 != int32(0))
	v216 = v213
	goto L28
L78:
	;
	F__Z7lex_endP3LEX(m, v42)
	mBase = m.M
	v222 = m.ExcPending
	if v222 != 0 {
		goto L19
	} else {
		goto L79
	}
L79:
	;
	v224 = v19 + int32(32)
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 4)))
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 100, 4)))
	if v226 == v227 {
		goto L82
	} else {
		goto L83
	}
L80:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1904, 8))) = v70
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))) = v68
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2484, 4))) = v21
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 556, 4)))
	if (v215^int32(-1))&base.B2i32(v245 != int32(5)) != 0 {
		goto L4
	} else {
		goto L86
	}
L81:
	;
	goto L80
L82:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 4, 4)))
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
	if v229 == v230 {
		goto L81
	} else {
		goto L85
	}
L83:
	;
	goto L84
L84:
	;
	v233 = l1 + int32(5216)
	v234 = F___pthread_mutex_lock(m, v233)
	mBase = m.M
	v235 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 100, 8))) = v235
	v237 = F___pthread_mutex_unlock(m, v233)
	mBase = m.M
	goto L81
L85:
	;
	goto L84
L86:
	;
	F__ZN3THD11clear_errorEb(m, l1)
	mBase = m.M
	v250 = m.ExcPending
	if v250 != 0 {
		goto L19
	} else {
		goto L87
	}
L87:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251<<(uint(int32(2))%32))), 27460256, 4)))
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 4)))
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = v53
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4))) = v257
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v256
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v255
	F_my_error(m, int32(1939), int32(0), v19)
	mBase = m.M
	v266 = m.ExcPending
	if v266 != 0 {
		goto L19
	} else {
		goto L88
	}
L88:
	;
	v327 = int32(168)
	goto L3
L89:
	;
	{
		m.ExcTag = uint32(v291)
		m.ExcVals[0] = uint64(v292)
		m.ExcPending = 1
	}
	goto L8
L90:
	;
	return int32(0)
L91:
	;
	{
		m.ExcTag = uint32(v311)
		m.ExcVals[0] = uint64(v312)
		m.ExcPending = 1
	}
	goto L90
L92:
	;
	F__ZN10Yacc_stateD2Ev(m, v39)
	mBase = m.M
	v345 = m.ExcPending
	if v345 != 0 {
		goto L90
	} else {
		goto L93
	}
L93:
	;
	m.G0 = v19 + int32(5040)
	return v335
}
func F__ZN11TC_LOG_MMAP13log_and_orderEP3THDybbb(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v136 int32
	_ = v136
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v211 int32
	_ = v211
	var __phi211 int32
	_ = __phi211
	var v212 int32
	_ = v212
	var __phi212 int32
	_ = __phi212
	var v213 int32
	_ = v213
	var __phi213 int32
	_ = __phi213
	var v219 int32
	_ = v219
	var __phi219 int32
	_ = __phi219
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v260 int32
	_ = v260
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v310 int32
	_ = v310
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int64
	_ = v331
	var v343 int32
	_ = v343
	var v355 int64
	_ = v355
	var v357 int32
	_ = v357
	var v373 int32
	_ = v373
	var v380 int32
	_ = v380
	var v387 int32
	_ = v387
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v404 int32
	_ = v404
	var v427 int32
	_ = v427
	var v430 int32
	_ = v430
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v437 int32
	_ = v437
	var v449 int32
	_ = v449
	var v458 int32
	_ = v458
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v474 int32
	_ = v474
	var v477 int32
	_ = v477
	var v481 int32
	_ = v481
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v498 int32
	_ = v498
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v503 int32
	_ = v503
	var v522 int32
	_ = v522
	var v525 int32
	_ = v525
	var v527 int32
	_ = v527
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v534 int32
	_ = v534
	var v537 int32
	_ = v537
	var v541 int32
	_ = v541
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v567 int32
	_ = v567
	var v569 int32
	_ = v569
	var v574 int32
	_ = v574
	var v576 int32
	_ = v576
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v583 int32
	_ = v583
	var v586 int32
	_ = v586
	var v590 int32
	_ = v590
	var v600 int32
	_ = v600
	var v602 int32
	_ = v602
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v606 int32
	_ = v606
	var v608 int32
	_ = v608
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v615 int32
	_ = v615
	var v618 int32
	_ = v618
	var v622 int32
	_ = v622
	var v634 int32
	_ = v634
	var v636 int32
	_ = v636
	var v638 int32
	_ = v638
	var v642 int32
	_ = v642
	var v643 int32
	_ = v643
	var v645 int32
	_ = v645
	var v648 int32
	_ = v648
	var v652 int32
	_ = v652
	var v662 int32
	_ = v662
	var v671 int32
	_ = v671
	var v685 int32
	_ = v685
	var v704 int32
	_ = v704
	var v712 int32
	_ = v712
	var v713 int32
	_ = v713
	var v736 int32
	_ = v736
	var v737 int32
	_ = v737
	var v756 int32
	_ = v756
	var v758 int32
	_ = v758
	var v759 int32
	_ = v759
	var v763 int32
	_ = v763
	var v771 int32
	_ = v771
	var __phi771 int32
	_ = __phi771
	var v772 int32
	_ = v772
	var __phi772 int32
	_ = __phi772
	var v784 int32
	_ = v784
	var v789 int32
	_ = v789
	var v790 int32
	_ = v790
	var v791 int32
	_ = v791
	var v799 int32
	_ = v799
	var v800 int32
	_ = v800
	var v806 int32
	_ = v806
	var v826 int32
	_ = v826
	var v827 int32
	_ = v827
	var v830 int32
	_ = v830
	var v832 int32
	_ = v832
	var v839 int32
	_ = v839
	var v851 int32
	_ = v851
	var v852 int32
	_ = v852
	var v854 int32
	_ = v854
	var v855 int32
	_ = v855
	var v875 int32
	_ = v875
	var v896 int32
	_ = v896
	var v897 int32
	_ = v897
	var v900 int32
	_ = v900
	var v901 int32
	_ = v901
	var v902 int32
	_ = v902
	var v904 int32
	_ = v904
	var v907 int32
	_ = v907
	var v909 int32
	_ = v909
	var v910 int32
	_ = v910
	var v913 int32
	_ = v913
	var v915 int32
	_ = v915
	var v919 int32
	_ = v919
	var v920 int32
	_ = v920
	var v922 int32
	_ = v922
	var v925 int32
	_ = v925
	var v929 int32
	_ = v929
	var v940 int32
	_ = v940
	var v948 int32
	_ = v948
	v7 = int32(0)
	v19 = m.G0
	v21 = v19 - int32(16)
	m.G0 = v21
	if l4 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v24 = F___pthread_mutex_lock(m, int32(27470772))
	mBase = m.M
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
	if l3 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v100 = v7
	goto L3
L3:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10676, 4)))
	if v106 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L4:
	;
	v28 = int32(8)
	goto L6
L5:
	;
	v28 = int32(24)
	goto L6
L6:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+v28)), 0, 4)))
	if v30 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v37 = v30
	goto L10
L8:
	;
	v68 = v7
	goto L9
L9:
	;
	if l5 != 0 {
		goto L18
	} else {
		goto L19
	}
L10:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 72, 4)))
	if v50 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v68 = v50
	goto L9
L12:
	;
	m.T0[v50].(func(*base.Module, int32, int32))(m, l1, l3)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L14
L14:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	if v55 != 0 {
		v37 = v55
		goto L10
	} else {
		goto L17
	}
L15:
	;
	return int32(0)
L16:
	;
	goto L14
L17:
	;
	goto L11
L18:
	;
	v74 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16275, 1))) = uint8(v74)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = l1
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4))) = v21 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = v77
	v85 = base.B2i32(v77 == v74)
	goto L20
L19:
	;
	v85 = v68
	goto L20
L20:
	;
	v87 = F___pthread_mutex_unlock(m, int32(27470772))
	mBase = m.M
	v100 = v85
	goto L3
L21:
	;
	m.G0 = v21 + int32(16)
	return v948
L22:
	;
	if l2 == int64(0) {
		goto L32
	} else {
		goto L33
	}
L23:
	;
	v110 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v106, int32(88), 4)))))
	if v110 != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	if v119 != 0 {
		v948 = v7
		goto L21
	} else {
		goto L31
	}
L25:
	;
	v111 = F__ZN15wait_for_commit22wait_for_prior_commit2EP3THDb(m, v106, l1)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L15
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 96, 4)))
	if v113 == int32(0) {
		goto L22
	} else {
		goto L29
	}
L28:
	;
	v119 = v111
	goto L24
L29:
	;
	F__ZN15wait_for_commit18prior_commit_errorEP3THD(m, l1)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L15
	} else {
		goto L30
	}
L30:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 96, 4)))
	v119 = v118
	goto L24
L31:
	;
	goto L22
L32:
	;
	v704 = int32(0)
	goto L34
L33:
	;
	v124 = l0 + int32(560)
	v125 = F___pthread_mutex_lock(m, v124)
	mBase = m.M
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	if v126 != 0 {
		goto L37
	} else {
		goto L38
	}
L34:
	;
	if l5 == int32(0) {
		v948 = v704
		goto L21
	} else {
		goto L154
	}
L35:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 12, 4)))
	v331 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 0, 8)))
	if v331 != int64(0) {
		goto L74
	} else {
		goto L75
	}
L36:
	;
	v310 = F___pthread_mutex_lock(m, v136+int32(32))
	mBase = m.M
	goto L35
L37:
	;
	v136 = v126
	goto L40
L38:
	;
	goto L39
L39:
	;
	v170 = l0 + int32(588)
	v171 = F___pthread_mutex_lock(m, v170)
	mBase = m.M
	v175 = l0 + int32(552)
	goto L45
L40:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 20, 4)))
	if v147 != 0 {
		goto L36
	} else {
		goto L42
	}
L41:
	;
	goto L39
L42:
	;
	v149 = F___pthread_cond_timedwait(m, l0+int32(724), v124, int32(0))
	mBase = m.M
	goto L43
L43:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	if v150 != 0 {
		v136 = v150
		goto L40
	} else {
		goto L44
	}
L44:
	;
	goto L41
L45:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 24, 4)))
	if v195 != 0 {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4))) = v270
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 4)))
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 4)))
	if v281 != 0 {
		goto L68
	} else {
		goto L69
	}
L47:
	;
	goto L46
L48:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4)))
	if v199 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L49:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 20, 4)))
	if v196 <= int32(0) {
		goto L48
	} else {
		goto L50
	}
L50:
	;
	v270 = v194
	v271 = v175
	goto L47
L51:
	;
	v253 = int32(27471140)
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471140, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471140, 0, 4))) = v255 + int32(1)
	v260 = F___pthread_cond_timedwait(m, l0+int32(672), v170, int32(0))
	mBase = m.M
	goto L67
L52:
	;
	__phi211 = v199
	__phi212 = v194
	__phi213 = v175
	__phi219 = int32(0)
	v211 = __phi211
	v212 = __phi212
	v213 = __phi213
	v219 = __phi219
	goto L53
L53:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 24, 4)))
	if v221 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 4)))
	if v232 == int32(0) {
		goto L51
	} else {
		goto L65
	}
L55:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 20, 4)))
	v225 = base.B2i32(v219 < v224)
	if v219 < v224 {
		goto L58
	} else {
		goto L59
	}
L56:
	;
	v229 = v213
	v230 = v219
	goto L57
L57:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 4)))
	if v231 != 0 {
		__phi211 = v231
		__phi212 = v211
		__phi213 = v229
		__phi219 = v230
		v211 = __phi211
		v212 = __phi212
		v213 = __phi213
		v219 = __phi219
		goto L53
	} else {
		goto L64
	}
L58:
	;
	v226 = v224
	goto L60
L59:
	;
	v226 = v219
	goto L60
L60:
	;
	if v219 < v224 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v227 = v212
	goto L63
L62:
	;
	v227 = v213
	goto L63
L63:
	;
	v229 = v227
	v230 = v226
	goto L57
L64:
	;
	goto L54
L65:
	;
	if v230 != 0 {
		v270 = v232
		v271 = v229
		goto L47
	} else {
		goto L66
	}
L66:
	;
	goto L51
L67:
	;
	goto L45
L68:
	;
	v285 = v281
	goto L70
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4))) = v271
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 4)))
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4)))
	v285 = v284
	goto L70
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 4))) = v285
	v287 = F___pthread_mutex_unlock(m, v170)
	mBase = m.M
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v291 = F___pthread_mutex_lock(m, v288+int32(32))
	mBase = m.M
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 20, 4)))
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 16, 4)))
	if v293 != v294 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	goto L35
L72:
	;
	v296 = int32(27471156)
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471156, 0, 4)))
	v300 = v298 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471156, 0, 4))) = v300
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471148, 0, 4)))
	if base.Ui32(v300) <= base.Ui32(v303) {
		goto L71
	} else {
		goto L73
	}
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471148, 0, 4))) = v300
	goto L71
L74:
	;
	v343 = v330 + int32(8)
	goto L77
L75:
	;
	v373 = v330
	goto L76
L76:
	;
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 536, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 12, 4))) = v373 + int32(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 0, 8))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 28, 4))) = int32(2)
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 20, 4))) = v387 - int32(1)
	v392 = v329 + int32(32)
	v393 = F___pthread_mutex_unlock(m, v392)
	mBase = m.M
	v395 = l0 + int32(616)
	v396 = F___pthread_mutex_lock(m, v395)
	mBase = m.M
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4)))
	if v397 != 0 {
		goto L82
	} else {
		goto L83
	}
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 12, 4))) = v343
	v355 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 8)))
	v357 = v343 + int32(8)
	if v355 != int64(0) {
		v343 = v357
		goto L77
	} else {
		goto L79
	}
L78:
	;
	v373 = v357 - int32(8)
	goto L76
L79:
	;
	goto L78
L80:
	;
	if v671 != 0 {
		goto L151
	} else {
		goto L152
	}
L81:
	;
	v522 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4))) = v522
	v525 = l0 + int32(724)
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525)), 0, 4)))
	if v527 == v522 {
		goto L108
	} else {
		goto L109
	}
L82:
	;
	v398 = F___pthread_mutex_unlock(m, v124)
	mBase = m.M
	v399 = F___pthread_mutex_lock(m, v392)
	mBase = m.M
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 24, 4))) = v400 + int32(1)
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 28, 4)))
	if v404 == int32(2) {
		goto L86
	} else {
		goto L87
	}
L83:
	;
	goto L84
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v329
	v503 = F___pthread_mutex_unlock(m, v395)
	mBase = m.M
	goto L81
L85:
	;
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 24, 4))) = v494 - int32(1)
	v498 = F___pthread_mutex_unlock(m, v392)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v329
	v500 = F___pthread_mutex_unlock(m, v395)
	mBase = m.M
	v501 = F___pthread_mutex_lock(m, v124)
	mBase = m.M
	goto L81
L86:
	;
	goto L89
L87:
	;
	v449 = v404
	v458 = v400
	goto L88
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 24, 4))) = v458
	v460 = F___pthread_mutex_unlock(m, v395)
	mBase = m.M
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 24, 4)))
	if v461 == int32(0) {
		goto L94
	} else {
		goto L95
	}
L89:
	;
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4)))
	if v427 == int32(0) {
		goto L85
	} else {
		goto L91
	}
L90:
	;
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 24, 4)))
	v449 = v434
	v458 = v437 - int32(1)
	goto L88
L91:
	;
	v430 = F___pthread_mutex_unlock(m, v392)
	mBase = m.M
	v432 = F___pthread_cond_timedwait(m, v329+int32(60), v395, int32(0))
	mBase = m.M
	goto L92
L92:
	;
	v433 = F___pthread_mutex_lock(m, v392)
	mBase = m.M
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 28, 4)))
	if v434 == int32(2) {
		goto L89
	} else {
		goto L93
	}
L93:
	;
	goto L90
L94:
	;
	v465 = l0 + int32(672)
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 0, 4)))
	if v467 == int32(0) {
		goto L98
	} else {
		goto L99
	}
L95:
	;
	goto L96
L96:
	;
	v493 = F___pthread_mutex_unlock(m, v392)
	mBase = m.M
	v671 = base.B2i32(v449 != int32(1))
	goto L80
L97:
	;
	goto L96
L98:
	;
	v471 = F___private_cond_signal(m, v465, int32(1))
	mBase = m.M
	goto L97
L99:
	;
	goto L100
L100:
	;
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 12, 4)))
	if v472 != 0 {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v474 = l0 + int32(680)
	goto L104
L102:
	;
	goto L103
L103:
	;
	goto L97
L104:
	;
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 0, 4)))
	v481 = base.AtomicRmwCmpxchg32(m, v474, int32(0), v477, v477+int32(1))
	if v477 != v481 {
		goto L104
	} else {
		goto L106
	}
L105:
	;
	F___wasilibc_futex_wake_wasix(m, v474, int32(1))
	mBase = m.M
	goto L103
L106:
	;
	goto L105
L107:
	;
	v551 = F___pthread_mutex_unlock(m, v124)
	mBase = m.M
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4)))
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4)))
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v553)), 4, 4)))
	v555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v553)), 16, 4)))
	v558 = F_my_msync(m, v552, v554, v555<<(uint(int32(3))%32))
	mBase = m.M
	v559 = m.ExcPending
	if v559 != 0 {
		goto L15
	} else {
		goto L117
	}
L108:
	;
	v531 = F___private_cond_signal(m, v525, int32(-1))
	mBase = m.M
	goto L107
L109:
	;
	goto L110
L110:
	;
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525)), 12, 4)))
	if v532 != 0 {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v534 = l0 + int32(732)
	goto L114
L112:
	;
	goto L113
L113:
	;
	goto L107
L114:
	;
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 0, 4)))
	v541 = base.AtomicRmwCmpxchg32(m, v534, int32(0), v537, v537+int32(1))
	if v537 != v541 {
		goto L114
	} else {
		goto L116
	}
L115:
	;
	F___wasilibc_futex_wake_wasix(m, v534, int32(2147483647))
	mBase = m.M
	goto L113
L116:
	;
	goto L115
L117:
	;
	v561 = l0 + int32(588)
	v562 = F___pthread_mutex_lock(m, v561)
	mBase = m.M
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4)))
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 0, 4))) = v564
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4))) = v564
	v567 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 0, 4))) = v567
	v569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 28, 4))) = base.B2i32(v558 != v567)
	v574 = l0 + int32(672)
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 0, 4)))
	if v576 == v567 {
		goto L119
	} else {
		goto L120
	}
L118:
	;
	v600 = F___pthread_mutex_unlock(m, v561)
	mBase = m.M
	v602 = l0 + int32(616)
	v603 = F___pthread_mutex_lock(m, v602)
	mBase = m.M
	v604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4)))
	v606 = v604 + int32(60)
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 0, 4)))
	if v608 == int32(0) {
		goto L129
	} else {
		goto L130
	}
L119:
	;
	v580 = F___private_cond_signal(m, v574, int32(1))
	mBase = m.M
	goto L118
L120:
	;
	goto L121
L121:
	;
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 12, 4)))
	if v581 != 0 {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	v583 = l0 + int32(680)
	goto L125
L123:
	;
	goto L124
L124:
	;
	goto L118
L125:
	;
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 0, 4)))
	v590 = base.AtomicRmwCmpxchg32(m, v583, int32(0), v586, v586+int32(1))
	if v586 != v590 {
		goto L125
	} else {
		goto L127
	}
L126:
	;
	F___wasilibc_futex_wake_wasix(m, v583, int32(1))
	mBase = m.M
	goto L124
L127:
	;
	goto L126
L128:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = int32(0)
	v634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	if v634 != 0 {
		goto L138
	} else {
		goto L139
	}
L129:
	;
	v612 = F___private_cond_signal(m, v606, int32(-1))
	mBase = m.M
	goto L128
L130:
	;
	goto L131
L131:
	;
	v613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 12, 4)))
	if v613 != 0 {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	v615 = v604 + int32(68)
	goto L135
L133:
	;
	goto L134
L134:
	;
	goto L128
L135:
	;
	v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v615)), 0, 4)))
	v622 = base.AtomicRmwCmpxchg32(m, v615, int32(0), v618, v618+int32(1))
	if v618 != v622 {
		goto L135
	} else {
		goto L137
	}
L136:
	;
	F___wasilibc_futex_wake_wasix(m, v615, int32(2147483647))
	mBase = m.M
	goto L134
L137:
	;
	goto L136
L138:
	;
	v636 = v634 + int32(60)
	v638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v636)), 0, 4)))
	if v638 == int32(0) {
		goto L142
	} else {
		goto L143
	}
L139:
	;
	goto L140
L140:
	;
	v662 = F___pthread_mutex_unlock(m, v602)
	mBase = m.M
	v671 = base.B2i32(v558 == int32(0))
	goto L80
L141:
	;
	goto L140
L142:
	;
	v642 = F___private_cond_signal(m, v636, int32(1))
	mBase = m.M
	goto L141
L143:
	;
	goto L144
L144:
	;
	v643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v636)), 12, 4)))
	if v643 != 0 {
		goto L145
	} else {
		goto L146
	}
L145:
	;
	v645 = v634 + int32(68)
	goto L148
L146:
	;
	goto L147
L147:
	;
	goto L141
L148:
	;
	v648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 0, 4)))
	v652 = base.AtomicRmwCmpxchg32(m, v645, int32(0), v648, v648+int32(1))
	if v648 != v652 {
		goto L148
	} else {
		goto L150
	}
L149:
	;
	F___wasilibc_futex_wake_wasix(m, v645, int32(1))
	mBase = m.M
	goto L147
L150:
	;
	goto L149
L151:
	;
	v685 = v373 - v380
	goto L153
L152:
	;
	v685 = int32(0)
	goto L153
L153:
	;
	v704 = v685
	goto L34
L154:
	;
	if l4 == int32(0) {
		goto L155
	} else {
		goto L156
	}
L155:
	;
	if v704 != 0 {
		goto L178
	} else {
		goto L179
	}
L156:
	;
	if v100&int32(1) != 0 {
		goto L157
	} else {
		goto L158
	}
L157:
	;
	v712 = F___pthread_mutex_lock(m, int32(27470772))
	mBase = m.M
	v713 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))))
	if v713 != 0 {
		goto L160
	} else {
		goto L161
	}
L158:
	;
	goto L159
L159:
	;
	v789 = l1 + int32(16276)
	v790 = F___pthread_mutex_lock(m, v789)
	mBase = m.M
	v791 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16275, 1))))
	if v791 == int32(0) {
		goto L172
	} else {
		goto L173
	}
L160:
	;
	goto L163
L161:
	;
	goto L162
L162:
	;
	v756 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))) = uint8(v756)
	v758 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
	v759 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4))) = v759
	v763 = F___pthread_mutex_unlock(m, int32(27470772))
	mBase = m.M
	if v758 == v759 {
		goto L155
	} else {
		goto L167
	}
L163:
	;
	v736 = F___pthread_cond_timedwait(m, l0+int32(780), int32(27470772), int32(0))
	mBase = m.M
	goto L165
L164:
	;
	goto L162
L165:
	;
	v737 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))))
	if v737 != 0 {
		goto L163
	} else {
		goto L166
	}
L166:
	;
	goto L164
L167:
	;
	__phi771 = v759
	__phi772 = v758
	v771 = __phi771
	v772 = __phi772
	goto L168
L168:
	;
	v784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v772)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v772)), 0, 4))) = v771
	if v784 != 0 {
		__phi771 = v772
		__phi772 = v784
		v771 = __phi771
		v772 = __phi772
		goto L168
	} else {
		goto L170
	}
L169:
	;
	goto L155
L170:
	;
	goto L169
L171:
	;
	goto L155
L172:
	;
	goto L175
L173:
	;
	goto L174
L174:
	;
	v806 = F___pthread_mutex_unlock(m, v789)
	mBase = m.M
	goto L171
L175:
	;
	v799 = F_pthread_cond_wait(m, l1+int32(16304), v789)
	mBase = m.M
	v800 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16275, 1))))
	if v800 != int32(1) {
		goto L175
	} else {
		goto L177
	}
L176:
	;
	goto L174
L177:
	;
	goto L176
L178:
	;
	v826 = F___pthread_mutex_lock(m, int32(27470880))
	mBase = m.M
	v827 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
	if l3 != 0 {
		goto L181
	} else {
		goto L182
	}
L179:
	;
	goto L180
L180:
	;
	if l4 == int32(0) {
		v948 = v704
		goto L21
	} else {
		goto L194
	}
L181:
	;
	v830 = int32(8)
	goto L183
L182:
	;
	v830 = int32(24)
	goto L183
L183:
	;
	v832 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827+v830)), 0, 4)))
	if v832 != 0 {
		goto L184
	} else {
		goto L185
	}
L184:
	;
	v839 = v832
	goto L187
L185:
	;
	goto L186
L186:
	;
	v875 = F___pthread_mutex_unlock(m, int32(27470880))
	mBase = m.M
	goto L180
L187:
	;
	v851 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v839)), 4, 4)))
	v852 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v851)), 68, 4)))
	if v852 != 0 {
		goto L189
	} else {
		goto L190
	}
L188:
	;
	goto L186
L189:
	;
	m.T0[v852].(func(*base.Module, int32, int32))(m, l1, l3)
	mBase = m.M
	v854 = m.ExcPending
	if v854 != 0 {
		goto L15
	} else {
		goto L192
	}
L190:
	;
	goto L191
L191:
	;
	v855 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v839)), 0, 4)))
	if v855 != 0 {
		v839 = v855
		goto L187
	} else {
		goto L193
	}
L192:
	;
	goto L191
L193:
	;
	goto L188
L194:
	;
	v896 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	if v896 != 0 {
		goto L195
	} else {
		goto L196
	}
L195:
	;
	v897 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v896)), 4, 4)))
	v900 = v897 + int32(16276)
	v901 = F___pthread_mutex_lock(m, v900)
	mBase = m.M
	v902 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v897)), 16275, 1))) = uint8(v902)
	v904 = F___pthread_mutex_unlock(m, v900)
	mBase = m.M
	v907 = F_pthread_cond_signal(m, v897+int32(16304))
	mBase = m.M
	goto L198
L196:
	;
	goto L197
L197:
	;
	v909 = F___pthread_mutex_lock(m, int32(27470772))
	mBase = m.M
	v910 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))) = uint8(v910)
	v913 = l0 + int32(780)
	v915 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 0, 4)))
	if v915 == v910 {
		goto L200
	} else {
		goto L201
	}
L198:
	;
	v948 = v704
	goto L21
L199:
	;
	v940 = F___pthread_mutex_unlock(m, int32(27470772))
	mBase = m.M
	v948 = v704
	goto L21
L200:
	;
	v919 = F___private_cond_signal(m, v913, int32(1))
	mBase = m.M
	goto L199
L201:
	;
	goto L202
L202:
	;
	v920 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 12, 4)))
	if v920 != 0 {
		goto L203
	} else {
		goto L204
	}
L203:
	;
	v922 = l0 + int32(788)
	goto L206
L204:
	;
	goto L205
L205:
	;
	goto L199
L206:
	;
	v925 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v922)), 0, 4)))
	v929 = base.AtomicRmwCmpxchg32(m, v922, int32(0), v925, v925+int32(1))
	if v925 != v929 {
		goto L206
	} else {
		goto L208
	}
L207:
	;
	F___wasilibc_futex_wake_wasix(m, v922, int32(1))
	mBase = m.M
	goto L205
L208:
	;
	goto L207
}
func F__ZN11TDC_element5flushEP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v46 int32
	_ = v46
	v4 = int32(0)
	F__ZN11TDC_element12flush_unusedEb(m, l0, l2)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		v9 = l0 + int32(400)
		v10 = F___pthread_mutex_lock(m, v9)
		mBase = m.M
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 4)))
		if v11 == int32(0) {
			v26 = v4
		} else {
			v16 = v11
			v17 = v4
			for {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4)))
				v21 = v17 + base.B2i32(v19 == l1)
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
				if v22 != 0 {
					v16 = v22
					v17 = v21
					continue
				} else {
					break
				}
				break
			}
			v26 = v21
		}
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
		if base.Ui32(v26) < base.Ui32(v28) {
			for {
				v38 = F___pthread_cond_timedwait(m, l0+int32(428), v9, int32(0))
				mBase = m.M
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
				if base.Ui32(v26) < base.Ui32(v39) {
					continue
				} else {
					break
				}
				break
			}
		} else {
		}
		v46 = F___pthread_mutex_unlock(m, v9)
		mBase = m.M
		return
	}
}
func F__ZN12TC_LOG_DUMMY5unlogEP3THDmy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	return int32(0)
}
func F__ZN12Value_source11Warn_filterC2EPK3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10447, 1))))
	v4 = int32(1)
	v5 = v3 ^ v4
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v5)
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10447, 1))))
	v9 = v7 ^ v4
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))) = uint8(v9)
	return l0
}
func F__ZN12recovery_mdlD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v43 int64
	_ = v43
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v62 int64
	_ = v62
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v5 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v7 = v5
	goto L4
L2:
	;
	goto L3
L3:
	;
	goto L9
L4:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
	F__Z11mdl_releaseP3THDP10MDL_ticket(m, v9, v10)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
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
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	if v15 != 0 {
		v7 = v15
		goto L4
	} else {
		goto L8
	}
L8:
	;
	goto L5
L9:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	F__Z22destroy_background_thdP3THD(m, v19)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v28 != 0 {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	m.ExcPending = 0
	m.G0 = v4
	F__ZSt9terminatev(m)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L6
	} else {
		goto L13
	}
L12:
	;
	goto L10
L13:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L14:
	;
	v30 = v28
	goto L17
L15:
	;
	goto L16
L16:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	if v48 != 0 {
		goto L24
	} else {
		goto L25
	}
L17:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	if v30 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	goto L16
L19:
	;
	if v32 != 0 {
		v30 = v32
		goto L17
	} else {
		goto L23
	}
L20:
	;
	F_dlfree(m, v30)
	mBase = m.M
	goto L19
L21:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v36 == int32(0) {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v40 = F_malloc_usable_size(m, v30)
	mBase = m.M
	v43 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v40))
	goto L20
L23:
	;
	goto L18
L24:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v48 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L25:
	;
	goto L26
L26:
	;
	return l0
L27:
	;
	goto L26
L28:
	;
	F_dlfree(m, v48)
	mBase = m.M
	goto L27
L29:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v55 == int32(0) {
		goto L28
	} else {
		goto L30
	}
L30:
	;
	v59 = F_malloc_usable_size(m, v48)
	mBase = m.M
	v62 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v59))
	goto L28
}
func F__ZN12set_var_user11light_checkEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 44, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32, int32, int32) int32)(m, v3, l1, int32(0))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__ZN12set_var_user6updateEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v5 = F__ZN22Item_func_set_user_var6updateEv(m, v4)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		if v5 != 0 {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 816, 4)))
			F_my_message(m, int32(1204), v12, int32(0))
			mBase = m.M
			v15 = m.ExcPending
			if v15 != 0 {
				return int32(0)
			} else {
				v17 = int32(-1)
				return v17
			}
		} else {
			v17 = int32(0)
			return v17
		}
	}
}
func F__ZN12sql_exchangeC2EPKcb13enum_filetype(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v22 int32
	_ = v22
	v3 = l2
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 29, 1))) = uint8(v3)
	v6 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))) = uint8(v6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l1
	v9 = int32(27473620)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(27473596)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l3
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(27473572)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v9
	if l3 != 0 {
		v22 = int32(27473644)
	} else {
		v22 = int32(27473548)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v22
	return l0
}
func F__ZN13JOIN_TAB_SCAN4openEv(m *base.Module, l0 int32) int32 {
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
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var __phi25 int32
	_ = __phi25
	var v26 int32
	_ = v26
	var __phi26 int32
	_ = __phi26
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int64
	_ = v101
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 64, 4)))
	if v10 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v22 = v9 - int32(824)
	if v20 != v22 {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v20 = v12
	goto L1
L3:
	;
	goto L4
L4:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 664, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 56, 4)))
	v20 = v14 + v15*int32(824)
	goto L1
L5:
	;
	__phi25 = v22
	__phi26 = v9
	v25 = __phi25
	v26 = __phi26
	goto L8
L6:
	;
	v92 = v9
	goto L7
L7:
	;
	v98 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v98)
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 80, 4)))
	v101 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 8))) = v101 + int64(1)
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v106 = F__Z21join_init_read_recordP13st_join_table(m, v105)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L19
	} else {
		goto L20
	}
L8:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26-int32(176))), 0, 4)))
	if v34 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v92 = v89
	goto L7
L10:
	;
	goto L9
L11:
	;
	v36 = v26 - int32(752)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	if v37 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 472, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26-int32(328))), 0, 4))) = v74
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 472, 4))) = int32(0)
	v79 = v25 - int32(824)
	if v79 != v20 {
		__phi25 = v79
		__phi26 = v25
		v25 = __phi25
		v26 = __phi26
		goto L8
	} else {
		goto L18
	}
L13:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
	if v40 == v41 {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v46 = v40
	goto L15
L15:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 472, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26-int32(328))), 0, 4))) = v54
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 472, 4))) = int32(0)
	v59 = v46 + int32(824)
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
	if v59 != v61 {
		v46 = v59
		goto L15
	} else {
		goto L17
	}
L16:
	;
	goto L12
L17:
	;
	goto L16
L18:
	;
	goto L10
L19:
	;
	return int32(0)
L20:
	;
	return v106
}
func F__ZN13PageConverterD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v30 int32
	_ = v30
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v53 int64
	_ = v53
	v6 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16859584)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1388, 4)))
	if v9 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	F__ZN5mtr_tD2Ev(m, l0-int32(-64))
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L10
	} else {
		goto L13
	}
L2:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	if v12 == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v16 = v12
	goto L4
L4:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	goto L6
L5:
	;
	goto L1
L6:
	;
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v9, v16)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	if v20 != 0 {
		v16 = v20
		goto L4
	} else {
		goto L12
	}
L8:
	;
	m.ExcPending = 0
	m.G0 = v6
	F__ZSt9terminatev(m)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L7
L10:
	;
	return int32(0)
L11:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L12:
	;
	goto L5
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16859464)
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v42 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	if v42 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L15:
	;
	goto L16
L16:
	;
	return l0
L17:
	;
	goto L16
L18:
	;
	F_dlfree(m, v42)
	mBase = m.M
	goto L17
L19:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v46 == int32(0) {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v50 = F_malloc_usable_size(m, v42)
	mBase = m.M
	v53 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v50))
	goto L18
}
func F__ZN13Sql_condition19copy_opt_attributesEPKS_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v306 int32
	_ = v306
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	if v6 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	if v36 != 0 {
		goto L16
	} else {
		goto L17
	}
L2:
	;
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 296, 4)))
	v10 = F_alloc_root(m, v7, v6+int32(1))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
	goto L1
L5:
	;
	return
L6:
	;
	if v10 == int32(0) {
		goto L1
	} else {
		goto L7
	}
L7:
	;
	if v6 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	base.MemoryCopy(m, v10, v14, v6)
	goto L10
L9:
	;
	goto L10
L10:
	;
	v17 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+v10)), 0, 1))) = uint8(v17)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))))
	if v20 == int32(1) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v23 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))) = uint8(v23)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	F_my_free(m, v25)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L5
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v19
	goto L1
L14:
	;
	goto L13
L15:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
	if v66 != 0 {
		goto L29
	} else {
		goto L30
	}
L16:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 296, 4)))
	v40 = F_alloc_root(m, v37, v36+int32(1))
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L5
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = int32(0)
	goto L15
L19:
	;
	if v40 == int32(0) {
		goto L15
	} else {
		goto L20
	}
L20:
	;
	if v36 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	base.MemoryCopy(m, v40, v44, v36)
	goto L23
L22:
	;
	goto L23
L23:
	;
	v47 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+v40)), 0, 1))) = uint8(v47)
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 1))))
	if v50 == int32(1) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v53 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 1))) = uint8(v53)
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	F_my_free(m, v55)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L5
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v36
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v36
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v40
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v49
	goto L15
L27:
	;
	goto L26
L28:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 100, 4)))
	if v96 != 0 {
		goto L42
	} else {
		goto L43
	}
L29:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 296, 4)))
	v70 = F_alloc_root(m, v67, v66+int32(1))
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L5
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(0)
	goto L28
L32:
	;
	if v70 == int32(0) {
		goto L28
	} else {
		goto L33
	}
L33:
	;
	if v66 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
	base.MemoryCopy(m, v70, v74, v66)
	goto L36
L35:
	;
	goto L36
L36:
	;
	v77 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v70)), 0, 1))) = uint8(v77)
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 1))))
	if v80 == int32(1) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v83 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 1))) = uint8(v83)
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	F_my_free(m, v85)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L5
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v66
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v66
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v70
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v79
	goto L28
L40:
	;
	goto L39
L41:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 124, 4)))
	if v126 != 0 {
		goto L55
	} else {
		goto L56
	}
L42:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 296, 4)))
	v100 = F_alloc_root(m, v97, v96+int32(1))
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L5
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = int32(0)
	goto L41
L45:
	;
	if v100 == int32(0) {
		goto L41
	} else {
		goto L46
	}
L46:
	;
	if v96 != 0 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
	base.MemoryCopy(m, v100, v104, v96)
	goto L49
L48:
	;
	goto L49
L49:
	;
	v107 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96+v100)), 0, 1))) = uint8(v107)
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 92, 4)))
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))))
	if v110 == int32(1) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v113 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v113)
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	F_my_free(m, v115)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L5
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v96
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v96
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v100
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v109
	goto L41
L53:
	;
	goto L52
L54:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	if v156 != 0 {
		goto L68
	} else {
		goto L69
	}
L55:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 296, 4)))
	v130 = F_alloc_root(m, v127, v126+int32(1))
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L5
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = int32(0)
	goto L54
L58:
	;
	if v130 == int32(0) {
		goto L54
	} else {
		goto L59
	}
L59:
	;
	if v126 != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 4)))
	base.MemoryCopy(m, v130, v134, v126)
	goto L62
L61:
	;
	goto L62
L62:
	;
	v137 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126+v130)), 0, 1))) = uint8(v137)
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 1))))
	if v140 == int32(1) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v143 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 1))) = uint8(v143)
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	F_my_free(m, v145)
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L5
	} else {
		goto L66
	}
L64:
	;
	goto L65
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v126
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = v126
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))) = v130
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v139
	goto L54
L66:
	;
	goto L65
L67:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 172, 4)))
	if v186 != 0 {
		goto L81
	} else {
		goto L82
	}
L68:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 296, 4)))
	v160 = F_alloc_root(m, v157, v156+int32(1))
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L5
	} else {
		goto L71
	}
L69:
	;
	goto L70
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = int32(0)
	goto L67
L71:
	;
	if v160 == int32(0) {
		goto L67
	} else {
		goto L72
	}
L72:
	;
	if v156 != 0 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 144, 4)))
	base.MemoryCopy(m, v160, v164, v156)
	goto L75
L74:
	;
	goto L75
L75:
	;
	v167 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156+v160)), 0, 1))) = uint8(v167)
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 140, 4)))
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 1))))
	if v170 == int32(1) {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v173 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 1))) = uint8(v173)
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	F_my_free(m, v175)
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L5
	} else {
		goto L79
	}
L77:
	;
	goto L78
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = v156
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = v156
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))) = v160
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v169
	goto L67
L79:
	;
	goto L78
L80:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 196, 4)))
	if v216 != 0 {
		goto L94
	} else {
		goto L95
	}
L81:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 296, 4)))
	v190 = F_alloc_root(m, v187, v186+int32(1))
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L5
	} else {
		goto L84
	}
L82:
	;
	goto L83
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = int32(0)
	goto L80
L84:
	;
	if v190 == int32(0) {
		goto L80
	} else {
		goto L85
	}
L85:
	;
	if v186 != 0 {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	base.MemoryCopy(m, v190, v194, v186)
	goto L88
L87:
	;
	goto L88
L88:
	;
	v197 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186+v190)), 0, 1))) = uint8(v197)
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 164, 4)))
	v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 1))))
	if v200 == int32(1) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v203 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 1))) = uint8(v203)
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	F_my_free(m, v205)
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L5
	} else {
		goto L92
	}
L90:
	;
	goto L91
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v186
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v186
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v190
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v199
	goto L80
L92:
	;
	goto L91
L93:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 220, 4)))
	if v246 != 0 {
		goto L107
	} else {
		goto L108
	}
L94:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 296, 4)))
	v220 = F_alloc_root(m, v217, v216+int32(1))
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L5
	} else {
		goto L97
	}
L95:
	;
	goto L96
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4))) = int32(0)
	goto L93
L97:
	;
	if v220 == int32(0) {
		goto L93
	} else {
		goto L98
	}
L98:
	;
	if v216 != 0 {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 192, 4)))
	base.MemoryCopy(m, v220, v224, v216)
	goto L101
L100:
	;
	goto L101
L101:
	;
	v227 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216+v220)), 0, 1))) = uint8(v227)
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 188, 4)))
	v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 1))))
	if v230 == int32(1) {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v233 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 1))) = uint8(v233)
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	F_my_free(m, v235)
	mBase = m.M
	v237 = m.ExcPending
	if v237 != 0 {
		goto L5
	} else {
		goto L105
	}
L103:
	;
	goto L104
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4))) = v216
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4))) = v216
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v220
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = v229
	goto L93
L105:
	;
	goto L104
L106:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 244, 4)))
	if v276 != 0 {
		goto L120
	} else {
		goto L121
	}
L107:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 296, 4)))
	v250 = F_alloc_root(m, v247, v246+int32(1))
	mBase = m.M
	v251 = m.ExcPending
	if v251 != 0 {
		goto L5
	} else {
		goto L110
	}
L108:
	;
	goto L109
L109:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4))) = int32(0)
	goto L106
L110:
	;
	if v250 == int32(0) {
		goto L106
	} else {
		goto L111
	}
L111:
	;
	if v246 != 0 {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 216, 4)))
	base.MemoryCopy(m, v250, v254, v246)
	goto L114
L113:
	;
	goto L114
L114:
	;
	v257 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246+v250)), 0, 1))) = uint8(v257)
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 212, 4)))
	v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 1))))
	if v260 == int32(1) {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v263 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 1))) = uint8(v263)
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4)))
	F_my_free(m, v265)
	mBase = m.M
	v267 = m.ExcPending
	if v267 != 0 {
		goto L5
	} else {
		goto L118
	}
L116:
	;
	goto L117
L117:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4))) = v246
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4))) = v246
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4))) = v250
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4))) = v259
	goto L106
L118:
	;
	goto L117
L119:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 260, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4))) = v306
	return
L120:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 296, 4)))
	v280 = F_alloc_root(m, v277, v276+int32(1))
	mBase = m.M
	v281 = m.ExcPending
	if v281 != 0 {
		goto L5
	} else {
		goto L123
	}
L121:
	;
	goto L122
L122:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 4))) = int32(0)
	goto L119
L123:
	;
	if v280 == int32(0) {
		goto L119
	} else {
		goto L124
	}
L124:
	;
	if v276 != 0 {
		goto L125
	} else {
		goto L126
	}
L125:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 240, 4)))
	base.MemoryCopy(m, v280, v284, v276)
	goto L127
L126:
	;
	goto L127
L127:
	;
	v287 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276+v280)), 0, 1))) = uint8(v287)
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 236, 4)))
	v290 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 1))))
	if v290 == int32(1) {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	v293 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 1))) = uint8(v293)
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4)))
	F_my_free(m, v295)
	mBase = m.M
	v297 = m.ExcPending
	if v297 != 0 {
		goto L5
	} else {
		goto L131
	}
L129:
	;
	goto L130
L130:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4))) = v276
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 4))) = v276
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4))) = v280
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 4))) = v289
	goto L119
L131:
	;
	goto L130
}
func F__ZN13cmp_item_real11store_valueEP4Item(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 float64
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 128, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) float64)(m, l1)
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return
	} else {
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v5
		v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v8)
		return
	}
}
func F__ZN14Dep_module_key24init_unbound_values_iterEPc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	v6 = (l1 + int32(7)) & int32(-8)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = v7
	return v6
}
func F__ZN14HA_CREATE_INFO36resolve_to_charset_collation_contextEP3THDRK48Lex_extended_charset_extended_collation_attrs_stS4_RK25Charset_collation_context(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int64
	_ = v25
	var v27 int64
	_ = v27
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	if v14 == int32(0) {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
		if v17 == int32(0) {
			v24 = l2
		} else {
			v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
			if v20 != 0 {
				v24 = l2
			} else {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
				if v21 == int32(0) {
					v24 = l3
				} else {
					v24 = l2
				}
			}
		}
	} else {
		v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		if v20 != 0 {
			v24 = l2
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
			if v21 == int32(0) {
				v24 = l3
			} else {
				v24 = l2
			}
		}
	}
	v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v25
	v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = v27
	v29 = int32(1)
	if base.I32_wrap_i64(v27)&v29 != 0 {
		if l1 != 0 {
			v39 = l1 + int32(180)
		} else {
			v39 = int32(0)
		}
		v42 = F__ZNK48Lex_extended_charset_extended_collation_attrs_st19resolved_to_contextEP8Sql_usedRK24Charset_collation_map_stRK25Charset_collation_context(m, v12, v39, l1+int32(2576), l4)
		mBase = m.M
		v45 = m.ExcPending
		if v45 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 4))) = v42
			if v42 == int32(0) {
				v67 = v29
				m.G0 = v12 + int32(16)
				return v67
			} else {
				v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
				if v50 != 0 {
					if l1 != 0 {
						v57 = l1 + int32(180)
					} else {
						v57 = int32(0)
					}
					v60 = F__ZNK48Lex_extended_charset_extended_collation_attrs_st19resolved_to_contextEP8Sql_usedRK24Charset_collation_map_stRK25Charset_collation_context(m, l3, v57, l1+int32(2576), l4)
					mBase = m.M
					v61 = m.ExcPending
					if v61 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v60
						if v60 != 0 {
							v67 = int32(0)
						} else {
							v67 = v29
						}
						m.G0 = v12 + int32(16)
						return v67
					}
				} else {
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
					if v51 != 0 {
						if l1 != 0 {
							v57 = l1 + int32(180)
						} else {
							v57 = int32(0)
						}
						v60 = F__ZNK48Lex_extended_charset_extended_collation_attrs_st19resolved_to_contextEP8Sql_usedRK24Charset_collation_map_stRK25Charset_collation_context(m, l3, v57, l1+int32(2576), l4)
						mBase = m.M
						v61 = m.ExcPending
						if v61 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v60
							if v60 != 0 {
								v67 = int32(0)
							} else {
								v67 = v29
							}
							m.G0 = v12 + int32(16)
							return v67
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
						v67 = int32(0)
						m.G0 = v12 + int32(16)
						return v67
					}
				}
			}
		}
	} else {
		if base.I32_wrap_i64(v25) != 0 {
			if l1 != 0 {
				v39 = l1 + int32(180)
			} else {
				v39 = int32(0)
			}
			v42 = F__ZNK48Lex_extended_charset_extended_collation_attrs_st19resolved_to_contextEP8Sql_usedRK24Charset_collation_map_stRK25Charset_collation_context(m, v12, v39, l1+int32(2576), l4)
			mBase = m.M
			v45 = m.ExcPending
			if v45 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 4))) = v42
				if v42 == int32(0) {
					v67 = v29
					m.G0 = v12 + int32(16)
					return v67
				} else {
					v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
					if v50 != 0 {
						if l1 != 0 {
							v57 = l1 + int32(180)
						} else {
							v57 = int32(0)
						}
						v60 = F__ZNK48Lex_extended_charset_extended_collation_attrs_st19resolved_to_contextEP8Sql_usedRK24Charset_collation_map_stRK25Charset_collation_context(m, l3, v57, l1+int32(2576), l4)
						mBase = m.M
						v61 = m.ExcPending
						if v61 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v60
							if v60 != 0 {
								v67 = int32(0)
							} else {
								v67 = v29
							}
							m.G0 = v12 + int32(16)
							return v67
						}
					} else {
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
						if v51 != 0 {
							if l1 != 0 {
								v57 = l1 + int32(180)
							} else {
								v57 = int32(0)
							}
							v60 = F__ZNK48Lex_extended_charset_extended_collation_attrs_st19resolved_to_contextEP8Sql_usedRK24Charset_collation_map_stRK25Charset_collation_context(m, l3, v57, l1+int32(2576), l4)
							mBase = m.M
							v61 = m.ExcPending
							if v61 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v60
								if v60 != 0 {
									v67 = int32(0)
								} else {
									v67 = v29
								}
								m.G0 = v12 + int32(16)
								return v67
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
							v67 = int32(0)
							m.G0 = v12 + int32(16)
							return v67
						}
					}
				}
			}
		} else {
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 4))) = v34
			v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
			if v50 != 0 {
				if l1 != 0 {
					v57 = l1 + int32(180)
				} else {
					v57 = int32(0)
				}
				v60 = F__ZNK48Lex_extended_charset_extended_collation_attrs_st19resolved_to_contextEP8Sql_usedRK24Charset_collation_map_stRK25Charset_collation_context(m, l3, v57, l1+int32(2576), l4)
				mBase = m.M
				v61 = m.ExcPending
				if v61 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v60
					if v60 != 0 {
						v67 = int32(0)
					} else {
						v67 = v29
					}
					m.G0 = v12 + int32(16)
					return v67
				}
			} else {
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
				if v51 != 0 {
					if l1 != 0 {
						v57 = l1 + int32(180)
					} else {
						v57 = int32(0)
					}
					v60 = F__ZNK48Lex_extended_charset_extended_collation_attrs_st19resolved_to_contextEP8Sql_usedRK24Charset_collation_map_stRK25Charset_collation_context(m, l3, v57, l1+int32(2576), l4)
					mBase = m.M
					v61 = m.ExcPending
					if v61 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v60
						if v60 != 0 {
							v67 = int32(0)
						} else {
							v67 = v29
						}
						m.G0 = v12 + int32(16)
						return v67
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
					v67 = int32(0)
					m.G0 = v12 + int32(16)
					return v67
				}
			}
		}
	}
}
func F__ZN14Mem_root_arrayIP10Item_paramLb1EE9push_backERKS1_(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v103 int32
	_ = v103
	var v112 int32
	_ = v112
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	v3 = int32(0)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v8 == v3 {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v13 = F_alloc_root(m, v11, int32(80))
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			if v13 == int32(0) {
				return int32(1)
			} else {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if v21 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(20)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v13
					v112 = v3
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v112 + int32(1)
					v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+v112<<(uint(int32(2))%32))), 0, 4))) = v123
					return int32(0)
				} else {
					v27 = int32(0)
					v30 = v3
					for {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v27)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+v13)), 0, 4))) = v35
						v40 = v30 + int32(1)
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						if base.Ui32(v40) < base.Ui32(v41) {
							v27 = v27 + int32(4)
							v30 = v40
							continue
						} else {
							break
						}
						break
					}
					v43 = int32(20)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v43
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v13
					if v41 == v43 {
						v58 = v43
						v63 = int32(40)
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v67 = F_alloc_root(m, v64, v58<<(uint(int32(3))%32))
						mBase = m.M
						v68 = m.ExcPending
						if v68 != 0 {
							return int32(0)
						} else {
							if v67 == int32(0) {
								return int32(1)
							} else {
								v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								if v73 == int32(0) {
									v103 = int32(0)
								} else {
									v77 = int32(0)
									v81 = v77
									v84 = v77
									for {
										v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+v81)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+v67)), 0, 4))) = v89
										v94 = v84 + int32(1)
										v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										if base.Ui32(v94) < base.Ui32(v95) {
											v81 = v81 + int32(4)
											v84 = v94
											continue
										} else {
											break
										}
										break
									}
									v103 = v95
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v63
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v67
								v112 = v103
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v112 + int32(1)
								v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+v112<<(uint(int32(2))%32))), 0, 4))) = v123
								return int32(0)
							}
						}
					} else {
						v112 = v41
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v112 + int32(1)
						v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+v112<<(uint(int32(2))%32))), 0, 4))) = v123
						return int32(0)
					}
				}
			}
		}
	} else {
		v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v50 != v8 {
			v112 = v50
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v112 + int32(1)
			v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+v112<<(uint(int32(2))%32))), 0, 4))) = v123
			return int32(0)
		} else {
			if v8 <= int32(0) {
				v112 = v8
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v112 + int32(1)
				v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+v112<<(uint(int32(2))%32))), 0, 4))) = v123
				return int32(0)
			} else {
				v58 = v8
				v63 = v8 << (uint(int32(1)) % 32)
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v67 = F_alloc_root(m, v64, v58<<(uint(int32(3))%32))
				mBase = m.M
				v68 = m.ExcPending
				if v68 != 0 {
					return int32(0)
				} else {
					if v67 == int32(0) {
						return int32(1)
					} else {
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						if v73 == int32(0) {
							v103 = int32(0)
						} else {
							v77 = int32(0)
							v81 = v77
							v84 = v77
							for {
								v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+v81)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+v67)), 0, 4))) = v89
								v94 = v84 + int32(1)
								v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								if base.Ui32(v94) < base.Ui32(v95) {
									v81 = v81 + int32(4)
									v84 = v94
									continue
								} else {
									break
								}
								break
							}
							v103 = v95
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v63
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v67
						v112 = v103
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v112 + int32(1)
						v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+v112<<(uint(int32(2))%32))), 0, 4))) = v123
						return int32(0)
					}
				}
			}
		}
	}
}
func F__ZN14QUICK_SELECT_I12is_keys_usedEPK9st_bitmap(m *base.Module, l0 int32, l1 int32) int32 {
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
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v5 = F__Z11is_key_usedP5TABLEjPK9st_bitmap(m, v3, v4, l1)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZN15Grant_privilege15set_object_nameEP3THDRK17Grant_object_nameP13st_select_lex11privilege_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	mBase := m.M
	_ = mBase
	var v8 int64
	_ = v8
	var v10 int32
	_ = v10
	var v13 int64
	_ = v13
	var v15 int32
	_ = v15
	var v20 int64
	_ = v20
	var v22 int64
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int64
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 8))) = v8
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))))
	if v10 == int32(0) {
		v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
		v22 = v13
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
		if base.Ui32(int32(3)) < base.Ui32(v15) {
			v22 = int64(0)
		} else {
			v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15<<(uint(int32(3))%32))), 16786480, 8)))
			v22 = v20
		}
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = v22 | l4
	v25 = int32(0)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	switch v26 {
	case 0, 1, 2:
		if v10 != 0 {
			v53 = v25
			return v53
		} else {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			if v27 == int32(0) {
				v53 = v25
				return v53
			} else {
				v31 = int32(0)
				F_my_error(m, int32(1144), v31, v31)
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return int32(0)
				} else {
					return int32(1)
				}
			}
		}
	case 3:
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
		v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 8))) = v40
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
		v43 = int32(0)
		v49 = F__ZN13st_select_lex17add_table_to_listEP3THDP11Table_identPK25st_mysql_const_lex_stringm13thr_lock_type13enum_mdl_typeP4ListI10Index_hintEPS9_I6StringEP19st_mysql_lex_string(m, l3, l1, v42, v43, int32(1), v43, int32(3), v43, v43)
		mBase = m.M
		v50 = m.ExcPending
		if v50 != 0 {
			return int32(0)
		} else {
			v53 = base.B2i32(v49 == int32(0))
			return v53
		}
	default:
		v53 = v25
		return v53
	}
}
func F__ZN15Json_schema_not14handle_keywordEP3THDP11st_mem_rootP16st_json_engine_tPKcS7_P4ListI19Json_schema_keywordE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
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
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = int32(1)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	if v13 != v12 {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v17
		F_my_error(m, int32(4193), int32(0), v10)
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			v58 = v12
			m.G0 = v10 + int32(16)
			return v58
		}
	} else {
		v26 = l0 + int32(56)
		v27 = F__Z32create_object_and_handle_keywordP3THDP11st_mem_rootP16st_json_engine_tP4ListI19Json_schema_keywordES8_(m, l1, l2, l3, v26, l6)
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return int32(0)
		} else {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v31 = F_alloc_root(m, v29, int32(8))
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				m.ExcPending = 0
				m.G0 = v10
				F__ZSt9terminatev(m)
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v31 == int32(0) {
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4))) = int32(0)
					v58 = v27
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4))) = v26
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(18586424)
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = v31
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v50
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v52 + int32(1)
					v58 = v27
				}
				m.G0 = v10 + int32(16)
				return v58
			}
		}
	}
}
func F__ZN15Lex_select_lock6set_toEP13st_select_lex(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int64
	_ = v19
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v41 int32
	_ = v41
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v11&int32(1) != 0 {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
		if v14 == int32(0) {
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4058, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4058, 4))) = v51 & int32(-2049)
			v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
			v57 = v55 & int32(2)
			if v55&int32(8) != 0 {
				if v57 != 0 {
					v62 = int32(12)
				} else {
					v62 = int32(2)
				}
				v66 = v62
			} else {
				if v57 != 0 {
					v65 = int32(13)
				} else {
					v65 = int32(4)
				}
				v66 = v65
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 676, 4))) = v66
			v68 = int32(2)
			v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
			if v70&v68 != 0 {
				v73 = v68
			} else {
				v73 = int32(1)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 580, 4))) = v73
			v75 = int32(0)
			v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
			v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 496, 4)))
			if int32(base.Ui32(v76&int32(8))>>(uint(int32(3))%32)) != 0 {
				v88 = int32(1048576)
			} else {
				v88 = v75
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 496, 4))) = v83&int32(-1048577) | v88
			v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 324, 4)))
			if v91 != 0 {
				if int32(6) < v66 {
					v96 = int32(4)
				} else {
					v96 = int32(3)
				}
				v100 = v91
				for {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 556, 4))) = v66
					v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 496, 4)))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 578, 1))) = uint8(v75)
					v109 = int32(base.Ui32(v104)>>(uint(int32(20))%32)) & int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 581, 1))) = uint8(v109)
					v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 24, 4)))
					if v111 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 756, 4))) = v96
					} else {
					}
					v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
					if v113 != 0 {
						v100 = v113
						continue
					} else {
						break
					}
					break
				}
			} else {
			}
			m.G0 = v9 + int32(16)
			return
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1432, 4)))
			if l1 != v17 {
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4058, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4058, 4))) = v51 & int32(-2049)
				v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
				v57 = v55 & int32(2)
				if v55&int32(8) != 0 {
					if v57 != 0 {
						v62 = int32(12)
					} else {
						v62 = int32(2)
					}
					v66 = v62
				} else {
					if v57 != 0 {
						v65 = int32(13)
					} else {
						v65 = int32(4)
					}
					v66 = v65
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 676, 4))) = v66
				v68 = int32(2)
				v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
				if v70&v68 != 0 {
					v73 = v68
				} else {
					v73 = int32(1)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 580, 4))) = v73
				v75 = int32(0)
				v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
				v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 496, 4)))
				if int32(base.Ui32(v76&int32(8))>>(uint(int32(3))%32)) != 0 {
					v88 = int32(1048576)
				} else {
					v88 = v75
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 496, 4))) = v83&int32(-1048577) | v88
				v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 324, 4)))
				if v91 != 0 {
					if int32(6) < v66 {
						v96 = int32(4)
					} else {
						v96 = int32(3)
					}
					v100 = v91
					for {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 556, 4))) = v66
						v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 496, 4)))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 578, 1))) = uint8(v75)
						v109 = int32(base.Ui32(v104)>>(uint(int32(20))%32)) & int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 581, 1))) = uint8(v109)
						v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 24, 4)))
						if v111 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 756, 4))) = v96
						} else {
						}
						v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
						if v113 != 0 {
							v100 = v113
							continue
						} else {
							break
						}
						break
					}
				} else {
				}
				m.G0 = v9 + int32(16)
				return
			} else {
				v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = v19
				if v19&int64(1) == int64(0) {
					m.G0 = v9 + int32(16)
					return
				} else {
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
					v27 = v25
					for {
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
						if v32 != 0 {
							v27 = v32
							continue
						} else {
							break
						}
						break
					}
					v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 496, 1))))
					if v33&int32(32) == int32(0) {
						F__ZN15Lex_select_lock6set_toEP13st_select_lex(m, v9+int32(8), v27)
						mBase = m.M
						v41 = m.ExcPending
						if v41 != 0 {
							return
						} else {
							m.G0 = v9 + int32(16)
							return
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = int32(8464453)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(8470378)
						F_my_error(m, int32(1221), int32(0), v9)
						mBase = m.M
						v49 = m.ExcPending
						if v49 != 0 {
							return
						} else {
							m.G0 = v9 + int32(16)
							return
						}
					}
				}
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 580, 4))) = int32(0)
		m.G0 = v9 + int32(16)
		return
	}
}
func F__ZN15Load_data_param16add_outvar_fieldEP3THDPK5Field(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int64
	_ = v9
	var v10 int64
	_ = v10
	var v11 int64
	_ = v11
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 1))))
	if v3&int32(16) != 0 {
		v6 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 17, 1))) = uint8(v6)
		v10 = int64(256)
	} else {
		v9 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 92, 4))))
		v10 = v9
	}
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v10 + v11
	return int32(0)
}
func F__ZN15Opt_trace_startD2Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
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
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v53 int64
	_ = v53
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v79 int64
	_ = v79
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	v7 = m.G0
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 4)))
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
	if v10 == int32(1) {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
		F__ZN11Json_writer9end_arrayEv(m, v13)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			m.ExcPending = 0
			m.G0 = v7
			F__ZSt9terminatev(m)
			mBase = m.M
			v114 = m.ExcPending
			if v114 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			F__ZN11Json_writer10end_objectEv(m, v13)
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v114 = m.ExcPending
				if v114 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v18 = m.G0
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v21 = v19 + int32(28)
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 28, 4)))
				if v22 != 0 {
					v23 = F_insert_dynamic(m, v19, v21)
					mBase = m.M
					v24 = m.ExcPending
					if v24 != 0 {
						m.ExcPending = 0
						m.G0 = v7
						F__ZSt9terminatev(m)
						mBase = m.M
						v114 = m.ExcPending
						if v114 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
						switch v25 {
						case 0:
							return
						case 1:
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(0)
							return
						default:
							v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
							v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
							if v27 != 0 {
								v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 28, 4)))
								if v28 != 0 {
									v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 124, 1))))
									if v29 == int32(1) {
										v32 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 124, 1))) = uint8(v32)
										v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 108, 4)))
										F_my_free(m, v34)
										mBase = m.M
										v36 = m.ExcPending
										if v36 != 0 {
											m.ExcPending = 0
											m.G0 = v18
											F__ZSt9terminatev(m)
											mBase = m.M
											v42 = m.ExcPending
											if v42 != 0 {
												m.ExcPending = 0
												m.G0 = v7
												F__ZSt9terminatev(m)
												mBase = m.M
												v114 = m.ExcPending
												if v114 != 0 {
													return
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											if v28 == int32(0) {
											} else {
												v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
												if v46 == int32(0) {
												} else {
													v50 = F_malloc_usable_size(m, v28)
													mBase = m.M
													v53 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v50))
												}
											}
											F_dlfree(m, v28)
											mBase = m.M
											v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 1))))
											if v55 == int32(1) {
												v58 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 1))) = uint8(v58)
												v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
												F_my_free(m, v60)
												mBase = m.M
												v62 = m.ExcPending
												if v62 != 0 {
													m.ExcPending = 0
													m.G0 = v18
													F__ZSt9terminatev(m)
													mBase = m.M
													v68 = m.ExcPending
													if v68 != 0 {
														m.ExcPending = 0
														m.G0 = v7
														F__ZSt9terminatev(m)
														mBase = m.M
														v114 = m.ExcPending
														if v114 != 0 {
															return
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													if v27 == int32(0) {
													} else {
														v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
														if v72 == int32(0) {
														} else {
															v76 = F_malloc_usable_size(m, v27)
															mBase = m.M
															v79 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v76))
														}
													}
													F_dlfree(m, v27)
													mBase = m.M
													v82 = int32(0)
													v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
													v87 = v85 - int32(1)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v87
													v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4)))
													v91 = (v87 - v82) * v90
													if v91 != 0 {
														v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
														v94 = v92 + v82*v90
														base.MemoryCopy(m, v94, v94+v90, v91)
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(0)
													return
												}
											} else {
												if v27 == int32(0) {
												} else {
													v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
													if v72 == int32(0) {
													} else {
														v76 = F_malloc_usable_size(m, v27)
														mBase = m.M
														v79 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v76))
													}
												}
												F_dlfree(m, v27)
												mBase = m.M
												v82 = int32(0)
												v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
												v87 = v85 - int32(1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v87
												v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4)))
												v91 = (v87 - v82) * v90
												if v91 != 0 {
													v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
													v94 = v92 + v82*v90
													base.MemoryCopy(m, v94, v94+v90, v91)
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(0)
												return
											}
										}
									} else {
										if v28 == int32(0) {
										} else {
											v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
											if v46 == int32(0) {
											} else {
												v50 = F_malloc_usable_size(m, v28)
												mBase = m.M
												v53 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v50))
											}
										}
										F_dlfree(m, v28)
										mBase = m.M
										v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 1))))
										if v55 == int32(1) {
											v58 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 1))) = uint8(v58)
											v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
											F_my_free(m, v60)
											mBase = m.M
											v62 = m.ExcPending
											if v62 != 0 {
												m.ExcPending = 0
												m.G0 = v18
												F__ZSt9terminatev(m)
												mBase = m.M
												v68 = m.ExcPending
												if v68 != 0 {
													m.ExcPending = 0
													m.G0 = v7
													F__ZSt9terminatev(m)
													mBase = m.M
													v114 = m.ExcPending
													if v114 != 0 {
														return
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												if v27 == int32(0) {
												} else {
													v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
													if v72 == int32(0) {
													} else {
														v76 = F_malloc_usable_size(m, v27)
														mBase = m.M
														v79 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v76))
													}
												}
												F_dlfree(m, v27)
												mBase = m.M
												v82 = int32(0)
												v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
												v87 = v85 - int32(1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v87
												v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4)))
												v91 = (v87 - v82) * v90
												if v91 != 0 {
													v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
													v94 = v92 + v82*v90
													base.MemoryCopy(m, v94, v94+v90, v91)
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(0)
												return
											}
										} else {
											if v27 == int32(0) {
											} else {
												v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
												if v72 == int32(0) {
												} else {
													v76 = F_malloc_usable_size(m, v27)
													mBase = m.M
													v79 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v76))
												}
											}
											F_dlfree(m, v27)
											mBase = m.M
											v82 = int32(0)
											v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
											v87 = v85 - int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v87
											v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4)))
											v91 = (v87 - v82) * v90
											if v91 != 0 {
												v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
												v94 = v92 + v82*v90
												base.MemoryCopy(m, v94, v94+v90, v91)
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(0)
											return
										}
									}
								} else {
									v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 1))))
									if v55 == int32(1) {
										v58 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 1))) = uint8(v58)
										v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
										F_my_free(m, v60)
										mBase = m.M
										v62 = m.ExcPending
										if v62 != 0 {
											m.ExcPending = 0
											m.G0 = v18
											F__ZSt9terminatev(m)
											mBase = m.M
											v68 = m.ExcPending
											if v68 != 0 {
												m.ExcPending = 0
												m.G0 = v7
												F__ZSt9terminatev(m)
												mBase = m.M
												v114 = m.ExcPending
												if v114 != 0 {
													return
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											if v27 == int32(0) {
											} else {
												v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
												if v72 == int32(0) {
												} else {
													v76 = F_malloc_usable_size(m, v27)
													mBase = m.M
													v79 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v76))
												}
											}
											F_dlfree(m, v27)
											mBase = m.M
											v82 = int32(0)
											v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
											v87 = v85 - int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v87
											v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4)))
											v91 = (v87 - v82) * v90
											if v91 != 0 {
												v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
												v94 = v92 + v82*v90
												base.MemoryCopy(m, v94, v94+v90, v91)
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(0)
											return
										}
									} else {
										if v27 == int32(0) {
										} else {
											v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
											if v72 == int32(0) {
											} else {
												v76 = F_malloc_usable_size(m, v27)
												mBase = m.M
												v79 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v76))
											}
										}
										F_dlfree(m, v27)
										mBase = m.M
										v82 = int32(0)
										v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
										v87 = v85 - int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v87
										v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4)))
										v91 = (v87 - v82) * v90
										if v91 != 0 {
											v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
											v94 = v92 + v82*v90
											base.MemoryCopy(m, v94, v94+v90, v91)
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(0)
										return
									}
								}
							} else {
								v82 = int32(0)
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
								v87 = v85 - int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v87
								v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4)))
								v91 = (v87 - v82) * v90
								if v91 != 0 {
									v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
									v94 = v92 + v82*v90
									base.MemoryCopy(m, v94, v94+v90, v91)
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(0)
								return
							}
						}
					}
				} else {
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
					switch v25 {
					case 0:
						return
					case 1:
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(0)
						return
					default:
						v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
						if v27 != 0 {
							v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 28, 4)))
							if v28 != 0 {
								v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 124, 1))))
								if v29 == int32(1) {
									v32 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 124, 1))) = uint8(v32)
									v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 108, 4)))
									F_my_free(m, v34)
									mBase = m.M
									v36 = m.ExcPending
									if v36 != 0 {
										m.ExcPending = 0
										m.G0 = v18
										F__ZSt9terminatev(m)
										mBase = m.M
										v42 = m.ExcPending
										if v42 != 0 {
											m.ExcPending = 0
											m.G0 = v7
											F__ZSt9terminatev(m)
											mBase = m.M
											v114 = m.ExcPending
											if v114 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										if v28 == int32(0) {
										} else {
											v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
											if v46 == int32(0) {
											} else {
												v50 = F_malloc_usable_size(m, v28)
												mBase = m.M
												v53 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v50))
											}
										}
										F_dlfree(m, v28)
										mBase = m.M
										v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 1))))
										if v55 == int32(1) {
											v58 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 1))) = uint8(v58)
											v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
											F_my_free(m, v60)
											mBase = m.M
											v62 = m.ExcPending
											if v62 != 0 {
												m.ExcPending = 0
												m.G0 = v18
												F__ZSt9terminatev(m)
												mBase = m.M
												v68 = m.ExcPending
												if v68 != 0 {
													m.ExcPending = 0
													m.G0 = v7
													F__ZSt9terminatev(m)
													mBase = m.M
													v114 = m.ExcPending
													if v114 != 0 {
														return
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												if v27 == int32(0) {
												} else {
													v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
													if v72 == int32(0) {
													} else {
														v76 = F_malloc_usable_size(m, v27)
														mBase = m.M
														v79 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v76))
													}
												}
												F_dlfree(m, v27)
												mBase = m.M
												v82 = int32(0)
												v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
												v87 = v85 - int32(1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v87
												v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4)))
												v91 = (v87 - v82) * v90
												if v91 != 0 {
													v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
													v94 = v92 + v82*v90
													base.MemoryCopy(m, v94, v94+v90, v91)
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(0)
												return
											}
										} else {
											if v27 == int32(0) {
											} else {
												v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
												if v72 == int32(0) {
												} else {
													v76 = F_malloc_usable_size(m, v27)
													mBase = m.M
													v79 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v76))
												}
											}
											F_dlfree(m, v27)
											mBase = m.M
											v82 = int32(0)
											v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
											v87 = v85 - int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v87
											v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4)))
											v91 = (v87 - v82) * v90
											if v91 != 0 {
												v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
												v94 = v92 + v82*v90
												base.MemoryCopy(m, v94, v94+v90, v91)
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(0)
											return
										}
									}
								} else {
									if v28 == int32(0) {
									} else {
										v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
										if v46 == int32(0) {
										} else {
											v50 = F_malloc_usable_size(m, v28)
											mBase = m.M
											v53 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v50))
										}
									}
									F_dlfree(m, v28)
									mBase = m.M
									v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 1))))
									if v55 == int32(1) {
										v58 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 1))) = uint8(v58)
										v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
										F_my_free(m, v60)
										mBase = m.M
										v62 = m.ExcPending
										if v62 != 0 {
											m.ExcPending = 0
											m.G0 = v18
											F__ZSt9terminatev(m)
											mBase = m.M
											v68 = m.ExcPending
											if v68 != 0 {
												m.ExcPending = 0
												m.G0 = v7
												F__ZSt9terminatev(m)
												mBase = m.M
												v114 = m.ExcPending
												if v114 != 0 {
													return
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											if v27 == int32(0) {
											} else {
												v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
												if v72 == int32(0) {
												} else {
													v76 = F_malloc_usable_size(m, v27)
													mBase = m.M
													v79 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v76))
												}
											}
											F_dlfree(m, v27)
											mBase = m.M
											v82 = int32(0)
											v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
											v87 = v85 - int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v87
											v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4)))
											v91 = (v87 - v82) * v90
											if v91 != 0 {
												v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
												v94 = v92 + v82*v90
												base.MemoryCopy(m, v94, v94+v90, v91)
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(0)
											return
										}
									} else {
										if v27 == int32(0) {
										} else {
											v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
											if v72 == int32(0) {
											} else {
												v76 = F_malloc_usable_size(m, v27)
												mBase = m.M
												v79 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v76))
											}
										}
										F_dlfree(m, v27)
										mBase = m.M
										v82 = int32(0)
										v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
										v87 = v85 - int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v87
										v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4)))
										v91 = (v87 - v82) * v90
										if v91 != 0 {
											v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
											v94 = v92 + v82*v90
											base.MemoryCopy(m, v94, v94+v90, v91)
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(0)
										return
									}
								}
							} else {
								v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 1))))
								if v55 == int32(1) {
									v58 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 1))) = uint8(v58)
									v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
									F_my_free(m, v60)
									mBase = m.M
									v62 = m.ExcPending
									if v62 != 0 {
										m.ExcPending = 0
										m.G0 = v18
										F__ZSt9terminatev(m)
										mBase = m.M
										v68 = m.ExcPending
										if v68 != 0 {
											m.ExcPending = 0
											m.G0 = v7
											F__ZSt9terminatev(m)
											mBase = m.M
											v114 = m.ExcPending
											if v114 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										if v27 == int32(0) {
										} else {
											v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
											if v72 == int32(0) {
											} else {
												v76 = F_malloc_usable_size(m, v27)
												mBase = m.M
												v79 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v76))
											}
										}
										F_dlfree(m, v27)
										mBase = m.M
										v82 = int32(0)
										v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
										v87 = v85 - int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v87
										v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4)))
										v91 = (v87 - v82) * v90
										if v91 != 0 {
											v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
											v94 = v92 + v82*v90
											base.MemoryCopy(m, v94, v94+v90, v91)
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(0)
										return
									}
								} else {
									if v27 == int32(0) {
									} else {
										v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
										if v72 == int32(0) {
										} else {
											v76 = F_malloc_usable_size(m, v27)
											mBase = m.M
											v79 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v76))
										}
									}
									F_dlfree(m, v27)
									mBase = m.M
									v82 = int32(0)
									v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
									v87 = v85 - int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v87
									v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4)))
									v91 = (v87 - v82) * v90
									if v91 != 0 {
										v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
										v94 = v92 + v82*v90
										base.MemoryCopy(m, v94, v94+v90, v91)
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(0)
									return
								}
							}
						} else {
							v82 = int32(0)
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
							v87 = v85 - int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v87
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4)))
							v91 = (v87 - v82) * v90
							if v91 != 0 {
								v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
								v94 = v92 + v82*v90
								base.MemoryCopy(m, v94, v94+v90, v91)
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(0)
							return
						}
					}
				}
			}
		}
	} else {
		if v9 == int32(0) {
		} else {
			v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4)))
			if v117 == int32(0) {
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = v117 - int32(1)
			}
		}
		return
	}
}
func F__ZN15binlog_recovery23update_page_from_recordEtPKhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v42 int64
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v59 int64
	_ = v59
	var v60 int32
	_ = v60
	var v62 int64
	_ = v62
	var v69 int64
	_ = v69
	var v72 int64
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int64
	_ = v80
	var v86 int32
	_ = v86
	var v89 int64
	_ = v89
	var v92 int64
	_ = v92
	var v93 int64
	_ = v93
	var v97 int32
	_ = v97
	var v99 int64
	_ = v99
	var v100 int64
	_ = v100
	var v102 int64
	_ = v102
	var v107 int64
	_ = v107
	var v114 int64
	_ = v114
	var v115 int64
	_ = v115
	var v120 int64
	_ = v120
	var v127 int64
	_ = v127
	var v128 int64
	_ = v128
	var v133 int64
	_ = v133
	var v140 int64
	_ = v140
	var v141 int64
	_ = v141
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v148 int64
	_ = v148
	var v151 int32
	_ = v151
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v206 int32
	_ = v206
	var v212 int32
	_ = v212
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v225 int32
	_ = v225
	var v230 int32
	_ = v230
	var v236 int32
	_ = v236
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v249 int32
	_ = v249
	var v254 int32
	_ = v254
	var v260 int32
	_ = v260
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v277 int32
	_ = v277
	var v278 int64
	_ = v278
	var v279 int32
	_ = v279
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v324 int32
	_ = v324
	var v329 int32
	_ = v329
	var v335 int32
	_ = v335
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v352 int32
	_ = v352
	var v353 int64
	_ = v353
	var v359 int32
	_ = v359
	var v362 int32
	_ = v362
	var v365 int64
	_ = v365
	var v366 int32
	_ = v366
	var v368 int64
	_ = v368
	var v375 int64
	_ = v375
	var v378 int64
	_ = v378
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v386 int64
	_ = v386
	var v392 int32
	_ = v392
	var v395 int64
	_ = v395
	var v398 int64
	_ = v398
	var v399 int64
	_ = v399
	var v403 int32
	_ = v403
	var v405 int64
	_ = v405
	var v406 int64
	_ = v406
	var v408 int64
	_ = v408
	var v413 int64
	_ = v413
	var v420 int64
	_ = v420
	var v421 int64
	_ = v421
	var v426 int64
	_ = v426
	var v433 int64
	_ = v433
	var v434 int64
	_ = v434
	var v439 int64
	_ = v439
	var v446 int64
	_ = v446
	var v447 int64
	_ = v447
	var v449 int32
	_ = v449
	var v454 int64
	_ = v454
	var v462 int32
	_ = v462
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v471 int64
	_ = v471
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v480 int32
	_ = v480
	var v484 int64
	_ = v484
	var v490 int32
	_ = v490
	var v492 int32
	_ = v492
	var v496 int64
	_ = v496
	var v498 int64
	_ = v498
	var v506 int32
	_ = v506
	var v516 int32
	_ = v516
	var v522 int32
	_ = v522
	var v529 int32
	_ = v529
	v7 = m.G0
	v9 = v7 - int32(112)
	m.G0 = v9
	if l2 != 0 {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614664, 0, 4)))
		base.MemoryCopy(m, v12+l0, l1, l2)
	} else {
	}
	if l0 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614716, 0, 4))) = l0 + l2
		v529 = int32(0)
		m.G0 = v9 + int32(112)
		return v529
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614712, 0, 4)))
		if v16 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614716, 0, 4))) = l0 + l2
			v529 = int32(0)
			m.G0 = v9 + int32(112)
			return v529
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739268, 0, 4)))
			v21 = v18 - l2 - int32(4)
			if v21 != 0 {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614664, 0, 4)))
				base.MemoryFill(m, v23+l2, int32(0), v21)
			} else {
			}
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739268, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614716, 0, 4))) = v29 - int32(4)
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614664, 0, 4)))
			v42 = base.I64_extend_i32_u(int32(-1))
			v43 = v35 + int32(508)
			v47 = (v35 + int32(15)) & int32(-16)
			if base.Ui32(v43) < base.Ui32(v47) {
				v147 = v35
				v148 = v42
			} else {
				if v35 == v47 {
					v147 = v35
					v148 = v42
				} else {
					v50 = int32(0)
					v53 = (v50 - v35) & int32(3)
					if v53 == v50 {
						v77 = v35
						v80 = v42
					} else {
						v56 = v35
						v59 = v42
						v60 = v53
						for {
							v62 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 1))))
							v69 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v62^v59&int64(255))<<(uint(int32(2))%32))), 16323072, 4))))
							v72 = v69 ^ int64(base.Ui64(v59)>>(uint(int64(8))%64))
							v73 = int32(1)
							v74 = v56 + v73
							v76 = v60 - v73
							if v76 != 0 {
								v56 = v74
								v59 = v72
								v60 = v76
								continue
							} else {
								break
							}
							break
						}
						v77 = v74
						v80 = v72
					}
					if base.Ui32(int32(-4)) < base.Ui32(v35-v47) {
						v147 = v47
						v148 = v80
					} else {
						v86 = v77
						v89 = v80
						for {
							v92 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))))
							v93 = int64(255)
							v97 = int32(2)
							v99 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v92^v89&v93)<<(uint(v97)%32))), 16323072, 4))))
							v100 = int64(8)
							v102 = v99 ^ int64(base.Ui64(v89)>>(uint(v100)%64))
							v107 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(1))), 0, 1))))
							v114 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v107^v102&v93)<<(uint(v97)%32))), 16323072, 4))))
							v115 = int64(base.Ui64(v102)>>(uint(v100)%64)) ^ v114
							v120 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+v97)), 0, 1))))
							v127 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v120^v115&v93)<<(uint(v97)%32))), 16323072, 4))))
							v128 = int64(base.Ui64(v115)>>(uint(v100)%64)) ^ v127
							v133 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(3))), 0, 1))))
							v140 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v133^v128&v93)<<(uint(v97)%32))), 16323072, 4))))
							v141 = int64(base.Ui64(v128)>>(uint(v100)%64)) ^ v140
							v143 = v86 + int32(4)
							if v143 != v47 {
								v86 = v143
								v89 = v141
								continue
							} else {
								break
							}
							break
						}
						v147 = v47
						v148 = v141
					}
				}
			}
			v151 = v43 - v147
			if int32(16) <= v151 {
				v156 = base.I32_wrap_i64(v148)
				v158 = v147
				v160 = v43 - v147
				for {
					v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158+int32(12))), 0, 4)))
					v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158+int32(8))), 0, 4)))
					v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158+int32(4))), 0, 4)))
					v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 4)))
					v172 = v171 ^ v156
					v173 = int32(6)
					v175 = int32(1020)
					v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v172)>>(uint(v173)%32))&v175)), 16325120, 4)))
					v178 = int32(255)
					v180 = int32(2)
					v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172&v178<<(uint(v180)%32))), 16324096, 4)))
					v184 = int32(14)
					v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v172)>>(uint(v184)%32))&v175)), 16326144, 4)))
					v190 = int32(22)
					v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v172)>>(uint(v190)%32))&v175)), 16323072, 4)))
					v196 = v170 ^ (v177 ^ v182 ^ v188 ^ v194)
					v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v196)>>(uint(v173)%32))&v175)), 16325120, 4)))
					v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196&v178<<(uint(v180)%32))), 16324096, 4)))
					v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v196)>>(uint(v184)%32))&v175)), 16326144, 4)))
					v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v196)>>(uint(v190)%32))&v175)), 16323072, 4)))
					v220 = v167 ^ (v201 ^ v206 ^ v212 ^ v218)
					v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v220)>>(uint(v173)%32))&v175)), 16325120, 4)))
					v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220&v178<<(uint(v180)%32))), 16324096, 4)))
					v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v220)>>(uint(v184)%32))&v175)), 16326144, 4)))
					v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v220)>>(uint(v190)%32))&v175)), 16323072, 4)))
					v244 = v164 ^ (v225 ^ v230 ^ v236 ^ v242)
					v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v244)>>(uint(v173)%32))&v175)), 16325120, 4)))
					v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244&v178<<(uint(v180)%32))), 16324096, 4)))
					v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v244)>>(uint(v184)%32))&v175)), 16326144, 4)))
					v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v244)>>(uint(v190)%32))&v175)), 16323072, 4)))
					v267 = v249 ^ v254 ^ v260 ^ v266
					v268 = int32(16)
					v269 = v158 + v268
					v271 = v160 - v268
					if int32(15) < v271 {
						v156 = v267
						v158 = v269
						v160 = v271
						continue
					} else {
						break
					}
					break
				}
				v277 = v269
				v278 = base.I64_extend_i32_u(v267)
				v279 = v271
			} else {
				v277 = v147
				v278 = v148
				v279 = v151
			}
			if int32(8) <= v279 {
				v285 = base.I32_wrap_i64(v278)
				v287 = v277
				v289 = v43 - v277
				for {
					v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287+int32(4))), 0, 4)))
					v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 4)))
					v295 = v294 ^ v285
					v296 = int32(6)
					v298 = int32(1020)
					v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v295)>>(uint(v296)%32))&v298)), 16325120, 4)))
					v301 = int32(255)
					v303 = int32(2)
					v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295&v301<<(uint(v303)%32))), 16324096, 4)))
					v307 = int32(14)
					v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v295)>>(uint(v307)%32))&v298)), 16326144, 4)))
					v313 = int32(22)
					v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v295)>>(uint(v313)%32))&v298)), 16323072, 4)))
					v319 = v293 ^ (v300 ^ v305 ^ v311 ^ v317)
					v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v319)>>(uint(v296)%32))&v298)), 16325120, 4)))
					v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319&v301<<(uint(v303)%32))), 16324096, 4)))
					v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v319)>>(uint(v307)%32))&v298)), 16326144, 4)))
					v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v319)>>(uint(v313)%32))&v298)), 16323072, 4)))
					v342 = v324 ^ v329 ^ v335 ^ v341
					v343 = int32(8)
					v344 = v287 + v343
					v346 = v289 - v343
					if int32(7) < v346 {
						v285 = v342
						v287 = v344
						v289 = v346
						continue
					} else {
						break
					}
					break
				}
				v352 = v344
				v353 = base.I64_extend_i32_u(v342)
			} else {
				v352 = v277
				v353 = v278
			}
			if v352 == v43 {
				v454 = v353
			} else {
				v359 = (v43 - v352) & int32(3)
				if v359 == int32(0) {
					v383 = v352
					v386 = v353
				} else {
					v362 = v352
					v365 = v353
					v366 = v359
					for {
						v368 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 1))))
						v375 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v368^v365&int64(255))<<(uint(int32(2))%32))), 16323072, 4))))
						v378 = v375 ^ int64(base.Ui64(v365)>>(uint(int64(8))%64))
						v379 = int32(1)
						v380 = v362 + v379
						v382 = v366 - v379
						if v382 != 0 {
							v362 = v380
							v365 = v378
							v366 = v382
							continue
						} else {
							break
						}
						break
					}
					v383 = v380
					v386 = v378
				}
				if base.Ui32(int32(-4)) < base.Ui32(v352-v43) {
					v454 = v386
				} else {
					v392 = v383
					v395 = v386
					for {
						v398 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 0, 1))))
						v399 = int64(255)
						v403 = int32(2)
						v405 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v398^v395&v399)<<(uint(v403)%32))), 16323072, 4))))
						v406 = int64(8)
						v408 = v405 ^ int64(base.Ui64(v395)>>(uint(v406)%64))
						v413 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392+int32(1))), 0, 1))))
						v420 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v413^v408&v399)<<(uint(v403)%32))), 16323072, 4))))
						v421 = int64(base.Ui64(v408)>>(uint(v406)%64)) ^ v420
						v426 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392+v403)), 0, 1))))
						v433 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v426^v421&v399)<<(uint(v403)%32))), 16323072, 4))))
						v434 = int64(base.Ui64(v421)>>(uint(v406)%64)) ^ v433
						v439 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392+int32(3))), 0, 1))))
						v446 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v439^v434&v399)<<(uint(v403)%32))), 16323072, 4))))
						v447 = int64(base.Ui64(v434)>>(uint(v406)%64)) ^ v446
						v449 = v392 + int32(4)
						if v449 != v43 {
							v392 = v449
							v395 = v447
							continue
						} else {
							break
						}
						break
					}
					v454 = v447
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 508, 4))) = base.I32_wrap_i64(v454) ^ int32(-1)
			v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614664, 0, 4)))
			F__Z30fsp_binlog_extract_header_pagePKhP18binlog_header_data(m, v462, v9+int32(48))
			mBase = m.M
			v466 = m.ExcPending
			if v466 != 0 {
				m.ExcPending = 0
				m.G0 = v9
				F__ZSt9terminatev(m)
				mBase = m.M
				v516 = m.ExcPending
				if v516 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v467 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 109, 1))))
				if v467 == int32(1) {
					v471 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614672, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8))) = v471
					F__Z15sql_print_errorPKcz(m, int32(8425952), v9)
					mBase = m.M
					v475 = m.ExcPending
					if v475 != 0 {
						m.ExcPending = 0
						m.G0 = v9
						F__ZSt9terminatev(m)
						mBase = m.M
						v516 = m.ExcPending
						if v516 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744904, 0, 4)))
						v529 = base.B2i32(v477 == int32(0))
						m.G0 = v9 + int32(112)
						return v529
					}
				} else {
					v480 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 108, 1))))
					if v480 == int32(1) {
						v484 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614672, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8))) = v484
						F__Z15sql_print_errorPKcz(m, int32(8425884), v9+int32(16))
						mBase = m.M
						v490 = m.ExcPending
						if v490 != 0 {
							m.ExcPending = 0
							m.G0 = v9
							F__ZSt9terminatev(m)
							mBase = m.M
							v516 = m.ExcPending
							if v516 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744904, 0, 4)))
							v529 = base.B2i32(v492 == int32(0))
							m.G0 = v9 + int32(112)
							return v529
						}
					} else {
						v496 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 56, 8)))
						v498 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614672, 0, 8)))
						if v496 == v498 {
							v529 = int32(0)
							m.G0 = v9 + int32(112)
							return v529
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 8))) = v496
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 8))) = v498
							F__Z15sql_print_errorPKcz(m, int32(8425725), v9+int32(32))
							mBase = m.M
							v506 = m.ExcPending
							if v506 != 0 {
								m.ExcPending = 0
								m.G0 = v9
								F__ZSt9terminatev(m)
								mBase = m.M
								v516 = m.ExcPending
								if v516 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744904, 0, 4)))
								v529 = base.B2i32(v522 == int32(0))
								m.G0 = v9 + int32(112)
								return v529
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN15select_unit_ext8send_eofEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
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
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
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
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int64
	_ = v144
	var v145 int32
	_ = v145
	var v146 int64
	_ = v146
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int64
	_ = v164
	var v166 int64
	_ = v166
	var v168 int32
	_ = v168
	var v169 int64
	_ = v169
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v192 int64
	_ = v192
	var v193 int64
	_ = v193
	var v198 int64
	_ = v198
	var v201 int64
	_ = v201
	var v208 int32
	_ = v208
	var v209 int64
	_ = v209
	var v210 int64
	_ = v210
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v223 int64
	_ = v223
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v237 int64
	_ = v237
	var v238 int64
	_ = v238
	var v243 int64
	_ = v243
	var v246 int64
	_ = v246
	var v251 int64
	_ = v251
	var v253 int64
	_ = v253
	var v257 int32
	_ = v257
	var v258 int64
	_ = v258
	var v259 int64
	_ = v259
	var v265 int32
	_ = v265
	var v271 int32
	_ = v271
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int64
	_ = v306
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int64
	_ = v326
	var v328 int64
	_ = v328
	var v330 int32
	_ = v330
	var v331 int64
	_ = v331
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v351 int32
	_ = v351
	var v354 int64
	_ = v354
	var v355 int64
	_ = v355
	var v360 int64
	_ = v360
	var v363 int64
	_ = v363
	var v370 int32
	_ = v370
	var v371 int64
	_ = v371
	var v372 int64
	_ = v372
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int64
	_ = v385
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v396 int32
	_ = v396
	var v399 int64
	_ = v399
	var v400 int64
	_ = v400
	var v405 int64
	_ = v405
	var v408 int64
	_ = v408
	var v413 int64
	_ = v413
	var v415 int64
	_ = v415
	var v419 int32
	_ = v419
	var v420 int64
	_ = v420
	var v421 int64
	_ = v421
	var v427 int32
	_ = v427
	var v434 int32
	_ = v434
	var v441 int32
	_ = v441
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v447 int64
	_ = v447
	var v448 int32
	_ = v448
	var v450 int64
	_ = v450
	var v452 int64
	_ = v452
	var v454 int32
	_ = v454
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v486 int64
	_ = v486
	var v488 int64
	_ = v488
	var v490 int32
	_ = v490
	var v491 int64
	_ = v491
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v506 int32
	_ = v506
	var v508 int32
	_ = v508
	var v511 int32
	_ = v511
	var v514 int64
	_ = v514
	var v515 int64
	_ = v515
	var v520 int64
	_ = v520
	var v523 int64
	_ = v523
	var v530 int32
	_ = v530
	var v531 int64
	_ = v531
	var v532 int64
	_ = v532
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v545 int64
	_ = v545
	var v551 int32
	_ = v551
	var v553 int32
	_ = v553
	var v556 int32
	_ = v556
	var v559 int64
	_ = v559
	var v560 int64
	_ = v560
	var v565 int64
	_ = v565
	var v568 int64
	_ = v568
	var v573 int64
	_ = v573
	var v575 int64
	_ = v575
	var v579 int32
	_ = v579
	var v580 int64
	_ = v580
	var v581 int64
	_ = v581
	var v587 int32
	_ = v587
	var v593 int32
	_ = v593
	var v602 int32
	_ = v602
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v621 int32
	_ = v621
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v627 int32
	_ = v627
	var v628 int32
	_ = v628
	var v629 int32
	_ = v629
	var v651 int32
	_ = v651
	var v652 int32
	_ = v652
	var v653 int32
	_ = v653
	var v654 int64
	_ = v654
	var v655 int32
	_ = v655
	var v656 int64
	_ = v656
	var v658 int32
	_ = v658
	var v659 int32
	_ = v659
	var v664 int32
	_ = v664
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v667 int64
	_ = v667
	var v668 int32
	_ = v668
	var v671 int32
	_ = v671
	var v672 int32
	_ = v672
	var v676 int32
	_ = v676
	var v679 int32
	_ = v679
	var v680 int32
	_ = v680
	var v681 int32
	_ = v681
	var v682 int64
	_ = v682
	var v683 int32
	_ = v683
	var v685 int64
	_ = v685
	var v688 int64
	_ = v688
	var v690 int64
	_ = v690
	var v694 int32
	_ = v694
	var v697 int32
	_ = v697
	var v698 int32
	_ = v698
	var v699 int32
	_ = v699
	var v700 int32
	_ = v700
	var v701 int32
	_ = v701
	var v704 int32
	_ = v704
	var v705 int32
	_ = v705
	var v706 int32
	_ = v706
	var v707 int32
	_ = v707
	var v708 int32
	_ = v708
	var v709 int32
	_ = v709
	var v710 int32
	_ = v710
	var v711 int32
	_ = v711
	var v712 int32
	_ = v712
	var v713 int32
	_ = v713
	var v714 int32
	_ = v714
	var v718 int32
	_ = v718
	var v719 int32
	_ = v719
	var v720 int64
	_ = v720
	var v722 int64
	_ = v722
	var v724 int32
	_ = v724
	var v725 int64
	_ = v725
	var v728 int32
	_ = v728
	var v729 int32
	_ = v729
	var v732 int32
	_ = v732
	var v733 int32
	_ = v733
	var v734 int32
	_ = v734
	var v735 int32
	_ = v735
	var v736 int32
	_ = v736
	var v737 int32
	_ = v737
	var v740 int32
	_ = v740
	var v742 int32
	_ = v742
	var v745 int32
	_ = v745
	var v748 int64
	_ = v748
	var v749 int64
	_ = v749
	var v754 int64
	_ = v754
	var v757 int64
	_ = v757
	var v764 int32
	_ = v764
	var v765 int64
	_ = v765
	var v766 int64
	_ = v766
	var v772 int32
	_ = v772
	var v773 int32
	_ = v773
	var v774 int32
	_ = v774
	var v775 int32
	_ = v775
	var v776 int32
	_ = v776
	var v777 int32
	_ = v777
	var v778 int32
	_ = v778
	var v780 int64
	_ = v780
	var v784 int64
	_ = v784
	var v785 int64
	_ = v785
	var v787 int64
	_ = v787
	var v791 int32
	_ = v791
	var v793 int32
	_ = v793
	var v800 int64
	_ = v800
	var v802 int32
	_ = v802
	var v813 int64
	_ = v813
	var v819 int64
	_ = v819
	var v831 int32
	_ = v831
	var v832 int32
	_ = v832
	var v833 int32
	_ = v833
	var v834 int32
	_ = v834
	var v835 int32
	_ = v835
	var v836 int32
	_ = v836
	var v840 int32
	_ = v840
	var v841 int32
	_ = v841
	var v842 int64
	_ = v842
	var v844 int64
	_ = v844
	var v846 int32
	_ = v846
	var v847 int64
	_ = v847
	var v850 int32
	_ = v850
	var v851 int32
	_ = v851
	var v854 int32
	_ = v854
	var v855 int32
	_ = v855
	var v856 int32
	_ = v856
	var v857 int32
	_ = v857
	var v858 int32
	_ = v858
	var v859 int32
	_ = v859
	var v862 int32
	_ = v862
	var v864 int32
	_ = v864
	var v867 int32
	_ = v867
	var v870 int64
	_ = v870
	var v871 int64
	_ = v871
	var v876 int64
	_ = v876
	var v879 int64
	_ = v879
	var v886 int32
	_ = v886
	var v887 int64
	_ = v887
	var v888 int64
	_ = v888
	var v894 int32
	_ = v894
	var v895 int32
	_ = v895
	var v896 int32
	_ = v896
	var v897 int32
	_ = v897
	var v898 int32
	_ = v898
	var v899 int32
	_ = v899
	var v900 int32
	_ = v900
	var v901 int64
	_ = v901
	var v907 int32
	_ = v907
	var v909 int32
	_ = v909
	var v912 int32
	_ = v912
	var v915 int64
	_ = v915
	var v916 int64
	_ = v916
	var v921 int64
	_ = v921
	var v924 int64
	_ = v924
	var v929 int64
	_ = v929
	var v931 int64
	_ = v931
	var v935 int32
	_ = v935
	var v936 int64
	_ = v936
	var v937 int64
	_ = v937
	var v943 int32
	_ = v943
	var v949 int32
	_ = v949
	var v958 int32
	_ = v958
	var v960 int32
	_ = v960
	var v961 int32
	_ = v961
	var v963 int32
	_ = v963
	var v964 int32
	_ = v964
	var v965 int32
	_ = v965
	var v966 int32
	_ = v966
	var v969 int32
	_ = v969
	var v970 int32
	_ = v970
	var v971 int32
	_ = v971
	var v972 int32
	_ = v972
	var v973 int32
	_ = v973
	var v977 int32
	_ = v977
	var v978 int32
	_ = v978
	var v981 int32
	_ = v981
	var v982 int32
	_ = v982
	var v983 int32
	_ = v983
	var v984 int32
	_ = v984
	var v989 int64
	_ = v989
	var v1011 int32
	_ = v1011
	var v1012 int32
	_ = v1012
	var v1013 int32
	_ = v1013
	var v1015 int32
	_ = v1015
	var v1016 int32
	_ = v1016
	var v1017 int32
	_ = v1017
	var v1018 int32
	_ = v1018
	var v1019 int32
	_ = v1019
	var v1020 int32
	_ = v1020
	var v1025 int32
	_ = v1025
	var v1030 int32
	_ = v1030
	var v1031 int32
	_ = v1031
	var v1032 int32
	_ = v1032
	var v1036 int32
	_ = v1036
	var v1043 int32
	_ = v1043
	var v1048 int32
	_ = v1048
	var v1049 int32
	_ = v1049
	var v1051 int32
	_ = v1051
	var v1052 int32
	_ = v1052
	var v1053 int32
	_ = v1053
	var v1069 int32
	_ = v1069
	var v1070 int32
	_ = v1070
	var v1071 int32
	_ = v1071
	var v1072 int32
	_ = v1072
	var v1073 int32
	_ = v1073
	var v1077 int32
	_ = v1077
	var v1094 int32
	_ = v1094
	var v1097 int32
	_ = v1097
	var v1110 int32
	_ = v1110
	var v1111 int32
	_ = v1111
	var v1112 int32
	_ = v1112
	var v1116 int32
	_ = v1116
	var v1117 int32
	_ = v1117
	var v1118 int32
	_ = v1118
	var v1119 int32
	_ = v1119
	var v1122 int32
	_ = v1122
	var v1137 int32
	_ = v1137
	var v1138 int32
	_ = v1138
	var v1139 int32
	_ = v1139
	var v1142 int32
	_ = v1142
	var v1143 int32
	_ = v1143
	var v1148 int32
	_ = v1148
	var v1151 int32
	_ = v1151
	var v1152 int32
	_ = v1152
	var v1154 int32
	_ = v1154
	var v1155 int32
	_ = v1155
	var v1157 int32
	_ = v1157
	var v1160 int32
	_ = v1160
	v2 = int32(0)
	v16 = m.G0
	v18 = v16 - int32(16)
	m.G0 = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 48, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 2320, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	if v23 == v2 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v51 = int32(1)
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 1))))
	if v52 != v51 {
		v86 = v51
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
	v47 = base.B2i32(v26 == int32(5))
	v48 = v2
	v49 = v2
	v50 = l0 + int32(188)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 4)))
	v35 = int32(2)
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 41, 1))))
	v47 = base.B2i32(v31 == int32(5)) & base.B2i32(v34 != v35)
	v48 = v38
	v49 = (v38 ^ int32(1)) & base.B2i32(v34 == v35)
	v50 = l0 + int32(188)
	goto L1
L5:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 41, 1))))
	if (v88^int32(-1)|v48)&int32(1) != 0 {
		goto L24
	} else {
		goto L25
	}
L6:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1881, 4)))
	if v55&int32(134217730) == int32(0) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v65 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 1))) = uint8(v65)
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 4)))
	v71 = F__ZN7handler18ha_disable_indexesE6BitmapILj64EEb(m, v68, int64(0), v65)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L14
	} else {
		goto L15
	}
L8:
	;
	if v23 == int32(0) {
		goto L7
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	if v23 != 0 {
		v86 = v51
		goto L5
	} else {
		goto L13
	}
L11:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 1440, 4)))
	if v22 == v63 {
		goto L7
	} else {
		goto L12
	}
L12:
	;
	v86 = v51
	goto L5
L13:
	;
	goto L7
L14:
	;
	return int32(0)
L15:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	if v71 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 4, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 40, 4)))
	m.T0[v79].(func(*base.Module, int32, int32, int32))(m, v76, v71, int32(0))
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L14
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v83 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 518, 1))) = uint8(v83)
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 41, 1))))
	v86 = v85
	goto L5
L19:
	;
	v86 = int32(1)
	goto L5
L20:
	;
	m.G0 = v18 + int32(16)
	return v1160
L21:
	;
	if v23 == int32(0) {
		goto L289
	} else {
		goto L290
	}
L22:
	;
	v619 = int32(1)
	v620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 4, 4)))
	v623 = F__ZN7handler22ha_rnd_init_with_errorEb(m, v621, v619)
	mBase = m.M
	v624 = m.ExcPending
	if v624 != 0 {
		goto L14
	} else {
		goto L166
	}
L23:
	;
	v109 = int32(1)
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 4, 4)))
	v113 = F__ZN7handler22ha_rnd_init_with_errorEb(m, v111, v109)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L14
	} else {
		goto L30
	}
L24:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	if v86&(v47|base.B2i32(v94 == int32(6))|v49)&int32(1) != 0 {
		goto L23
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	if v86&int32(1) == int32(0) {
		goto L22
	} else {
		goto L29
	}
L27:
	;
	if v86&int32(1) != 0 {
		v1122 = int32(0)
		goto L21
	} else {
		goto L28
	}
L28:
	;
	goto L22
L29:
	;
	goto L23
L30:
	;
	if v113 != 0 {
		v1160 = v109
		goto L20
	} else {
		goto L31
	}
L31:
	;
	goto L32
L32:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 4, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 36, 4)))
	v133 = F__ZN7handler11ha_rnd_nextEPh(m, v131, v132)
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L14
	} else {
		goto L35
	}
L33:
	;
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 4, 4)))
	v610 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609)), 352, 4))) = v610
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609)), 404, 4))) = v610
	v614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609)), 0, 4)))
	v615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v614)), 644, 4)))
	v616 = m.T0[v615].(func(*base.Module, int32) int32)(m, v609)
	mBase = m.M
	v617 = m.ExcPending
	if v617 != 0 {
		goto L14
	} else {
		goto L165
	}
L34:
	;
	goto L33
L35:
	;
	if v133 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	if v133 != int32(137) {
		goto L39
	} else {
		goto L40
	}
L37:
	;
	goto L38
L38:
	;
	if v47 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L39:
	;
	v138 = v133
	goto L41
L40:
	;
	v138 = int32(0)
	goto L41
L41:
	;
	v602 = v138
	goto L34
L42:
	;
	if v593 == int32(0) {
		goto L32
	} else {
		goto L164
	}
L43:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 4)))
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 424, 4)))
	if v282 != 0 {
		goto L80
	} else {
		goto L81
	}
L44:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 116, 4)))
	v144 = m.T0[v143].(func(*base.Module, int32) int64)(m, v141)
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L14
	} else {
		goto L45
	}
L45:
	;
	v146 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))))
	if v144 == v146 {
		goto L43
	} else {
		goto L46
	}
L46:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 472, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 472, 4))) = v149 | int32(64)
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 36, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 4, 4)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 8, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 32, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 3572, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 3572, 4))) = v158 + int32(1)
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 8, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 32, 4)))
	v164 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 10112, 8)))
	v166 = v164 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 10112, 8))) = v166
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 48, 4)))
	v169 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 4544, 8)))
	if base.Ui64(v169) < base.Ui64(v166) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	F__ZN3THD31killed_for_exceeding_limit_rowsEv(m, v163)
	mBase = m.M
	v172 = m.ExcPending
	if v172 != 0 {
		goto L14
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 1064, 4)))
	if v173 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L50:
	;
	goto L49
L51:
	;
	if v271 == int32(0) {
		goto L77
	} else {
		goto L78
	}
L52:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 660, 4)))
	v178 = m.T0[v177].(func(*base.Module, int32, int32) int32)(m, v155, v154)
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L14
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 8, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 32, 4)))
	v184 = m.G0
	v186 = v184 - int32(16)
	m.G0 = v186
	v189 = F_gettimeofday(m, v186)
	mBase = m.M
	if v189 == int32(0) {
		goto L58
	} else {
		goto L59
	}
L55:
	;
	v271 = v178
	goto L51
L56:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 16, 8))) = v201
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 10640, 4)))
	if v208 != 0 {
		goto L62
	} else {
		goto L63
	}
L57:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396856, 0, 8))) = v201
	m.G0 = v186 + int32(16)
	goto L56
L58:
	;
	v192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 8, 8)))
	v193 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 8)))
	v201 = v192 + v193*int64(1000000)
	goto L57
L59:
	;
	goto L60
L60:
	;
	v198 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396856, 0, 8)))
	v201 = v198 + int64(1)
	goto L57
L61:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4)))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 660, 4)))
	v218 = m.T0[v217].(func(*base.Module, int32, int32) int32)(m, v155, v154)
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L14
	} else {
		goto L65
	}
L62:
	;
	v209 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 8)))
	v210 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 10648, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 8))) = v209 + (v201 - v210)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 10640, 4))) = int32(0)
	goto L64
L63:
	;
	goto L64
L64:
	;
	goto L61
L65:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 8, 4)))
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 32, 4)))
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 1064, 4)))
	v223 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 8))) = v223 + int64(1)
	v229 = m.G0
	v231 = v229 - int32(16)
	m.G0 = v231
	v234 = F_gettimeofday(m, v231)
	mBase = m.M
	if v234 == int32(0) {
		goto L68
	} else {
		goto L69
	}
L66:
	;
	v251 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 16, 8)))
	v253 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 8, 8))) = v246 - v251 + v253
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 10640, 4)))
	if v257 != 0 {
		goto L72
	} else {
		goto L73
	}
L67:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396856, 0, 8))) = v246
	m.G0 = v231 + int32(16)
	goto L66
L68:
	;
	v237 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 8, 8)))
	v238 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 8)))
	v246 = v237 + v238*int64(1000000)
	goto L67
L69:
	;
	goto L70
L70:
	;
	v243 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396856, 0, 8)))
	v246 = v243 + int64(1)
	goto L67
L71:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 24, 4)))
	if v265 == int32(0) {
		v271 = v218
		goto L51
	} else {
		goto L75
	}
L72:
	;
	v258 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 0, 8)))
	v259 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 10648, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 0, 8))) = v258 + (v246 - v259)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 10640, 4))) = int32(0)
	goto L74
L73:
	;
	goto L74
L74:
	;
	goto L71
L75:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 10648, 8))) = v246
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 10640, 4))) = v265
	goto L76
L76:
	;
	v271 = v218
	goto L51
L77:
	;
	v593 = int32(0)
	goto L42
L78:
	;
	goto L79
L79:
	;
	v602 = int32(1)
	goto L34
L80:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 40, 4)))
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 36, 4)))
	base.MemoryCopy(m, v283, v284, v282)
	goto L82
L81:
	;
	goto L82
L82:
	;
	v286 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 41, 1))))
	v287 = int32(1)
	v291 = (v286 ^ v287 | v48) & v287
	if v291 != 0 {
		goto L85
	} else {
		goto L86
	}
L83:
	;
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 36, 4)))
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 40, 4)))
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 4, 4)))
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 8, 4)))
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 32, 4)))
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 3564, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 3564, 4))) = v480 + int32(1)
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 8, 4)))
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 32, 4)))
	v486 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v485)), 10112, 8)))
	v488 = v486 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v485)), 10112, 8))) = v488
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v485)), 48, 4)))
	v491 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490)), 4544, 8)))
	if base.Ui64(v491) < base.Ui64(v488) {
		goto L135
	} else {
		goto L136
	}
L84:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 4)))
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 116, 4)))
	v306 = m.T0[v305].(func(*base.Module, int32) int64)(m, v303)
	mBase = m.M
	v307 = m.ExcPending
	if v307 != 0 {
		goto L14
	} else {
		goto L91
	}
L85:
	;
	if v49 != 0 {
		goto L84
	} else {
		goto L88
	}
L86:
	;
	goto L87
L87:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 4)))
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 72, 4)))
	v298 = m.T0[v297].(func(*base.Module, int32, int64, int32) int32)(m, v293, int64(1), int32(0))
	mBase = m.M
	v299 = m.ExcPending
	if v299 != 0 {
		goto L14
	} else {
		goto L89
	}
L88:
	;
	v593 = int32(0)
	goto L42
L89:
	;
	if v49 == int32(0) {
		goto L83
	} else {
		goto L90
	}
L90:
	;
	goto L84
L91:
	;
	if v306 == int64(0) {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 472, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 472, 4))) = v311 | int32(64)
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 36, 4)))
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 4, 4)))
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 8, 4)))
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 32, 4)))
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 3572, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 3572, 4))) = v320 + int32(1)
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 8, 4)))
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 32, 4)))
	v326 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 10112, 8)))
	v328 = v326 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 10112, 8))) = v328
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 48, 4)))
	v331 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 4544, 8)))
	if base.Ui64(v331) < base.Ui64(v328) {
		goto L95
	} else {
		goto L96
	}
L93:
	;
	goto L94
L94:
	;
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	if v441 == int32(6) {
		goto L126
	} else {
		goto L127
	}
L95:
	;
	F__ZN3THD31killed_for_exceeding_limit_rowsEv(m, v325)
	mBase = m.M
	v334 = m.ExcPending
	if v334 != 0 {
		goto L14
	} else {
		goto L98
	}
L96:
	;
	goto L97
L97:
	;
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 1064, 4)))
	if v335 == int32(0) {
		goto L100
	} else {
		goto L101
	}
L98:
	;
	goto L97
L99:
	;
	if v291 == int32(0) {
		goto L83
	} else {
		goto L125
	}
L100:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 4)))
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 660, 4)))
	v340 = m.T0[v339].(func(*base.Module, int32, int32) int32)(m, v317, v316)
	mBase = m.M
	v341 = m.ExcPending
	if v341 != 0 {
		goto L14
	} else {
		goto L103
	}
L101:
	;
	goto L102
L102:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 8, 4)))
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 32, 4)))
	v346 = m.G0
	v348 = v346 - int32(16)
	m.G0 = v348
	v351 = F_gettimeofday(m, v348)
	mBase = m.M
	if v351 == int32(0) {
		goto L106
	} else {
		goto L107
	}
L103:
	;
	v434 = v340
	goto L99
L104:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 16, 8))) = v363
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 10640, 4)))
	if v370 != 0 {
		goto L110
	} else {
		goto L111
	}
L105:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396856, 0, 8))) = v363
	m.G0 = v348 + int32(16)
	goto L104
L106:
	;
	v354 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 8, 8)))
	v355 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 8)))
	v363 = v354 + v355*int64(1000000)
	goto L105
L107:
	;
	goto L108
L108:
	;
	v360 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396856, 0, 8)))
	v363 = v360 + int64(1)
	goto L105
L109:
	;
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 4)))
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 660, 4)))
	v380 = m.T0[v379].(func(*base.Module, int32, int32) int32)(m, v317, v316)
	mBase = m.M
	v381 = m.ExcPending
	if v381 != 0 {
		goto L14
	} else {
		goto L113
	}
L110:
	;
	v371 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 0, 8)))
	v372 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 10648, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 0, 8))) = v371 + (v363 - v372)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 10640, 4))) = int32(0)
	goto L112
L111:
	;
	goto L112
L112:
	;
	goto L109
L113:
	;
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 8, 4)))
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 32, 4)))
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 1064, 4)))
	v385 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 8))) = v385 + int64(1)
	v391 = m.G0
	v393 = v391 - int32(16)
	m.G0 = v393
	v396 = F_gettimeofday(m, v393)
	mBase = m.M
	if v396 == int32(0) {
		goto L116
	} else {
		goto L117
	}
L114:
	;
	v413 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 16, 8)))
	v415 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 8, 8))) = v408 - v413 + v415
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 10640, 4)))
	if v419 != 0 {
		goto L120
	} else {
		goto L121
	}
L115:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396856, 0, 8))) = v408
	m.G0 = v393 + int32(16)
	goto L114
L116:
	;
	v399 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 8, 8)))
	v400 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 0, 8)))
	v408 = v399 + v400*int64(1000000)
	goto L115
L117:
	;
	goto L118
L118:
	;
	v405 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396856, 0, 8)))
	v408 = v405 + int64(1)
	goto L115
L119:
	;
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 24, 4)))
	if v427 == int32(0) {
		v434 = v380
		goto L99
	} else {
		goto L123
	}
L120:
	;
	v420 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 8)))
	v421 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 10648, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 8))) = v420 + (v408 - v421)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 10640, 4))) = int32(0)
	goto L122
L121:
	;
	goto L122
L122:
	;
	goto L119
L123:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 10648, 8))) = v408
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 10640, 4))) = v427
	goto L124
L124:
	;
	v434 = v380
	goto L99
L125:
	;
	v593 = base.B2i32(v434 != int32(0))
	goto L42
L126:
	;
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 4)))
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 116, 4)))
	v447 = m.T0[v446].(func(*base.Module, int32) int64)(m, v444)
	mBase = m.M
	v448 = m.ExcPending
	if v448 != 0 {
		goto L14
	} else {
		goto L129
	}
L127:
	;
	v452 = v306
	goto L128
L128:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 4)))
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 72, 4)))
	v458 = m.T0[v457].(func(*base.Module, int32, int64, int32) int32)(m, v454, v452, int32(0))
	mBase = m.M
	v459 = m.ExcPending
	if v459 != 0 {
		goto L14
	} else {
		goto L133
	}
L129:
	;
	if v447 < v306 {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v450 = v447
	goto L132
L131:
	;
	v450 = v306
	goto L132
L132:
	;
	v452 = v450
	goto L128
L133:
	;
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 0, 4)))
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 72, 4)))
	v465 = m.T0[v464].(func(*base.Module, int32, int64, int32) int32)(m, v460, int64(0), int32(0))
	mBase = m.M
	v466 = m.ExcPending
	if v466 != 0 {
		goto L14
	} else {
		goto L134
	}
L134:
	;
	goto L83
L135:
	;
	F__ZN3THD31killed_for_exceeding_limit_rowsEv(m, v485)
	mBase = m.M
	v494 = m.ExcPending
	if v494 != 0 {
		goto L14
	} else {
		goto L138
	}
L136:
	;
	goto L137
L137:
	;
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 1064, 4)))
	if v495 == int32(0) {
		goto L139
	} else {
		goto L140
	}
L138:
	;
	goto L137
L139:
	;
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 0, 4)))
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 652, 4)))
	v500 = m.T0[v499].(func(*base.Module, int32, int32, int32) int32)(m, v477, v476, v475)
	mBase = m.M
	v501 = m.ExcPending
	if v501 != 0 {
		goto L14
	} else {
		goto L142
	}
L140:
	;
	goto L141
L141:
	;
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 8, 4)))
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 32, 4)))
	v506 = m.G0
	v508 = v506 - int32(16)
	m.G0 = v508
	v511 = F_gettimeofday(m, v508)
	mBase = m.M
	if v511 == int32(0) {
		goto L145
	} else {
		goto L146
	}
L142:
	;
	v593 = v500
	goto L42
L143:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 16, 8))) = v523
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 10640, 4)))
	if v530 != 0 {
		goto L149
	} else {
		goto L150
	}
L144:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396856, 0, 8))) = v523
	m.G0 = v508 + int32(16)
	goto L143
L145:
	;
	v514 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 8, 8)))
	v515 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 0, 8)))
	v523 = v514 + v515*int64(1000000)
	goto L144
L146:
	;
	goto L147
L147:
	;
	v520 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396856, 0, 8)))
	v523 = v520 + int64(1)
	goto L144
L148:
	;
	v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 0, 4)))
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 652, 4)))
	v540 = m.T0[v539].(func(*base.Module, int32, int32, int32) int32)(m, v477, v476, v475)
	mBase = m.M
	v541 = m.ExcPending
	if v541 != 0 {
		goto L14
	} else {
		goto L152
	}
L149:
	;
	v531 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530)), 0, 8)))
	v532 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 10648, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530)), 0, 8))) = v531 + (v523 - v532)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 10640, 4))) = int32(0)
	goto L151
L150:
	;
	goto L151
L151:
	;
	goto L148
L152:
	;
	v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 8, 4)))
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542)), 32, 4)))
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 1064, 4)))
	v545 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 0, 8))) = v545 + int64(1)
	v551 = m.G0
	v553 = v551 - int32(16)
	m.G0 = v553
	v556 = F_gettimeofday(m, v553)
	mBase = m.M
	if v556 == int32(0) {
		goto L155
	} else {
		goto L156
	}
L153:
	;
	v573 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 16, 8)))
	v575 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 8, 8))) = v568 - v573 + v575
	v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 10640, 4)))
	if v579 != 0 {
		goto L159
	} else {
		goto L160
	}
L154:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396856, 0, 8))) = v568
	m.G0 = v553 + int32(16)
	goto L153
L155:
	;
	v559 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v553)), 8, 8)))
	v560 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v553)), 0, 8)))
	v568 = v559 + v560*int64(1000000)
	goto L154
L156:
	;
	goto L157
L157:
	;
	v565 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396856, 0, 8)))
	v568 = v565 + int64(1)
	goto L154
L158:
	;
	v587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 24, 4)))
	if v587 == int32(0) {
		v593 = v540
		goto L42
	} else {
		goto L162
	}
L159:
	;
	v580 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v579)), 0, 8)))
	v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 10648, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v579)), 0, 8))) = v580 + (v568 - v581)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 10640, 4))) = int32(0)
	goto L161
L160:
	;
	goto L161
L161:
	;
	goto L158
L162:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 10648, 8))) = v568
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 10640, 4))) = v587
	goto L163
L163:
	;
	v593 = v540
	goto L42
L164:
	;
	v602 = v593
	goto L34
L165:
	;
	v1122 = v602
	goto L21
L166:
	;
	if v623 != 0 {
		v1160 = v619
		goto L20
	} else {
		goto L167
	}
L167:
	;
	v625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 4, 4)))
	v627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 36, 4)))
	v628 = F__ZN7handler11ha_rnd_nextEPh(m, v626, v627)
	mBase = m.M
	v629 = m.ExcPending
	if v629 != 0 {
		goto L14
	} else {
		goto L169
	}
L168:
	;
	v1110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v1111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1110)), 4, 4)))
	v1112 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1111)), 352, 4))) = v1112
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1111)), 404, 4))) = v1112
	v1116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1111)), 0, 4)))
	v1117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1116)), 644, 4)))
	v1118 = m.T0[v1117].(func(*base.Module, int32) int32)(m, v1111)
	mBase = m.M
	v1119 = m.ExcPending
	if v1119 != 0 {
		goto L14
	} else {
		goto L288
	}
L169:
	;
	if v628 == int32(0) {
		goto L170
	} else {
		goto L171
	}
L170:
	;
	goto L173
L171:
	;
	v1077 = v628
	goto L172
L172:
	;
	if v1077 != int32(137) {
		goto L285
	} else {
		goto L286
	}
L173:
	;
	if v47 == int32(0) {
		goto L176
	} else {
		goto L177
	}
L174:
	;
	v1077 = v1072
	goto L172
L175:
	;
	v1069 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v1070 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1069)), 4, 4)))
	v1071 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1069)), 36, 4)))
	v1072 = F__ZN7handler11ha_rnd_nextEPh(m, v1070, v1071)
	mBase = m.M
	v1073 = m.ExcPending
	if v1073 != 0 {
		goto L14
	} else {
		goto L283
	}
L176:
	;
	v664 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	v665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664)), 0, 4)))
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665)), 116, 4)))
	v667 = m.T0[v666].(func(*base.Module, int32) int64)(m, v664)
	mBase = m.M
	v668 = m.ExcPending
	if v668 != 0 {
		goto L14
	} else {
		goto L182
	}
L177:
	;
	v651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
	v652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 0, 4)))
	v653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 116, 4)))
	v654 = m.T0[v653].(func(*base.Module, int32) int64)(m, v651)
	mBase = m.M
	v655 = m.ExcPending
	if v655 != 0 {
		goto L14
	} else {
		goto L178
	}
L178:
	;
	v656 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))))
	if v654 == v656 {
		goto L176
	} else {
		goto L179
	}
L179:
	;
	v658 = F__ZN11select_unit13delete_recordEv(m, l0)
	mBase = m.M
	v659 = m.ExcPending
	if v659 != 0 {
		goto L14
	} else {
		goto L180
	}
L180:
	;
	if v658 == int32(0) {
		goto L175
	} else {
		goto L181
	}
L181:
	;
	v1097 = int32(1)
	goto L168
L182:
	;
	if v667 == int64(0) {
		goto L183
	} else {
		goto L184
	}
L183:
	;
	v671 = F__ZN11select_unit13delete_recordEv(m, l0)
	mBase = m.M
	v672 = m.ExcPending
	if v672 != 0 {
		goto L14
	} else {
		goto L186
	}
L184:
	;
	goto L185
L185:
	;
	v676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	if v676 == int32(6) {
		goto L188
	} else {
		goto L189
	}
L186:
	;
	if v671 == int32(0) {
		goto L175
	} else {
		goto L187
	}
L187:
	;
	v1097 = int32(1)
	goto L168
L188:
	;
	v679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
	v680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v679)), 0, 4)))
	v681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 116, 4)))
	v682 = m.T0[v681].(func(*base.Module, int32) int64)(m, v679)
	mBase = m.M
	v683 = m.ExcPending
	if v683 != 0 {
		goto L14
	} else {
		goto L191
	}
L189:
	;
	v690 = v667
	goto L190
L190:
	;
	if v690 == int64(1) {
		goto L175
	} else {
		goto L198
	}
L191:
	;
	if base.Ui64(v667) < base.Ui64(v682) {
		goto L192
	} else {
		goto L193
	}
L192:
	;
	v685 = v667
	goto L194
L193:
	;
	v685 = v682
	goto L194
L194:
	;
	if v682 == int64(0) {
		goto L195
	} else {
		goto L196
	}
L195:
	;
	v688 = v667
	goto L197
L196:
	;
	v688 = v685
	goto L197
L197:
	;
	v690 = v688
	goto L190
L198:
	;
	v694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	v697 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v694)), 0, 4)))
	v698 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 72, 4)))
	v699 = m.T0[v698].(func(*base.Module, int32, int64, int32) int32)(m, v694, int64(1), int32(0))
	mBase = m.M
	v700 = m.ExcPending
	if v700 != 0 {
		goto L14
	} else {
		goto L199
	}
L199:
	;
	v701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
	if v701 != 0 {
		goto L200
	} else {
		goto L201
	}
L200:
	;
	v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v701)), 0, 4)))
	v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 72, 4)))
	v706 = m.T0[v705].(func(*base.Module, int32, int64, int32) int32)(m, v701, int64(0), int32(0))
	mBase = m.M
	v707 = m.ExcPending
	if v707 != 0 {
		goto L14
	} else {
		goto L203
	}
L201:
	;
	goto L202
L202:
	;
	v708 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 36, 4)))
	v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 40, 4)))
	v711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 4, 4)))
	v712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 8, 4)))
	v713 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v712)), 32, 4)))
	v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 3564, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 3564, 4))) = v714 + int32(1)
	v718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 8, 4)))
	v719 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v718)), 32, 4)))
	v720 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 10112, 8)))
	v722 = v720 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 10112, 8))) = v722
	v724 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 48, 4)))
	v725 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 4544, 8)))
	if base.Ui64(v725) < base.Ui64(v722) {
		goto L204
	} else {
		goto L205
	}
L203:
	;
	goto L202
L204:
	;
	F__ZN3THD31killed_for_exceeding_limit_rowsEv(m, v719)
	mBase = m.M
	v728 = m.ExcPending
	if v728 != 0 {
		goto L14
	} else {
		goto L207
	}
L205:
	;
	goto L206
L206:
	;
	v729 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 1064, 4)))
	if v729 == int32(0) {
		goto L209
	} else {
		goto L210
	}
L207:
	;
	goto L206
L208:
	;
	if v793 != 0 {
		v1097 = v793
		goto L168
	} else {
		goto L227
	}
L209:
	;
	v732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 0, 4)))
	v733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732)), 652, 4)))
	v734 = m.T0[v733].(func(*base.Module, int32, int32, int32) int32)(m, v711, v710, v709)
	mBase = m.M
	v735 = m.ExcPending
	if v735 != 0 {
		goto L14
	} else {
		goto L212
	}
L210:
	;
	goto L211
L211:
	;
	v736 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 8, 4)))
	v737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v736)), 32, 4)))
	v740 = m.G0
	v742 = v740 - int32(16)
	m.G0 = v742
	v745 = F_gettimeofday(m, v742)
	mBase = m.M
	if v745 == int32(0) {
		goto L215
	} else {
		goto L216
	}
L212:
	;
	v793 = v734
	goto L208
L213:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729)), 16, 8))) = v757
	v764 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 10640, 4)))
	if v764 != 0 {
		goto L219
	} else {
		goto L220
	}
L214:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396856, 0, 8))) = v757
	m.G0 = v742 + int32(16)
	goto L213
L215:
	;
	v748 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 8, 8)))
	v749 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 0, 8)))
	v757 = v748 + v749*int64(1000000)
	goto L214
L216:
	;
	goto L217
L217:
	;
	v754 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396856, 0, 8)))
	v757 = v754 + int64(1)
	goto L214
L218:
	;
	v772 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 0, 4)))
	v773 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v772)), 652, 4)))
	v774 = m.T0[v773].(func(*base.Module, int32, int32, int32) int32)(m, v711, v710, v709)
	mBase = m.M
	v775 = m.ExcPending
	if v775 != 0 {
		goto L14
	} else {
		goto L222
	}
L219:
	;
	v765 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764)), 0, 8)))
	v766 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 10648, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764)), 0, 8))) = v765 + (v757 - v766)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 10640, 4))) = int32(0)
	goto L221
L220:
	;
	goto L221
L221:
	;
	goto L218
L222:
	;
	v776 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 1064, 4)))
	v777 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 8, 4)))
	v778 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v777)), 32, 4)))
	v780 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 0, 8))) = v780 + int64(1)
	v784 = F_my_timer_microseconds(m)
	mBase = m.M
	v785 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 16, 8)))
	v787 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 8, 8))) = v784 - v785 + v787
	F__Z24process_gap_time_trackerP3THDy(m, v778, v784)
	mBase = m.M
	v791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 24, 4)))
	if v791 != 0 {
		goto L224
	} else {
		goto L225
	}
L223:
	;
	v793 = v774
	goto L208
L224:
	;
	F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery(m, v778, v791, v784)
	mBase = m.M
	goto L226
L225:
	;
	goto L226
L226:
	;
	goto L223
L227:
	;
	v800 = v690
	v802 = int32(0)
	goto L231
L228:
	;
	v1049 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v983)), 0, 4)))
	v1051 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1049+v1048)), 0, 4)))
	v1052 = m.T0[v1051].(func(*base.Module, int32) int32)(m, v983)
	mBase = m.M
	v1053 = m.ExcPending
	if v1053 != 0 {
		goto L14
	} else {
		goto L282
	}
L229:
	;
	v1043 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v983)), 352, 4))) = v1043
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v983)), 404, 4))) = v1043
	v1048 = int32(644)
	goto L228
L230:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v983)), 388, 4))) = int32(64)
	v1036 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v983)), 404, 4))) = v1036
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v983)), 352, 4))) = v1036
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v983)), 332, 4))) = v1036
	v1048 = int32(636)
	goto L228
L231:
	;
	v813 = v800 - int64(1)
	if v813 != int64(0) {
		goto L233
	} else {
		goto L234
	}
L232:
	;
	if v802&int32(1) == int32(0) {
		goto L175
	} else {
		goto L276
	}
L233:
	;
	v819 = v813
	goto L236
L234:
	;
	goto L235
L235:
	;
	goto L232
L236:
	;
	v831 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v832 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v831)), 36, 4)))
	v833 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v831)), 4, 4)))
	v834 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v833)), 8, 4)))
	v835 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v834)), 32, 4)))
	v836 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v835)), 3568, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v835)), 3568, 4))) = v836 + int32(1)
	v840 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v833)), 8, 4)))
	v841 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 32, 4)))
	v842 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v841)), 10112, 8)))
	v844 = v842 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v841)), 10112, 8))) = v844
	v846 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v841)), 48, 4)))
	v847 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v846)), 4544, 8)))
	if base.Ui64(v847) < base.Ui64(v844) {
		goto L238
	} else {
		goto L239
	}
L237:
	;
	goto L235
L238:
	;
	F__ZN3THD31killed_for_exceeding_limit_rowsEv(m, v841)
	mBase = m.M
	v850 = m.ExcPending
	if v850 != 0 {
		goto L14
	} else {
		goto L241
	}
L239:
	;
	goto L240
L240:
	;
	v851 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v833)), 1064, 4)))
	if v851 == int32(0) {
		goto L243
	} else {
		goto L244
	}
L241:
	;
	goto L240
L242:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v949
	if v949 == int32(0) {
		goto L268
	} else {
		goto L269
	}
L243:
	;
	v854 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v833)), 0, 4)))
	v855 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 648, 4)))
	v856 = m.T0[v855].(func(*base.Module, int32, int32) int32)(m, v833, v832)
	mBase = m.M
	v857 = m.ExcPending
	if v857 != 0 {
		goto L14
	} else {
		goto L246
	}
L244:
	;
	goto L245
L245:
	;
	v858 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v833)), 8, 4)))
	v859 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v858)), 32, 4)))
	v862 = m.G0
	v864 = v862 - int32(16)
	m.G0 = v864
	v867 = F_gettimeofday(m, v864)
	mBase = m.M
	if v867 == int32(0) {
		goto L249
	} else {
		goto L250
	}
L246:
	;
	v949 = v856
	goto L242
L247:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v851)), 16, 8))) = v879
	v886 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v859)), 10640, 4)))
	if v886 != 0 {
		goto L253
	} else {
		goto L254
	}
L248:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396856, 0, 8))) = v879
	m.G0 = v864 + int32(16)
	goto L247
L249:
	;
	v870 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v864)), 8, 8)))
	v871 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v864)), 0, 8)))
	v879 = v870 + v871*int64(1000000)
	goto L248
L250:
	;
	goto L251
L251:
	;
	v876 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396856, 0, 8)))
	v879 = v876 + int64(1)
	goto L248
L252:
	;
	v894 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v833)), 0, 4)))
	v895 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v894)), 648, 4)))
	v896 = m.T0[v895].(func(*base.Module, int32, int32) int32)(m, v833, v832)
	mBase = m.M
	v897 = m.ExcPending
	if v897 != 0 {
		goto L14
	} else {
		goto L256
	}
L253:
	;
	v887 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v886)), 0, 8)))
	v888 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v859)), 10648, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v886)), 0, 8))) = v887 + (v879 - v888)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v859)), 10640, 4))) = int32(0)
	goto L255
L254:
	;
	goto L255
L255:
	;
	goto L252
L256:
	;
	v898 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v833)), 8, 4)))
	v899 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v898)), 32, 4)))
	v900 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v833)), 1064, 4)))
	v901 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900)), 0, 8))) = v901 + int64(1)
	v907 = m.G0
	v909 = v907 - int32(16)
	m.G0 = v909
	v912 = F_gettimeofday(m, v909)
	mBase = m.M
	if v912 == int32(0) {
		goto L259
	} else {
		goto L260
	}
L257:
	;
	v929 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900)), 16, 8)))
	v931 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900)), 8, 8))) = v924 - v929 + v931
	v935 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v899)), 10640, 4)))
	if v935 != 0 {
		goto L263
	} else {
		goto L264
	}
L258:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396856, 0, 8))) = v924
	m.G0 = v909 + int32(16)
	goto L257
L259:
	;
	v915 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v909)), 8, 8)))
	v916 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v909)), 0, 8)))
	v924 = v915 + v916*int64(1000000)
	goto L258
L260:
	;
	goto L261
L261:
	;
	v921 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396856, 0, 8)))
	v924 = v921 + int64(1)
	goto L258
L262:
	;
	v943 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900)), 24, 4)))
	if v943 == int32(0) {
		v949 = v896
		goto L242
	} else {
		goto L266
	}
L263:
	;
	v936 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v935)), 0, 8)))
	v937 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v899)), 10648, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v935)), 0, 8))) = v936 + (v924 - v937)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v899)), 10640, 4))) = int32(0)
	goto L265
L264:
	;
	goto L265
L265:
	;
	goto L262
L266:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v899)), 10648, 8))) = v924
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v899)), 10640, 4))) = v943
	goto L267
L267:
	;
	v949 = v896
	goto L242
L268:
	;
	v989 = v819 - int64(1)
	if v989 != int64(0) {
		v819 = v989
		goto L236
	} else {
		goto L275
	}
L269:
	;
	if v949 == int32(121) {
		goto L268
	} else {
		goto L270
	}
L270:
	;
	v958 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 15, 1))) = uint8(v958)
	v960 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v961 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v960)), 4, 4)))
	v963 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v961)), 0, 4)))
	v964 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v963)), 96, 4)))
	v965 = m.T0[v964].(func(*base.Module, int32, int32, int32) int32)(m, v961, v949, int32(3))
	mBase = m.M
	v966 = m.ExcPending
	if v966 != 0 {
		goto L14
	} else {
		goto L271
	}
L271:
	;
	if v965 == int32(0) {
		goto L268
	} else {
		goto L272
	}
L272:
	;
	v969 = int32(1)
	v970 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v971 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v972 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	v973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v977 = F__Z35create_internal_tmp_table_from_heapP3THDP5TABLEP18st_maria_columndefPS4_ibPb(m, v970, v971, v972, l0+int32(84), v973, v969, v18+int32(15))
	mBase = m.M
	v978 = m.ExcPending
	if v978 != 0 {
		goto L14
	} else {
		goto L273
	}
L273:
	;
	if v977 == int32(0) {
		v800 = v819
		v802 = v969
		goto L231
	} else {
		goto L274
	}
L274:
	;
	v981 = int32(1)
	v982 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v983 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v982)), 4, 4)))
	v984 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v983)), 404, 4)))
	switch v984 - v981 {
	case 0:
		goto L230
	case 1:
		goto L229
	default:
		v1160 = v981
		goto L20
	}
L275:
	;
	goto L237
L276:
	;
	v1011 = int32(1)
	v1012 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v1013 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1012)), 4, 4)))
	v1015 = F__ZN7handler22ha_rnd_init_with_errorEb(m, v1013, v1011)
	mBase = m.M
	v1016 = m.ExcPending
	if v1016 != 0 {
		goto L14
	} else {
		goto L277
	}
L277:
	;
	if v1015 != 0 {
		v1160 = v1011
		goto L20
	} else {
		goto L278
	}
L278:
	;
	v1017 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v1018 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1017)), 116, 4)))
	v1019 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v1020 = int32(2)
	v1025 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1018+v1019<<(uint(v1020)%32)-int32(4))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v1025
	if v1019 == v1020 {
		goto L279
	} else {
		goto L280
	}
L279:
	;
	v1030 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1017)), 116, 4)))
	v1031 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1030)), 0, 4)))
	v1032 = v1031
	goto L281
L280:
	;
	v1032 = int32(0)
	goto L281
L281:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4))) = v1032
	goto L175
L282:
	;
	v1160 = v981
	goto L20
L283:
	;
	if v1072 == int32(0) {
		goto L173
	} else {
		goto L284
	}
L284:
	;
	goto L174
L285:
	;
	v1094 = v1077
	goto L287
L286:
	;
	v1094 = int32(0)
	goto L287
L287:
	;
	v1097 = v1094
	goto L168
L288:
	;
	v1122 = v1097
	goto L21
L289:
	;
	v1148 = int32(0)
	if v1122 == v1148 {
		v1160 = v1148
		goto L20
	} else {
		goto L292
	}
L290:
	;
	v1137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v1138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1137)), 0, 4)))
	v1139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 424, 4)))
	if v1139 == int32(0) {
		goto L289
	} else {
		goto L291
	}
L291:
	;
	v1142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1137)), 36, 4)))
	v1143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 288, 4)))
	base.MemoryCopy(m, v1142, v1143, v1139)
	goto L289
L292:
	;
	v1151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v1152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1151)), 4, 4)))
	v1154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1152)), 0, 4)))
	v1155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1154)), 40, 4)))
	m.T0[v1155].(func(*base.Module, int32, int32, int32))(m, v1152, v1122, int32(0))
	mBase = m.M
	v1157 = m.ExcPending
	if v1157 != 0 {
		goto L14
	} else {
		goto L293
	}
L293:
	;
	v1160 = int32(1)
	goto L20
}
func F__ZN15wait_for_commit6wakeupEi(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v35 int32
	_ = v35
	v3 = F___pthread_mutex_lock(m, l0)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = l1
	v5 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(88), 4))), uint32(v5))
	v9 = l0 + int32(28)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	if v11 == v5 {
		v15 = F___private_cond_signal(m, v9, int32(1))
		mBase = m.M
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
		if v16 != 0 {
			v18 = l0 + int32(36)
			for {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
				v25 = base.AtomicRmwCmpxchg32(m, v18, int32(0), v21, v21+int32(1))
				if v21 != v25 {
					continue
				} else {
					break
				}
				break
			}
			F___wasilibc_futex_wake_wasix(m, v18, int32(1))
			mBase = m.M
		} else {
		}
	}
	v35 = F___pthread_mutex_unlock(m, l0)
	mBase = m.M
	return
}
func F__ZN16AbstractCallbackD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int64
	_ = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16859464)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v5 != 0 {
		if v5 == int32(0) {
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v9 == int32(0) {
			} else {
				v13 = F_malloc_usable_size(m, v5)
				mBase = m.M
				v16 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v13))
			}
		}
		F_dlfree(m, v5)
		mBase = m.M
	} else {
	}
	return l0
}
func F__ZN16Json_schema_enum14handle_keywordEP3THDP11st_mem_rootP16st_json_engine_tPKcS7_P4ListI19Json_schema_keywordE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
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
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v97 int32
	_ = v97
	var v100 int64
	_ = v100
	var v106 int32
	_ = v106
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
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v275 int32
	_ = v275
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v284 int32
	_ = v284
	var v288 int32
	_ = v288
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v324 int32
	_ = v324
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v335 int64
	_ = v335
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v351 int32
	_ = v351
	var v354 int32
	_ = v354
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v367 int32
	_ = v367
	var v374 int32
	_ = v374
	var v385 int32
	_ = v385
	var v392 int32
	_ = v392
	v8 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(80)
	m.G0 = v17
	F_mem_root_dynamic_array_init(m, l2, v8, l0+int32(164), int32(4), v8)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v28 = int32(0)
	v30 = l0 + int32(204)
	F_mem_root_dynamic_array_init(m, l2, v28, v30, int32(4), v28)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v35 = int32(1)
	v36 = int32(0)
	v38 = l0 + int32(32)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v47 = F_my_hash_init2(m, v36, v38, v36, v40, int32(1024), v36, v36, int32(8921), v36, v36)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L1
	} else {
		goto L5
	}
L4:
	;
	m.G0 = v17 + int32(80)
	return v392
L5:
	;
	if v47 != 0 {
		v392 = v35
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	if v49 == int32(2) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v55 = v17 + int32(60)
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 96, 4)))
	v64 = v8
	goto L10
L8:
	;
	goto L9
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 48, 4))) = int32(8571057)
	F_my_error(m, int32(4193), int32(0), v17+int32(48))
	mBase = m.M
	v385 = m.ExcPending
	if v385 != 0 {
		goto L1
	} else {
		goto L112
	}
L10:
	;
	v71 = F_json_scan_next(m, l3)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L1
	} else {
		goto L14
	}
L11:
	;
	v392 = v35
	goto L4
L12:
	;
	if v309 == int32(0) {
		v64 = v78
		goto L10
	} else {
		goto L111
	}
L13:
	;
	if v64 != 0 {
		v392 = int32(0)
		goto L4
	} else {
		goto L109
	}
L14:
	;
	if v71 != 0 {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 96, 4)))
	if v73 < v56 {
		goto L13
	} else {
		goto L16
	}
L16:
	;
	v75 = F_json_read_value(m, l3)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L1
	} else {
		goto L17
	}
L17:
	;
	if v75 != 0 {
		v392 = v35
		goto L4
	} else {
		goto L18
	}
L18:
	;
	v78 = v64 + int32(1)
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	if int32(5) <= v79 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v84 = int32(1) << (uint(v79) % 32)
	if v82&v84 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	goto L21
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 76, 4))) = int32(1)
	v100 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 8))) = v100
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 6, 8))) = v100
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 4))) = int32(8953159)
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 52, 4))) = v106
	goto L27
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v84 | v82
	v64 = v78
	goto L10
L23:
	;
	goto L24
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = int32(8571057)
	F_my_error(m, int32(4193), int32(0), v17+int32(16))
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L1
	} else {
		goto L25
	}
L25:
	;
	v392 = v35
	goto L4
L26:
	;
	v354 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 72, 1))))
	if v354 != int32(1) {
		v392 = v35
		goto L4
	} else {
		goto L103
	}
L27:
	;
	F__Z26json_get_normalized_stringP16st_json_engine_tP6StringPiP11st_mem_rootS0_P25st_mem_root_dynamic_array(m, l3, v17+int32(52), v17+int32(76), l0+int32(100), v30)
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	goto L26
L29:
	;
	v334 = int32(m.ExcTag)
	v335 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v17
	v338 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 72, 1))))
	if v338 == int32(1) {
		goto L95
	} else {
		goto L96
	}
L30:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 76, 4)))
	if v114 != 0 {
		goto L26
	} else {
		goto L31
	}
L31:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 60, 4)))
	v119 = F_alloc_root(m, v115, v116+int32(1))
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L29
	} else {
		goto L32
	}
L32:
	;
	if v119 == int32(0) {
		goto L26
	} else {
		goto L33
	}
L33:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 60, 4)))
	v125 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+v123)), 0, 1))) = uint8(v125)
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 60, 4)))
	if (v119^v127)&int32(3) != 0 {
		goto L39
	} else {
		goto L40
	}
L34:
	;
	v304 = F_strlen(m, v119)
	mBase = m.M
	v305 = F_my_hash_search(m, v38, v119, v304)
	mBase = m.M
	v306 = m.ExcPending
	if v306 != 0 {
		goto L29
	} else {
		goto L83
	}
L35:
	;
	if v295 != 0 {
		goto L80
	} else {
		goto L81
	}
L36:
	;
	v295 = int32(0)
	v297 = v288
	goto L35
L37:
	;
	v269 = v261
	v270 = v262
	v271 = v263
	goto L74
L38:
	;
	if v251 == int32(0) {
		v288 = v252
		goto L36
	} else {
		goto L73
	}
L39:
	;
	v251 = v128
	v252 = v119
	v253 = v127
	goto L38
L40:
	;
	goto L41
L41:
	;
	v137 = int32(0)
	v138 = base.B2i32(v128 != v137)
	if v127&int32(3) == v137 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	if v215 == int32(0) {
		v288 = v213
		goto L36
	} else {
		goto L64
	}
L43:
	;
	v212 = v128
	v213 = v119
	v214 = v127
	v215 = v138
	goto L42
L44:
	;
	goto L45
L45:
	;
	if v128 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v212 = v128
	v213 = v119
	v214 = v127
	v215 = v138
	goto L42
L47:
	;
	goto L48
L48:
	;
	v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 1))) = uint8(v145)
	if v145 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v295 = v128
	v297 = v119
	goto L35
L50:
	;
	goto L51
L51:
	;
	v149 = int32(1)
	v150 = v119 + v149
	v152 = v128 - v149
	v153 = int32(0)
	v156 = v127 + v149
	if v156&int32(3) == v153 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v212 = v152
	v213 = v150
	v214 = v156
	v215 = base.B2i32(v152 != v153)
	goto L42
L53:
	;
	if v152 == int32(0) {
		goto L52
	} else {
		goto L54
	}
L54:
	;
	v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))) = uint8(v163)
	if v163 == int32(0) {
		v295 = v152
		v297 = v150
		goto L35
	} else {
		goto L55
	}
L55:
	;
	v167 = int32(2)
	v168 = v119 + v167
	v170 = v128 - v167
	v171 = int32(0)
	v174 = v127 + v167
	if v174&int32(3) == v171 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v212 = v170
	v213 = v168
	v214 = v174
	v215 = base.B2i32(v170 != v171)
	goto L42
L57:
	;
	if v170 == int32(0) {
		goto L56
	} else {
		goto L58
	}
L58:
	;
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 1))) = uint8(v181)
	if v181 == int32(0) {
		v295 = v170
		v297 = v168
		goto L35
	} else {
		goto L59
	}
L59:
	;
	v185 = int32(3)
	v186 = v119 + v185
	v188 = v128 - v185
	v189 = int32(0)
	v192 = v127 + v185
	if v192&v185 == v189 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v212 = v188
	v213 = v186
	v214 = v192
	v215 = base.B2i32(v188 != v189)
	goto L42
L61:
	;
	if v188 == int32(0) {
		goto L60
	} else {
		goto L62
	}
L62:
	;
	v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 1))) = uint8(v199)
	if v199 == int32(0) {
		v295 = v188
		v297 = v186
		goto L35
	} else {
		goto L63
	}
L63:
	;
	v203 = int32(4)
	v208 = v128 - v203
	v212 = v208
	v213 = v119 + v203
	v214 = v127 + v203
	v215 = base.B2i32(v208 != int32(0))
	goto L42
L64:
	;
	v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 1))))
	if v219 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v295 = v212
	v297 = v213
	goto L35
L66:
	;
	goto L67
L67:
	;
	if base.Ui32(v212) < base.Ui32(int32(4)) {
		v251 = v212
		v252 = v213
		v253 = v214
		goto L38
	} else {
		goto L68
	}
L68:
	;
	v226 = v212
	v227 = v213
	v228 = v214
	goto L69
L69:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 4)))
	v236 = int32(-2139062144)
	if (int32(16843008)-v233|v233)&v236 != v236 {
		v261 = v226
		v262 = v227
		v263 = v228
		goto L37
	} else {
		goto L71
	}
L70:
	;
	v251 = v246
	v252 = v242
	v253 = v244
	goto L38
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4))) = v233
	v241 = int32(4)
	v242 = v227 + v241
	v244 = v228 + v241
	v246 = v226 - v241
	if base.Ui32(int32(3)) < base.Ui32(v246) {
		v226 = v246
		v227 = v242
		v228 = v244
		goto L69
	} else {
		goto L72
	}
L72:
	;
	goto L70
L73:
	;
	v261 = v251
	v262 = v252
	v263 = v253
	goto L37
L74:
	;
	v275 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 1))) = uint8(v275)
	if v275 == int32(0) {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	v288 = v280
	goto L36
L76:
	;
	v295 = v269
	v297 = v270
	goto L35
L77:
	;
	goto L78
L78:
	;
	v279 = int32(1)
	v280 = v270 + v279
	v284 = v269 - v279
	if v284 != 0 {
		v269 = v284
		v270 = v280
		v271 = v271 + v279
		goto L74
	} else {
		goto L79
	}
L79:
	;
	goto L75
L80:
	;
	base.MemoryFill(m, v297, int32(0), v295)
	goto L82
L81:
	;
	goto L82
L82:
	;
	goto L34
L83:
	;
	if v305 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v309 = F_my_hash_insert(m, v38, v119)
	mBase = m.M
	v310 = m.ExcPending
	if v310 != 0 {
		goto L29
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4))) = int32(8571057)
	F_my_error(m, int32(4193), int32(0), v17+int32(32))
	mBase = m.M
	v332 = m.ExcPending
	if v332 != 0 {
		goto L29
	} else {
		goto L94
	}
L87:
	;
	v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 72, 1))))
	if v311 != int32(1) {
		goto L12
	} else {
		goto L88
	}
L88:
	;
	v314 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 72, 1))) = uint8(v314)
	goto L89
L89:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 4)))
	F_my_free(m, v316)
	mBase = m.M
	v318 = m.ExcPending
	if v318 != 0 {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v324 = m.ExcPending
	if v324 != 0 {
		goto L29
	} else {
		goto L93
	}
L92:
	;
	goto L12
L93:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L94:
	;
	goto L28
L95:
	;
	v341 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 72, 1))) = uint8(v341)
	goto L98
L96:
	;
	goto L97
L97:
	;
	{
		m.ExcTag = uint32(v334)
		m.ExcVals[0] = uint64(v335)
		m.ExcPending = 1
	}
	goto L1
L98:
	;
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 4)))
	F_my_free(m, v343)
	mBase = m.M
	v345 = m.ExcPending
	if v345 != 0 {
		goto L100
	} else {
		goto L101
	}
L99:
	;
	goto L97
L100:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v351 = m.ExcPending
	if v351 != 0 {
		goto L1
	} else {
		goto L102
	}
L101:
	;
	goto L99
L102:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L103:
	;
	v357 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 72, 1))) = uint8(v357)
	goto L104
L104:
	;
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 4)))
	F_my_free(m, v359)
	mBase = m.M
	v361 = m.ExcPending
	if v361 != 0 {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v367 = m.ExcPending
	if v367 != 0 {
		goto L1
	} else {
		goto L108
	}
L107:
	;
	v392 = v35
	goto L4
L108:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L109:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(8571057)
	F_my_error(m, int32(4193), int32(0), v17)
	mBase = m.M
	v374 = m.ExcPending
	if v374 != 0 {
		goto L1
	} else {
		goto L110
	}
L110:
	;
	v392 = int32(1)
	goto L4
L111:
	;
	goto L11
L112:
	;
	v392 = v35
	goto L4
}
func F__ZN16Json_schema_type8validateEPK16st_json_engine_tP11st_mem_rootPKhS6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	return base.B2i32(int32(base.Ui32(v6)>>(uint(v7)%32))&int32(1) == int32(0))
}
func F__ZN16Protocol_discard11store_floatEfj(m *base.Module, l0 int32, l1 float32, l2 int32) int32 {
	return int32(0)
}
func F__ZN16Query_arena_stmtD2Ev(m *base.Module, l0 int32) {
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
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v4 != 0 {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 20, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 8, 4))) = v6
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4))) = v8
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 24, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 12, 4))) = v10
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 20, 4))) = v12
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16, 4))) = v14
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 24, 4))) = v16
	} else {
	}
	return
}
func F__ZN16Transparent_file9read_nextEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v17 int64
	_ = v17
	var v22 int64
	_ = v22
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v9 = F_my_read(m, v5, v6, v7, int32(0))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int64(0)
	} else {
		if base.Ui32(v9-int32(1)) <= base.Ui32(int32(-3)) {
			v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v17
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v17 + base.I64_extend_i32_u(v9)
			v22 = v17
		} else {
			v22 = int64(-1)
		}
		return v22
	}
}
func F__ZN16fmt_locale_commaD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int64
	_ = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16503504)
	v4 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 23, 1))))
	if v4 < int32(0) {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		F___wrap_free(m, v8)
		mBase = m.M
	} else {
	}
	if l0 == int32(0) {
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
		if v13 == int32(0) {
		} else {
			v17 = F_malloc_usable_size(m, l0)
			mBase = m.M
			v20 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v17))
		}
	}
	F_dlfree(m, l0)
	mBase = m.M
	return
}
func F__ZN16pending_lsn_fifo11add_to_fifoEyyy(m *base.Module, l0 int64, l1 int64, l2 int64) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int64
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v42 int64
	_ = v42
	var v49 int32
	_ = v49
	var v50 int64
	_ = v50
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v68 int64
	_ = v68
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v84 int64
	_ = v84
	var v85 int64
	_ = v85
	var v90 int32
	_ = v90
	var v94 int64
	_ = v94
	var v97 int64
	_ = v97
	var v98 int64
	_ = v98
	var v100 int64
	_ = v100
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v108 int64
	_ = v108
	var v112 int64
	_ = v112
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v142 int32
	_ = v142
	var v145 int64
	_ = v145
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v180 int32
	_ = v180
	v9 = F___pthread_mutex_lock(m, int32(27589428))
	mBase = m.M
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614384, 0, 8)))
	if base.Ui64(l0) <= base.Ui64(v11) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v180 = F___pthread_mutex_unlock(m, int32(27589428))
	mBase = m.M
	return
L2:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614400, 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614404, 0, 4)))
	if v14 != v16+int32(1024) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v22 = v14 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614400, 0, 4))) = v22
	v24 = v22
	goto L5
L4:
	;
	v24 = v14
	goto L5
L5:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614384, 0, 8))) = l0
	v32 = (v24 - int32(1)) & int32(1023) * int32(24)
	v34 = v32 + int32(27589800)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 8))) = l1
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 8))) = l0
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(27589816))), 0, 8))) = l2
	v42 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746192), int32(0), 8)))))
	if v24 == v16 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v145 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614376, 0, 8)))
	if v145 != int64(0) {
		goto L1
	} else {
		goto L33
	}
L7:
	;
	v49 = v16&int32(1023)*int32(24) + int32(27589800)
	v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 8)))
	if base.Ui64(v42) < base.Ui64(v50) {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v53 = v16 + int32(1)
	if v24 == v53 {
		v76 = v24
		v79 = v49
		goto L9
	} else {
		goto L10
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614404, 0, 4))) = v76
	v84 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589512), int32(0), 8)))))
	v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 8)))
	if base.Ui64(v84) <= base.Ui64(v85+int64(1)) {
		goto L17
	} else {
		goto L18
	}
L10:
	;
	v59 = v53
	v61 = v49
	goto L11
L11:
	;
	v67 = v59&int32(1023)*int32(24) + int32(27589800)
	v68 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 8)))
	if base.Ui64(v42) < base.Ui64(v68) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v76 = v24
	v79 = v67
	goto L9
L13:
	;
	v76 = v59
	v79 = v61
	goto L9
L14:
	;
	goto L15
L15:
	;
	v71 = v59 + int32(1)
	if v24 != v71 {
		v59 = v71
		v61 = v67
		goto L11
	} else {
		goto L16
	}
L16:
	;
	goto L12
L17:
	;
	v90 = int32(3)
	v94 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 16, 8)))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, base.I32_wrap_i64(v85)&v90<<(uint(v90)%32), int32(27589536), 8))), uint64(v94))
	v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 8)))
	v98 = v97
	goto L19
L18:
	;
	v98 = v85
	goto L19
L19:
	;
	v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614392, 0, 8)))
	if v98 != v100 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v103 = int32(3)
	v106 = base.I32_wrap_i64(v100) & v103 << (uint(v103) % 32)
	v108 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v106, int32(27589568), 8)))))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v106, int32(27589536), 8))), uint64(v108))
	v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614392, 0, 8))) = v112
	goto L22
L21:
	;
	goto L22
L22:
	;
	v115 = int32(27589456)
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589456, 0, 4)))
	if v117 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	v142 = F___pthread_mutex_unlock(m, int32(27589428))
	mBase = m.M
	return
L24:
	;
	v121 = F___private_cond_signal(m, v115, int32(-1))
	mBase = m.M
	goto L23
L25:
	;
	goto L26
L26:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589456, 12, 4)))
	if v122 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v124 = int32(27589464)
	goto L30
L28:
	;
	goto L29
L29:
	;
	goto L23
L30:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589464, 0, 4)))
	v131 = base.AtomicRmwCmpxchg32(m, v124, int32(0), v127, v127+int32(1))
	if v127 != v131 {
		goto L30
	} else {
		goto L32
	}
L31:
	;
	F___wasilibc_futex_wake_wasix(m, v124, int32(2147483647))
	mBase = m.M
	goto L29
L32:
	;
	goto L31
L33:
	;
	v148 = int32(27589456)
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589456, 0, 4)))
	if v150 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	goto L1
L35:
	;
	v154 = F___private_cond_signal(m, v148, int32(1))
	mBase = m.M
	goto L34
L36:
	;
	goto L37
L37:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589456, 12, 4)))
	if v155 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v157 = int32(27589464)
	goto L41
L39:
	;
	goto L40
L40:
	;
	goto L34
L41:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589464, 0, 4)))
	v164 = base.AtomicRmwCmpxchg32(m, v157, int32(0), v160, v160+int32(1))
	if v160 != v164 {
		goto L41
	} else {
		goto L43
	}
L42:
	;
	F___wasilibc_futex_wake_wasix(m, v157, int32(1))
	mBase = m.M
	goto L40
L43:
	;
	goto L42
}
func F__ZN16row_merge_bulk_tD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v57 int64
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v138 int64
	_ = v138
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v151 int64
	_ = v151
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v184 int32
	_ = v184
	v8 = m.G0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
	goto L3
L1:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L2:
	;
	return l0
L3:
	;
	v15 = v11 + int32(92)
	v17 = int32(0)
	goto L6
L4:
	;
	goto L2
L5:
	;
	m.ExcPending = 0
	m.G0 = v8
	F__ZSt9terminatev(m)
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L60
	} else {
		goto L61
	}
L6:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	if v21 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v112 != int32(-1) {
		goto L38
	} else {
		goto L39
	}
L8:
	;
	goto L7
L9:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v24 == int32(-1) {
		goto L8
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 25, 1))))
	if v37&int32(28) == int32(0) {
		goto L16
	} else {
		goto L17
	}
L12:
	;
	v28 = F_my_close(m, v24, int32(16))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L5
	} else {
		goto L13
	}
L13:
	;
	if v28 != int32(-1) {
		goto L8
	} else {
		goto L14
	}
L14:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8820208), int32(8705381), int32(4467))
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L5
	} else {
		goto L15
	}
L15:
	;
	goto L1
L16:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v45 = v42 + v17*int32(28)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 20, 4)))
	if v46 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L17:
	;
	v106 = v17
	goto L18
L18:
	;
	v15 = v21 + int32(60)
	v17 = v106
	goto L6
L19:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 8, 4)))
	if v60 != 0 {
		goto L23
	} else {
		goto L24
	}
L20:
	;
	F_dlfree(m, v46)
	mBase = m.M
	goto L19
L21:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v50 == int32(0) {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v54 = F_malloc_usable_size(m, v46)
	mBase = m.M
	v57 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v54))
	goto L20
L23:
	;
	v62 = v60
	goto L26
L24:
	;
	goto L25
L25:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v78 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L26:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v59, v62)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L5
	} else {
		goto L28
	}
L27:
	;
	goto L25
L28:
	;
	if v68 != 0 {
		v62 = v68
		goto L26
	} else {
		goto L29
	}
L29:
	;
	goto L27
L30:
	;
	v106 = v17 + int32(1)
	goto L18
L31:
	;
	v83 = v78 + v17<<(uint(int32(4))%32)
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	if v84 == int32(-1) {
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v88 = F_my_close(m, v84, int32(16))
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L5
	} else {
		goto L33
	}
L33:
	;
	if v88 == int32(-1) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8820208), int32(8705381), int32(4467))
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L5
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4))) = int32(-1)
	goto L30
L37:
	;
	goto L1
L38:
	;
	v116 = F_my_close(m, v112, int32(16))
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L5
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v127 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L41:
	;
	if v116 == int32(-1) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8820208), int32(8705381), int32(4467))
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L5
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(-1)
	goto L40
L45:
	;
	goto L1
L46:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v140 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L47:
	;
	F_dlfree(m, v127)
	mBase = m.M
	goto L46
L48:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v131 == int32(0) {
		goto L47
	} else {
		goto L49
	}
L49:
	;
	v135 = F_malloc_usable_size(m, v127)
	mBase = m.M
	v138 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v135))
	goto L47
L50:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v153 != 0 {
		goto L54
	} else {
		goto L55
	}
L51:
	;
	F_dlfree(m, v140)
	mBase = m.M
	goto L50
L52:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v144 == int32(0) {
		goto L51
	} else {
		goto L53
	}
L53:
	;
	v148 = F_malloc_usable_size(m, v140)
	mBase = m.M
	v151 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v148))
	goto L51
L54:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v157 = base.AtomicRmwSub32(m, int32(0), int32(27549892), v155)
	F_my_large_free(m, v153, v155)
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L5
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v161 == int32(0) {
		goto L2
	} else {
		goto L58
	}
L57:
	;
	goto L56
L58:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v167 = base.AtomicRmwSub32(m, int32(0), int32(27549892), v165)
	F_my_large_free(m, v161, v165)
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L5
	} else {
		goto L59
	}
L59:
	;
	goto L4
L60:
	;
	return int32(0)
L61:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN17Aggregator_simple5clearEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 896, 4)))
	m.T0[v4].(func(*base.Module, int32))(m, v2)
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return
	} else {
		return
	}
}
func F__ZN17Cached_item_field13cmp_read_onlyEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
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
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 4)))
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
	if v7 == int32(1) {
		if v6 != 0 {
			v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 102, 1))))
			v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 1))))
			v17 = v12 & v13
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 4)))
			v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 506, 1))))
			v17 = v16
		}
		if v17&int32(255) != 0 {
			v20 = int32(0)
		} else {
			v20 = int32(-1)
		}
		return v20
	} else {
		if v6 != 0 {
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 102, 1))))
			v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 1))))
			v27 = v22 & v23
		} else {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 4)))
			v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 506, 1))))
			v27 = v26
		}
		if v27 != 0 {
			v37 = int32(1)
			return v37
		} else {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 268, 4)))
			v33 = m.T0[v32].(func(*base.Module, int32, int32, int32) int32)(m, v5, v29, v30)
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				return int32(0)
			} else {
				v37 = v33
				return v37
			}
		}
	}
}
func F__ZN17Gis_multi_polygon14init_from_jsonEP16st_json_engine_tbP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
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
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v120 int32
	_ = v120
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v9 != int32(2) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v120 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v120
	return v120
L2:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v13 = int32(1)
	v14 = int32(4)
	v15 = l3 + v14
	v18 = F__ZN13Binary_string7reserveEmm(m, v15, v14, int32(512))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	return v103
L4:
	;
	return int32(0)
L5:
	;
	if v18 != 0 {
		v103 = v13
		goto L3
	} else {
		goto L6
	}
L6:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v22 + int32(4)
	v26 = F_json_scan_next(m, l1)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L4
	} else {
		goto L9
	}
L7:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+v12)), 0, 4))) = v77
	v103 = int32(0)
	goto L3
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4))) = int32(5)
	return int32(1)
L9:
	;
	if v26 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v34 = int32(0)
	goto L13
L11:
	;
	goto L12
L12:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v83 != 0 {
		v103 = v13
		goto L3
	} else {
		goto L31
	}
L13:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	if v38 != 0 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v80 != 0 {
		v103 = int32(1)
		goto L3
	} else {
		goto L29
	}
L15:
	;
	goto L14
L16:
	;
	if v38 != int32(5) {
		goto L1
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v41 = int32(1)
	v42 = F_json_read_value(m, l1)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L4
	} else {
		goto L20
	}
L19:
	;
	v77 = v34
	goto L15
L20:
	;
	if v42 != 0 {
		v103 = v41
		goto L3
	} else {
		goto L21
	}
L21:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v44 != int32(2) {
		goto L1
	} else {
		goto L22
	}
L22:
	;
	v49 = F__ZN13Binary_string7reserveEmm(m, v15, int32(5), int32(512))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L4
	} else {
		goto L23
	}
L23:
	;
	if v49 != 0 {
		v103 = v41
		goto L3
	} else {
		goto L24
	}
L24:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v52 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v51 + v52
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v55)), 0, 1))) = uint8(v52)
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+v60)), 0, 4))) = int32(3)
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v64 + int32(4)
	v68 = F__ZN11Gis_polygon14init_from_jsonEP16st_json_engine_tbP6String(m, l3, l1, l2, l3)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L4
	} else {
		goto L25
	}
L25:
	;
	if v68 != 0 {
		v103 = v41
		goto L3
	} else {
		goto L26
	}
L26:
	;
	v71 = v34 + int32(1)
	v72 = F_json_scan_next(m, l1)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L4
	} else {
		goto L27
	}
L27:
	;
	if v72 == int32(0) {
		v34 = v71
		goto L13
	} else {
		goto L28
	}
L28:
	;
	v77 = v71
	goto L15
L29:
	;
	if v77 != 0 {
		goto L7
	} else {
		goto L30
	}
L30:
	;
	v94 = l1 + int32(16)
	goto L8
L31:
	;
	v94 = l1 + int32(16)
	goto L8
}
func F__ZN17QUICK_SELECT_DESC8get_nextEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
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
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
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
	var v65 int32
	_ = v65
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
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
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v286 int32
	_ = v286
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	v8 = m.G0
	v10 = v8 - int32(48)
	m.G0 = v10
	goto L1
L1:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	if v19 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v300 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4))) = v300
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 4)))
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 260, 4)))
	m.T0[v306].(func(*base.Module, int32, int32, int32))(m, v302, v300, v300)
	mBase = m.M
	v308 = m.ExcPending
	if v308 != 0 {
		goto L11
	} else {
		goto L91
	}
L4:
	;
	m.G0 = v10 + int32(48)
	return v286
L5:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4))) = v73
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4))) = v75
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4))) = v75
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4))) = v78
	if v78 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L6:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 1))))
	if v22&int32(32) == int32(0) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	if v48 == int32(137) {
		goto L5
	} else {
		goto L14
	}
L8:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v46 = F__ZN7handler13ha_index_prevEPh(m, v44, v45)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L11
	} else {
		goto L13
	}
L9:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 112, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+v30*int32(120))), 16, 4)))
	if base.Ui32(v34) < base.Ui32(v27) {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 2))))
	v40 = F__ZN7handler18ha_index_next_sameEPhPKhj(m, v36, v37, v38, v39)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return int32(0)
L12:
	;
	v48 = v40
	goto L7
L13:
	;
	v48 = v46
	goto L7
L14:
	;
	if v48 != 0 {
		v286 = v48
		goto L4
	} else {
		goto L15
	}
L15:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4)))
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 12, 1))))
	if v53&int32(1) != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v286 = int32(0)
	goto L4
L17:
	;
	goto L18
L18:
	;
	v57 = int32(0)
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	v60 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 2))))
	v61 = F__Z7key_cmpP16st_key_part_infoPKhj(m, v58, v59, v60)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L11
	} else {
		goto L19
	}
L19:
	;
	if int32(0) < v61 {
		v286 = v57
		goto L4
	} else {
		goto L20
	}
L20:
	;
	if v61 != 0 {
		goto L5
	} else {
		goto L21
	}
L21:
	;
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 12, 1))))
	if v65&int32(4) == int32(0) {
		v286 = v57
		goto L4
	} else {
		goto L22
	}
L22:
	;
	goto L5
L23:
	;
	v286 = int32(137)
	goto L4
L24:
	;
	goto L25
L25:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v83
	v85 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 8, 2))))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v86
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v85
	v90 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 12, 2))))
	if v90&int32(4) != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v99 = int32(3)
	goto L28
L27:
	;
	v99 = int32(base.Ui32(v90^int32(-1))>>(uint(int32(5))%32)) & int32(1)
	goto L28
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4))) = v99
	v101 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 10, 2))))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 4)))
	v105 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 12, 2))))
	if v105&int32(8) != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v108 = int32(4)
	goto L31
L30:
	;
	v108 = int32(3)
	goto L31
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v108
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v102
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v111
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v101
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v118 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 12, 2))))
	if v118&int32(1) != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v121 = int32(0)
	goto L34
L33:
	;
	v121 = v10 + int32(16)
	goto L34
L34:
	;
	if v118&int32(2) != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v125 = int32(0)
	goto L37
L36:
	;
	v125 = v10
	goto L37
L37:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 36, 4)))
	v128 = m.T0[v127].(func(*base.Module, int32, int32, int32) int32)(m, v114, v121, v125)
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L11
	} else {
		goto L38
	}
L38:
	;
	if v128 != 0 {
		v286 = v128
		goto L4
	} else {
		goto L39
	}
L39:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v131 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 12, 2))))
	if v131&int32(2) != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
	v136 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 8, 2))))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v137
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = v136
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = v135
	if v131&int32(4) != 0 {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	goto L42
L42:
	;
	if v131&int32(32) == int32(0) {
		goto L65
	} else {
		goto L66
	}
L43:
	;
	v150 = int32(3)
	goto L45
L44:
	;
	v150 = int32(base.Ui32(v131^int32(-1))>>(uint(int32(5))%32)) & int32(1)
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4))) = v150
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 260, 4)))
	if v136 != 0 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v165 = F__ZN7handler13ha_index_lastEPh(m, v163, v164)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L11
	} else {
		goto L52
	}
L47:
	;
	m.T0[v153].(func(*base.Module, int32, int32, int32))(m, v134, v10+int32(32), int32(1))
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L11
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	v159 = int32(0)
	m.T0[v153].(func(*base.Module, int32, int32, int32))(m, v134, v159, v159)
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L11
	} else {
		goto L51
	}
L50:
	;
	goto L46
L51:
	;
	goto L46
L52:
	;
	if v165 != 0 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	switch v165 - int32(120) {
	case 0, 17:
		goto L3
	default:
		v286 = v165
		goto L4
	}
L54:
	;
	goto L55
L55:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 12, 1))))
	if v170&int32(1) != 0 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v286 = int32(0)
	goto L4
L57:
	;
	goto L58
L58:
	;
	v174 = int32(0)
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4)))
	v177 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 8, 2))))
	v178 = F__Z7key_cmpP16st_key_part_infoPKhj(m, v175, v176, v177)
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L11
	} else {
		goto L59
	}
L59:
	;
	if int32(0) < v178 {
		v286 = v174
		goto L4
	} else {
		goto L60
	}
L60:
	;
	if v178 != 0 {
		goto L3
	} else {
		goto L61
	}
L61:
	;
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 12, 1))))
	if v182&int32(4) == int32(0) {
		v286 = v174
		goto L4
	} else {
		goto L62
	}
L62:
	;
	goto L3
L63:
	;
	if v261 != 0 {
		v286 = v261
		goto L4
	} else {
		goto L83
	}
L64:
	;
	switch v261 - int32(120) {
	case 0, 17:
		goto L3
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16:
		v286 = v261
		goto L4
	default:
		goto L63
	}
L65:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
	v217 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 8, 2))))
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v218
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = v217
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = v216
	if v131&int32(4) != 0 {
		goto L70
	} else {
		goto L71
	}
L66:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 4)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 112, 4)))
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193+v194*int32(120))), 16, 4)))
	if base.Ui32(v198) < base.Ui32(v191) {
		goto L65
	} else {
		goto L67
	}
L67:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v201 = int32(0)
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 4)))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 260, 4)))
	m.T0[v204].(func(*base.Module, int32, int32, int32))(m, v200, v201, v201)
	mBase = m.M
	v206 = m.ExcPending
	if v206 != 0 {
		goto L11
	} else {
		goto L68
	}
L68:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 4, 4)))
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 20, 4)))
	v213 = F__ZN7handler17ha_index_read_mapEPhPKhj16ha_rkey_function(m, v207, v208, v210, v211, int32(0))
	mBase = m.M
	v214 = m.ExcPending
	if v214 != 0 {
		goto L11
	} else {
		goto L69
	}
L69:
	;
	v261 = v213
	goto L64
L70:
	;
	v231 = int32(3)
	goto L72
L71:
	;
	v231 = int32(base.Ui32(v131^int32(-1))>>(uint(int32(5))%32)) & int32(1)
	goto L72
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4))) = v231
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 4)))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 260, 4)))
	if v217 != 0 {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 4, 4)))
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 20, 4)))
	v251 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 12, 2))))
	if v251&int32(8) != 0 {
		goto L79
	} else {
		goto L80
	}
L74:
	;
	m.T0[v234].(func(*base.Module, int32, int32, int32))(m, v215, v10+int32(32), int32(1))
	mBase = m.M
	v239 = m.ExcPending
	if v239 != 0 {
		goto L11
	} else {
		goto L77
	}
L75:
	;
	goto L76
L76:
	;
	v240 = int32(0)
	m.T0[v234].(func(*base.Module, int32, int32, int32))(m, v215, v240, v240)
	mBase = m.M
	v243 = m.ExcPending
	if v243 != 0 {
		goto L11
	} else {
		goto L78
	}
L77:
	;
	goto L73
L78:
	;
	goto L73
L79:
	;
	v254 = int32(4)
	goto L81
L80:
	;
	v254 = int32(7)
	goto L81
L81:
	;
	v255 = F__ZN7handler17ha_index_read_mapEPhPKhj16ha_rkey_function(m, v244, v245, v247, v248, v254)
	mBase = m.M
	v256 = m.ExcPending
	if v256 != 0 {
		goto L11
	} else {
		goto L82
	}
L82:
	;
	v261 = v255
	goto L64
L83:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v265 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 12, 1))))
	if v265&int32(1) != 0 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v279 = int32(0)
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v281 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 12, 2))))
	if v281 != int32(48) {
		v286 = v279
		goto L4
	} else {
		goto L90
	}
L85:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 4)))
	v270 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 8, 2))))
	v271 = F__Z7key_cmpP16st_key_part_infoPKhj(m, v268, v269, v270)
	mBase = m.M
	v272 = m.ExcPending
	if v272 != 0 {
		goto L11
	} else {
		goto L86
	}
L86:
	;
	if int32(0) < v271 {
		goto L84
	} else {
		goto L87
	}
L87:
	;
	if v271 != 0 {
		goto L3
	} else {
		goto L88
	}
L88:
	;
	v275 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 12, 1))))
	if v275&int32(4) != 0 {
		goto L3
	} else {
		goto L89
	}
L89:
	;
	goto L84
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4))) = int32(0)
	v286 = v279
	goto L4
L91:
	;
	goto L1
}
func F__ZN17Querycache_stream14store_safe_strEPKcj(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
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
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	v9 = m.G0
	v11 = v9 - int32(16)
	if l1 != 0 {
		v13 = l2 + int32(1)
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v16 = v14 - v15
		if base.Ui32(int32(4)) <= base.Ui32(v16) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v13
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v67 = v20 + int32(4)
		} else {
			if v15 == v14 {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v25
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 24, 4))) = int32(3)
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				v31 = v29 + v30
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v31
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v29 + v33
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = v13
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v67 = v37 + int32(4)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v13
				if v16 != 0 {
					base.MemoryCopy(m, v15, v11+int32(8), v16)
				} else {
				}
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v45
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 24, 4))) = int32(3)
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				v51 = v49 + v50
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v51
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v49 + v53
				v57 = int32(4) - v16
				if v57 != 0 {
					base.MemoryCopy(m, v51, v11+int32(8)+v16, v57)
				} else {
				}
				v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v67 = v62 + v57
			}
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v67
		v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v70 = v69 - v67
		if base.Ui32(v70) < base.Ui32(l2) {
			v73 = l1
			v74 = l2
			v76 = v70
			v78 = v67
			for {
				if v76 != 0 {
					base.MemoryCopy(m, v78, v73, v76)
				} else {
				}
				v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 16, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v82
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 24, 4))) = int32(3)
				v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				v88 = v86 + v87
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v88
				v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v86 + v90
				v93 = v74 - v76
				v94 = v73 + v76
				v95 = v90 - v87
				if base.Ui32(v95) < base.Ui32(v93) {
					v73 = v94
					v74 = v93
					v76 = v95
					v78 = v88
					continue
				} else {
					break
				}
				break
			}
			v98 = v94
			v99 = v93
			v103 = v88
		} else {
			v98 = l1
			v99 = l2
			v103 = v67
		}
		if v99 != 0 {
			base.MemoryCopy(m, v103, v98, v99)
		} else {
		}
		v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v106 + v99
		return
	} else {
		v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v111 = v109 - v110
		if base.Ui32(int32(4)) <= base.Ui32(v111) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4))) = int32(0)
			v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v116 + int32(4)
			return
		} else {
			if v109 == v110 {
				v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 16, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v122
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 24, 4))) = int32(3)
				v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				v128 = v126 + v127
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v128
				v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v126 + v130
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4))) = int32(0)
				v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v135 + int32(4)
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = int32(0)
				if v111 != 0 {
					base.MemoryCopy(m, v110, v11+int32(12), v111)
				} else {
				}
				v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 16, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v145
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 24, 4))) = int32(3)
				v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				v151 = v149 + v150
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v151
				v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v149 + v153
				v157 = int32(4) - v111
				if v157 != 0 {
					base.MemoryCopy(m, v151, v11+int32(12)+v111, v157)
				} else {
				}
				v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v162 + v157
				return
			}
		}
	}
}
func F__ZN17cmp_item_datetime9make_sameEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v16, v16__h uint64
	_, _ = v16, v16__h
	v3 = m.G0
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v6 = F_alloc_root(m, v4, int32(24))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		m.ExcPending = 0
		m.G0 = v3
		F__ZSt9terminatev(m)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v6 != 0 {
			v16, v16__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v6, int32(8), v16, v16__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = int32(18521900)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16242676)
		} else {
		}
		return v6
	}
}
func F__ZN17partition_elementC2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2, v2__h uint64
	_, _ = v2, v2__h
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v9 int64
	_ = v9
	var v24 int32
	_ = v24
	v2, v2__h = 0x0, 0x0
	v3 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v3
	v5 = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v3
	v9 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v5
	base.Simd_p_v128_store(m, l0, int32(40), v2, v2__h)
	base.Simd_p_v128_store(m, l0, int32(56), v2, v2__h)
	base.Simd_p_v128_store(m, l0, int32(72), v2, v2__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v3
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = v9
	v24 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 1))) = uint8(v24)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = int32(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))) = uint8(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(65535)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l0 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = l0 + int32(16)
	return l0
}
func F__ZN18Incident_log_event17write_data_headerEP16Log_event_writer(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 14, 2))) = uint16(v9)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if v11 != 0 {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
		v16 = F_crc32_z(m, v12, v7+int32(14), int32(2))
		mBase = m.M
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v16
	} else {
	}
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v19 = int32(1)
	v21 = l1 + v18>>(uint(v19)%32)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v18&v19 != 0 {
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+v22)), 0, 4)))
		v31 = v30
	} else {
		v31 = v22
	}
	v32 = m.T0[v31].(func(*base.Module, int32, int32, int32) int32)(m, v21, v7+int32(14), int32(2))
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		return int32(0)
	} else {
		m.G0 = v7 + int32(16)
		return base.B2i32(v32 != int32(0))
	}
}
func F__ZN18Open_table_contextC2EP3THDj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int64
	_ = v8
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	v4 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l1
	v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 380, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v8
	if l2&int32(2048) == v4 {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2128, 4)))
		v16 = v15
	} else {
		v16 = int32(31536000)
	}
	v17 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v16
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 380, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 384, 4)))
	if v22|v23 == v17 {
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 388, 4)))
		v30 = base.B2i32(v27 != int32(0))
	} else {
		v30 = int32(1)
	}
	v31 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v31
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 30, 2))) = uint16(v31)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))) = uint8(v30)
	return l0
}
func F__ZN18Table_check_intact5checkEP5TABLEPK18st_table_field_def(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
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
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v254 int32
	_ = v254
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v296 int32
	_ = v296
	var v300 int32
	_ = v300
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v351 int32
	_ = v351
	var v354 int32
	_ = v354
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v427 int32
	_ = v427
	var v430 int32
	_ = v430
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v449 int32
	_ = v449
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v472 int32
	_ = v472
	var v478 int32
	_ = v478
	var v482 int32
	_ = v482
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v491 int32
	_ = v491
	var v497 int32
	_ = v497
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v506 int32
	_ = v506
	var v508 int32
	_ = v508
	var v510 int32
	_ = v510
	var v512 int32
	_ = v512
	var v514 int32
	_ = v514
	var v521 int32
	_ = v521
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v535 int32
	_ = v535
	var v538 int32
	_ = v538
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v547 int32
	_ = v547
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v563 int32
	_ = v563
	var v577 int32
	_ = v577
	var v587 int32
	_ = v587
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v594 int32
	_ = v594
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v600 int32
	_ = v600
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v609 int32
	_ = v609
	var v612 int32
	_ = v612
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v621 int32
	_ = v621
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v626 int32
	_ = v626
	var v627 int32
	_ = v627
	var v628 int32
	_ = v628
	var v635 int32
	_ = v635
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v648 int32
	_ = v648
	var v652 int32
	_ = v652
	var v653 int32
	_ = v653
	var v657 int32
	_ = v657
	var v660 int32
	_ = v660
	var v664 int32
	_ = v664
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v669 int32
	_ = v669
	var v671 int32
	_ = v671
	var v672 int32
	_ = v672
	var v674 int32
	_ = v674
	var v675 int32
	_ = v675
	var v676 int32
	_ = v676
	var v681 int32
	_ = v681
	var v692 int32
	_ = v692
	var v701 int32
	_ = v701
	var v702 int64
	_ = v702
	var v705 int32
	_ = v705
	var v708 int32
	_ = v708
	var v710 int32
	_ = v710
	var v712 int32
	_ = v712
	var v718 int32
	_ = v718
	var v732 int32
	_ = v732
	var v742 int32
	_ = v742
	var v743 int32
	_ = v743
	var v745 int32
	_ = v745
	var v748 int32
	_ = v748
	var v750 int32
	_ = v750
	var v752 int32
	_ = v752
	var v758 int32
	_ = v758
	var v769 int32
	_ = v769
	var v776 int32
	_ = v776
	var v777 int32
	_ = v777
	var v778 int32
	_ = v778
	var v781 int32
	_ = v781
	var v782 int32
	_ = v782
	var v786 int32
	_ = v786
	var v787 int32
	_ = v787
	var v791 int32
	_ = v791
	var v795 int32
	_ = v795
	var v796 int32
	_ = v796
	var v800 int32
	_ = v800
	var v801 int32
	_ = v801
	var v802 int32
	_ = v802
	var v803 int32
	_ = v803
	var v805 int32
	_ = v805
	var v807 int32
	_ = v807
	var v808 int32
	_ = v808
	var v811 int32
	_ = v811
	var v812 int32
	_ = v812
	var v820 int32
	_ = v820
	var v822 int32
	_ = v822
	var v823 int32
	_ = v823
	var v826 int32
	_ = v826
	var v827 int32
	_ = v827
	var v832 int32
	_ = v832
	var v838 int32
	_ = v838
	var v839 int32
	_ = v839
	var v840 int32
	_ = v840
	var v843 int32
	_ = v843
	var v844 int32
	_ = v844
	var v851 int32
	_ = v851
	var v853 int32
	_ = v853
	var v855 int32
	_ = v855
	var v856 int32
	_ = v856
	var v858 int32
	_ = v858
	var v860 int32
	_ = v860
	var v861 int32
	_ = v861
	var v862 int32
	_ = v862
	var v866 int32
	_ = v866
	var v867 int32
	_ = v867
	var v871 int32
	_ = v871
	var v874 int32
	_ = v874
	var v878 int32
	_ = v878
	var v879 int32
	_ = v879
	var v880 int32
	_ = v880
	var v881 int32
	_ = v881
	var v883 int32
	_ = v883
	var v885 int32
	_ = v885
	var v887 int32
	_ = v887
	var v890 int32
	_ = v890
	var v892 int32
	_ = v892
	var v893 int32
	_ = v893
	var v894 int32
	_ = v894
	var v895 int32
	_ = v895
	var v896 int32
	_ = v896
	var v898 int32
	_ = v898
	var v899 int32
	_ = v899
	var v902 int32
	_ = v902
	var v913 int32
	_ = v913
	var v914 int32
	_ = v914
	var v915 int32
	_ = v915
	var v918 int32
	_ = v918
	var v926 int32
	_ = v926
	var v938 int32
	_ = v938
	var v947 int32
	_ = v947
	var v966 int32
	_ = v966
	var v967 int32
	_ = v967
	var v970 int32
	_ = v970
	var v971 int32
	_ = v971
	var v972 int32
	_ = v972
	var v973 int32
	_ = v973
	var v977 int32
	_ = v977
	var v978 int32
	_ = v978
	var v982 int32
	_ = v982
	var v986 int32
	_ = v986
	var v987 int32
	_ = v987
	var v991 int32
	_ = v991
	var v992 int32
	_ = v992
	var v993 int32
	_ = v993
	var v994 int32
	_ = v994
	var v996 int32
	_ = v996
	var v998 int32
	_ = v998
	var v999 int32
	_ = v999
	var v1002 int32
	_ = v1002
	var v1003 int32
	_ = v1003
	var v1009 int32
	_ = v1009
	var v1010 int32
	_ = v1010
	var v1011 int32
	_ = v1011
	var v1015 int32
	_ = v1015
	var v1016 int32
	_ = v1016
	var v1020 int32
	_ = v1020
	var v1023 int32
	_ = v1023
	var v1027 int32
	_ = v1027
	var v1028 int32
	_ = v1028
	var v1029 int32
	_ = v1029
	var v1030 int32
	_ = v1030
	var v1032 int32
	_ = v1032
	var v1034 int32
	_ = v1034
	var v1035 int32
	_ = v1035
	var v1036 int32
	_ = v1036
	var v1037 int32
	_ = v1037
	var v1039 int32
	_ = v1039
	var v1040 int32
	_ = v1040
	var v1041 int32
	_ = v1041
	var v1042 int32
	_ = v1042
	var v1052 int32
	_ = v1052
	var v1075 int32
	_ = v1075
	v4 = int32(0)
	v18 = m.G0
	v20 = v18 - int32(1376)
	m.G0 = v20
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 832, 4)))
	if l2 != v23 {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v20 + int32(1376)
	return v1075
L2:
	;
	v1075 = int32(1)
	goto L1
L3:
	;
	v1010 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v777)), 344, 4)))
	v1011 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v822)), 0, 4)))
	if v1011 == int32(0) {
		goto L294
	} else {
		goto L295
	}
L4:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 588, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v25 != v26 {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	goto L6
L6:
	;
	v966 = int32(0)
	v967 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
	if v967 != int32(1) {
		v1075 = v966
		goto L1
	} else {
		goto L276
	}
L7:
	;
	v776 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if v776 != 0 {
		goto L232
	} else {
		goto L233
	}
L8:
	;
	v28 = m.G1
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(372))), 0, 4)))
	goto L11
L9:
	;
	goto L10
L10:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v113 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 348, 2))) = uint16(v113)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 340, 8))) = int64(1099511628800)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 332, 4))) = v20 + int32(350)
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 328, 4))) = v121
	if v25 == v113 {
		v769 = v4
		goto L7
	} else {
		goto L33
	}
L11:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 420, 4)))
	if base.Ui32(v33) <= base.Ui32(int32(120303)) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 2516, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 2232, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	if v39 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	goto L14
L14:
	;
	if v33 != int32(120304) {
		v769 = v4
		goto L7
	} else {
		goto L31
	}
L15:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 588, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(288))), 0, 4))) = int32(120304)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 284, 4))) = v74
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 280, 4))) = v78
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 276, 4))) = v77
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 272, 4))) = v72
	m.T0[v76].(func(*base.Module, int32, int32, int32, int32))(m, l0, int32(1558), v38, v20+int32(272))
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L27
	} else {
		goto L30
	}
L16:
	;
	v71 = v32
	v72 = int32(8953159)
	v74 = v33
	goto L15
L17:
	;
	goto L18
L18:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 172, 4)))
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 184, 1))))
	if v44 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+v43)), 0, 1))))
	if v48 == int32(0) {
		v71 = v32
		v72 = v39
		v74 = v33
		goto L15
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 176, 4)))
	if base.Ui32(v51) <= base.Ui32(v43) {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	goto L21
L23:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 420, 4)))
	v71 = v69
	v72 = v68
	v74 = v70
	goto L15
L24:
	;
	v54 = l1 + int32(168)
	v57 = F__ZN13Binary_string11realloc_rawEm(m, v54, v43+int32(1))
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	v63 = v39
	goto L26
L26:
	;
	v65 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+v43)), 0, 1))) = uint8(v65)
	goto L23
L27:
	;
	return int32(0)
L28:
	;
	if v57 != 0 {
		goto L23
	} else {
		goto L29
	}
L29:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v63 = v61
	goto L26
L30:
	;
	goto L2
L31:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 2516, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 3220, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 344, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 352, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 588, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 316, 4))) = v102
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 312, 4))) = v101
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 308, 4))) = v100
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 304, 4))) = v99
	m.T0[v95].(func(*base.Module, int32, int32, int32, int32))(m, l0, int32(1805), v98, v20+int32(304))
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L27
	} else {
		goto L32
	}
L32:
	;
	goto L2
L33:
	;
	v126 = v20 + int32(332)
	v128 = l1 + int32(168)
	v134 = v112
	v139 = int32(0)
	v140 = v4
	v142 = v4
	goto L34
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 336, 4))) = int32(0)
	goto L38
L35:
	;
	v745 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 348, 1))))
	if v745 != int32(1) {
		v769 = v732
		goto L7
	} else {
		goto L226
	}
L36:
	;
	v742 = v139 + int32(1)
	v743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if base.Ui32(v742) < base.Ui32(v743) {
		v134 = v134 + int32(24)
		v139 = v742
		v140 = v732
		v142 = v142 + int32(4)
		goto L34
	} else {
		goto L225
	}
L37:
	;
	v732 = int32(1)
	goto L36
L38:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 588, 4)))
	if base.Ui32(v139) < base.Ui32(v150) {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	goto L37
L40:
	;
	v701 = int32(m.ExcTag)
	v702 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v20
	v705 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 348, 1))))
	if v705 == int32(1) {
		goto L217
	} else {
		goto L218
	}
L41:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152+v142)), 0, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 24, 4)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134+int32(4))), 0, 4)))
	if v159 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L42:
	;
	goto L43
L43:
	;
	v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 344, 4)))
	v648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	if v648 == int32(0) {
		goto L203
	} else {
		goto L204
	}
L44:
	;
	if v208 != 0 {
		goto L59
	} else {
		goto L60
	}
L45:
	;
	v208 = int32(0)
	goto L44
L46:
	;
	goto L47
L47:
	;
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 1))))
	if v165 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	v201 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 1))))
	v208 = v199 - v201
	goto L44
L49:
	;
	v197 = v156
	v199 = int32(0)
	goto L48
L50:
	;
	goto L51
L51:
	;
	v169 = int32(1)
	v173 = v155 + v169
	v174 = v156
	v175 = v159 - v169
	v176 = v165
	goto L53
L52:
	;
	v197 = v193
	v199 = v195
	goto L48
L53:
	;
	v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 1))))
	if v176 != v178 {
		v193 = v174
		v195 = v176
		goto L52
	} else {
		goto L55
	}
L54:
	;
	v193 = v187
	v195 = int32(0)
	goto L52
L55:
	;
	if v178 == int32(0) {
		v193 = v174
		v195 = v176
		goto L52
	} else {
		goto L56
	}
L56:
	;
	if v175 == int32(0) {
		v193 = v174
		v195 = v176
		goto L52
	} else {
		goto L57
	}
L57:
	;
	v184 = int32(1)
	v187 = v174 + v184
	v188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 1))))
	if v188 != 0 {
		v173 = v173 + v184
		v174 = v187
		v175 = v175 - v184
		v176 = v188
		goto L53
	} else {
		goto L58
	}
L58:
	;
	goto L54
L59:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 344, 4)))
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	if v210 == int32(0) {
		goto L63
	} else {
		goto L64
	}
L60:
	;
	goto L61
L61:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 320, 4)))
	m.T0[v263].(func(*base.Module, int32, int32))(m, v154, v20+int32(328))
	mBase = m.M
	v265 = m.ExcPending
	if v265 != 0 {
		goto L40
	} else {
		goto L77
	}
L62:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(224))), 0, 4))) = v238
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 220, 4))) = v139
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 216, 4))) = v239
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 212, 4))) = v236
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 208, 4))) = v209
	m.T0[v241].(func(*base.Module, int32, int32, int32, int32))(m, l0, int32(0), int32(8863278), v20+int32(208))
	mBase = m.M
	v254 = m.ExcPending
	if v254 != 0 {
		goto L40
	} else {
		goto L76
	}
L63:
	;
	v236 = int32(8953159)
	v238 = v155
	v239 = v156
	goto L62
L64:
	;
	goto L65
L65:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 172, 4)))
	v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 184, 1))))
	if v215 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210+v214)), 0, 1))))
	if v219 == int32(0) {
		v236 = v210
		v238 = v155
		v239 = v156
		goto L62
	} else {
		goto L69
	}
L67:
	;
	goto L68
L68:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 176, 4)))
	if base.Ui32(v222) <= base.Ui32(v214) {
		goto L71
	} else {
		goto L72
	}
L69:
	;
	goto L68
L70:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 24, 4)))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	v236 = v235
	v238 = v233
	v239 = v234
	goto L62
L71:
	;
	v226 = F__ZN13Binary_string11realloc_rawEm(m, v128, v214+int32(1))
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		goto L40
	} else {
		goto L74
	}
L72:
	;
	v229 = v210
	goto L73
L73:
	;
	v231 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229+v214)), 0, 1))) = uint8(v231)
	goto L70
L74:
	;
	if v226 != 0 {
		goto L70
	} else {
		goto L75
	}
L75:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	v229 = v228
	goto L73
L76:
	;
	goto L61
L77:
	;
	v267 = v134 + int32(12)
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 4)))
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 336, 4)))
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 332, 4)))
	if v270 != 0 {
		goto L80
	} else {
		goto L81
	}
L78:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 332, 4)))
	v285 = v134 + int32(8)
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 4)))
	v290 = v268&int32(2147483647) - int32(1)
	if v290 == int32(0) {
		goto L89
	} else {
		goto L90
	}
L79:
	;
	v280 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269+v278)), 0, 1))) = uint8(v280)
	goto L78
L80:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 340, 4)))
	if base.Ui32(v269) < base.Ui32(v271) {
		v278 = v270
		goto L79
	} else {
		goto L83
	}
L81:
	;
	goto L82
L82:
	;
	v275 = F__ZN13Binary_string11realloc_rawEm(m, v126, v269+int32(1))
	mBase = m.M
	v276 = m.ExcPending
	if v276 != 0 {
		goto L40
	} else {
		goto L84
	}
L83:
	;
	goto L82
L84:
	;
	if v275 != 0 {
		goto L78
	} else {
		goto L85
	}
L85:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 332, 4)))
	v278 = v277
	goto L79
L86:
	;
	v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 8, 4)))
	v592 = int32(0)
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 4)))
	if base.B2i32(v591 != v592)^base.B2i32(v592 <= v594) != 0 {
		v732 = v587
		goto L36
	} else {
		goto L183
	}
L87:
	;
	v587 = int32(1)
	goto L86
L88:
	;
	if v339 != 0 {
		goto L103
	} else {
		goto L104
	}
L89:
	;
	v339 = int32(0)
	goto L88
L90:
	;
	goto L91
L91:
	;
	v296 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 1))))
	if v296 == int32(0) {
		goto L93
	} else {
		goto L94
	}
L92:
	;
	v332 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 1))))
	v339 = v330 - v332
	goto L88
L93:
	;
	v328 = v286
	v330 = int32(0)
	goto L92
L94:
	;
	goto L95
L95:
	;
	v300 = int32(1)
	v304 = v283 + v300
	v305 = v286
	v306 = v290 - v300
	v307 = v296
	goto L97
L96:
	;
	v328 = v324
	v330 = v326
	goto L92
L97:
	;
	v309 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 1))))
	if v307 != v309 {
		v324 = v305
		v326 = v307
		goto L96
	} else {
		goto L99
	}
L98:
	;
	v324 = v318
	v326 = int32(0)
	goto L96
L99:
	;
	if v309 == int32(0) {
		v324 = v305
		v326 = v307
		goto L96
	} else {
		goto L100
	}
L100:
	;
	if v306 == int32(0) {
		v324 = v305
		v326 = v307
		goto L96
	} else {
		goto L101
	}
L101:
	;
	v315 = int32(1)
	v318 = v305 + v315
	v319 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 1))))
	if v319 != 0 {
		v304 = v304 + v315
		v305 = v318
		v306 = v306 - v315
		v307 = v319
		goto L97
	} else {
		goto L102
	}
L102:
	;
	goto L98
L103:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 344, 4)))
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	if v342 == int32(0) {
		goto L107
	} else {
		goto L108
	}
L104:
	;
	goto L105
L105:
	;
	v406 = v134 + int32(16)
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 0, 4)))
	if v407 == int32(0) {
		v587 = v140
		goto L86
	} else {
		goto L129
	}
L106:
	;
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 336, 4)))
	if v368 != 0 {
		goto L122
	} else {
		goto L123
	}
L107:
	;
	v368 = v283
	v370 = int32(8953159)
	v371 = v286
	goto L106
L108:
	;
	goto L109
L109:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 172, 4)))
	v347 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 184, 1))))
	if v347 == int32(0) {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v351 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346+v342)), 0, 1))))
	if v351 == int32(0) {
		v368 = v283
		v370 = v342
		v371 = v286
		goto L106
	} else {
		goto L113
	}
L111:
	;
	goto L112
L112:
	;
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 176, 4)))
	if base.Ui32(v354) <= base.Ui32(v346) {
		goto L115
	} else {
		goto L116
	}
L113:
	;
	goto L112
L114:
	;
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 4)))
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 332, 4)))
	v368 = v367
	v370 = v366
	v371 = v365
	goto L106
L115:
	;
	v358 = F__ZN13Binary_string11realloc_rawEm(m, v128, v346+int32(1))
	mBase = m.M
	v359 = m.ExcPending
	if v359 != 0 {
		goto L40
	} else {
		goto L118
	}
L116:
	;
	v361 = v342
	goto L117
L117:
	;
	v363 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361+v346)), 0, 1))) = uint8(v363)
	goto L114
L118:
	;
	if v358 != 0 {
		goto L114
	} else {
		goto L119
	}
L119:
	;
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	v361 = v360
	goto L117
L120:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 4)))
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 332, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(196))), 0, 4))) = v390
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(192))), 0, 4))) = v371
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 188, 4))) = v139
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 184, 4))) = v372
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 180, 4))) = v370
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 176, 4))) = v341
	m.T0[v387].(func(*base.Module, int32, int32, int32, int32))(m, l0, int32(0), int32(8838502), v20+int32(176))
	mBase = m.M
	v404 = m.ExcPending
	if v404 != 0 {
		goto L40
	} else {
		goto L128
	}
L121:
	;
	v383 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381+v373)), 0, 1))) = uint8(v383)
	goto L120
L122:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 340, 4)))
	if base.Ui32(v373) < base.Ui32(v374) {
		v381 = v368
		goto L121
	} else {
		goto L125
	}
L123:
	;
	goto L124
L124:
	;
	v378 = F__ZN13Binary_string11realloc_rawEm(m, v126, v373+int32(1))
	mBase = m.M
	v379 = m.ExcPending
	if v379 != 0 {
		goto L40
	} else {
		goto L126
	}
L125:
	;
	goto L124
L126:
	;
	if v378 != 0 {
		goto L120
	} else {
		goto L127
	}
L127:
	;
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 332, 4)))
	v381 = v380
	goto L121
L128:
	;
	goto L87
L129:
	;
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 464, 4)))
	v412 = m.T0[v411].(func(*base.Module, int32) int32)(m, v154)
	mBase = m.M
	v413 = m.ExcPending
	if v413 != 0 {
		goto L40
	} else {
		goto L130
	}
L130:
	;
	if v412 == int32(0) {
		goto L131
	} else {
		goto L132
	}
L131:
	;
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 344, 4)))
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	if v418 == int32(0) {
		goto L135
	} else {
		goto L136
	}
L132:
	;
	goto L133
L133:
	;
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 0, 4)))
	if v461 == int32(0) {
		v587 = v140
		goto L86
	} else {
		goto L149
	}
L134:
	;
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 4)))
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(160))), 0, 4))) = v449
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 156, 4))) = v139
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 152, 4))) = v446
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 148, 4))) = v443
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 144, 4))) = v417
	m.T0[v445].(func(*base.Module, int32, int32, int32, int32))(m, l0, int32(0), int32(8832535), v20+int32(144))
	mBase = m.M
	v460 = m.ExcPending
	if v460 != 0 {
		goto L40
	} else {
		goto L148
	}
L135:
	;
	v443 = int32(8953159)
	goto L134
L136:
	;
	goto L137
L137:
	;
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 172, 4)))
	v423 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 184, 1))))
	if v423 == int32(0) {
		goto L138
	} else {
		goto L139
	}
L138:
	;
	v427 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422+v418)), 0, 1))))
	if v427 == int32(0) {
		v443 = v418
		goto L134
	} else {
		goto L141
	}
L139:
	;
	goto L140
L140:
	;
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 176, 4)))
	if base.Ui32(v430) <= base.Ui32(v422) {
		goto L143
	} else {
		goto L144
	}
L141:
	;
	goto L140
L142:
	;
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	v443 = v441
	goto L134
L143:
	;
	v434 = F__ZN13Binary_string11realloc_rawEm(m, v128, v422+int32(1))
	mBase = m.M
	v435 = m.ExcPending
	if v435 != 0 {
		goto L40
	} else {
		goto L146
	}
L144:
	;
	v437 = v418
	goto L145
L145:
	;
	v439 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437+v422)), 0, 1))) = uint8(v439)
	goto L142
L146:
	;
	if v434 != 0 {
		goto L142
	} else {
		goto L147
	}
L147:
	;
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	v437 = v436
	goto L145
L148:
	;
	goto L87
L149:
	;
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 444, 4)))
	v466 = m.T0[v465].(func(*base.Module, int32) int32)(m, v154)
	mBase = m.M
	v467 = m.ExcPending
	if v467 != 0 {
		goto L40
	} else {
		goto L150
	}
L150:
	;
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 16, 4)))
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 0, 4)))
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134+int32(20))), 0, 4)))
	if v472 == int32(0) {
		goto L152
	} else {
		goto L153
	}
L151:
	;
	if v521 == int32(0) {
		v587 = v140
		goto L86
	} else {
		goto L166
	}
L152:
	;
	v521 = int32(0)
	goto L151
L153:
	;
	goto L154
L154:
	;
	v478 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 0, 1))))
	if v478 == int32(0) {
		goto L156
	} else {
		goto L157
	}
L155:
	;
	v514 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 1))))
	v521 = v512 - v514
	goto L151
L156:
	;
	v510 = v469
	v512 = int32(0)
	goto L155
L157:
	;
	goto L158
L158:
	;
	v482 = int32(1)
	v486 = v468 + v482
	v487 = v469
	v488 = v472 - v482
	v489 = v478
	goto L160
L159:
	;
	v510 = v506
	v512 = v508
	goto L155
L160:
	;
	v491 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 0, 1))))
	if v489 != v491 {
		v506 = v487
		v508 = v489
		goto L159
	} else {
		goto L162
	}
L161:
	;
	v506 = v500
	v508 = int32(0)
	goto L159
L162:
	;
	if v491 == int32(0) {
		v506 = v487
		v508 = v489
		goto L159
	} else {
		goto L163
	}
L163:
	;
	if v488 == int32(0) {
		v506 = v487
		v508 = v489
		goto L159
	} else {
		goto L164
	}
L164:
	;
	v497 = int32(1)
	v500 = v487 + v497
	v501 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 0, 1))))
	if v501 != 0 {
		v486 = v486 + v497
		v487 = v500
		v488 = v488 - v497
		v489 = v501
		goto L160
	} else {
		goto L165
	}
L165:
	;
	goto L161
L166:
	;
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 344, 4)))
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	if v526 == int32(0) {
		goto L168
	} else {
		goto L169
	}
L167:
	;
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	v555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555)), 444, 4)))
	v557 = m.T0[v556].(func(*base.Module, int32) int32)(m, v154)
	mBase = m.M
	v558 = m.ExcPending
	if v558 != 0 {
		goto L40
	} else {
		goto L181
	}
L168:
	;
	v552 = int32(8953159)
	v553 = v469
	goto L167
L169:
	;
	goto L170
L170:
	;
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 172, 4)))
	v531 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 184, 1))))
	if v531 == int32(0) {
		goto L171
	} else {
		goto L172
	}
L171:
	;
	v535 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530+v526)), 0, 1))))
	if v535 == int32(0) {
		v552 = v526
		v553 = v469
		goto L167
	} else {
		goto L174
	}
L172:
	;
	goto L173
L173:
	;
	v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 176, 4)))
	if base.Ui32(v538) <= base.Ui32(v530) {
		goto L176
	} else {
		goto L177
	}
L174:
	;
	goto L173
L175:
	;
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 0, 4)))
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	v552 = v550
	v553 = v549
	goto L167
L176:
	;
	v542 = F__ZN13Binary_string11realloc_rawEm(m, v128, v530+int32(1))
	mBase = m.M
	v543 = m.ExcPending
	if v543 != 0 {
		goto L40
	} else {
		goto L179
	}
L177:
	;
	v545 = v526
	goto L178
L178:
	;
	v547 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545+v530)), 0, 1))) = uint8(v547)
	goto L175
L179:
	;
	if v542 != 0 {
		goto L175
	} else {
		goto L180
	}
L180:
	;
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	v545 = v544
	goto L178
L181:
	;
	v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 0, 4)))
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(132))), 0, 4))) = v563
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(128))), 0, 4))) = v553
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 124, 4))) = v139
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 120, 4))) = v554
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 116, 4))) = v552
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 112, 4))) = v525
	m.T0[v560].(func(*base.Module, int32, int32, int32, int32))(m, l0, int32(0), int32(8862504), v20+int32(112))
	mBase = m.M
	v577 = m.ExcPending
	if v577 != 0 {
		goto L40
	} else {
		goto L182
	}
L182:
	;
	goto L87
L183:
	;
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 344, 4)))
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	if v600 == int32(0) {
		goto L185
	} else {
		goto L186
	}
L184:
	;
	v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v626)), 0, 4)))
	v628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	if v594 < int32(0) {
		goto L198
	} else {
		goto L199
	}
L185:
	;
	v624 = int32(8953159)
	goto L184
L186:
	;
	goto L187
L187:
	;
	v604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 172, 4)))
	v605 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 184, 1))))
	if v605 == int32(0) {
		goto L188
	} else {
		goto L189
	}
L188:
	;
	v609 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600+v604)), 0, 1))))
	if v609 == int32(0) {
		v624 = v600
		goto L184
	} else {
		goto L191
	}
L189:
	;
	goto L190
L190:
	;
	v612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 176, 4)))
	if base.Ui32(v612) <= base.Ui32(v604) {
		goto L193
	} else {
		goto L194
	}
L191:
	;
	goto L190
L192:
	;
	v623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	v624 = v623
	goto L184
L193:
	;
	v616 = F__ZN13Binary_string11realloc_rawEm(m, v128, v604+int32(1))
	mBase = m.M
	v617 = m.ExcPending
	if v617 != 0 {
		goto L40
	} else {
		goto L196
	}
L194:
	;
	v619 = v600
	goto L195
L195:
	;
	v621 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619+v604)), 0, 1))) = uint8(v621)
	goto L192
L196:
	;
	if v616 != 0 {
		goto L192
	} else {
		goto L197
	}
L197:
	;
	v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	v619 = v618
	goto L195
L198:
	;
	v635 = int32(8647891)
	goto L200
L199:
	;
	v635 = int32(8759811)
	goto L200
L200:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(96))), 0, 4))) = v635
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 92, 4))) = v139
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 88, 4))) = v628
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 84, 4))) = v624
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 80, 4))) = v599
	m.T0[v627].(func(*base.Module, int32, int32, int32, int32))(m, l0, int32(0), int32(8838951), v20+int32(80))
	mBase = m.M
	v646 = m.ExcPending
	if v646 != 0 {
		goto L40
	} else {
		goto L201
	}
L201:
	;
	goto L37
L202:
	;
	v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v675 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v674)), 0, 4)))
	v676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	v681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134+int32(8))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(256))), 0, 4))) = v681
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 252, 4))) = v139
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 248, 4))) = v676
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 244, 4))) = v672
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 240, 4))) = v647
	m.T0[v675].(func(*base.Module, int32, int32, int32, int32))(m, l0, int32(0), int32(8853134), v20+int32(240))
	mBase = m.M
	v692 = m.ExcPending
	if v692 != 0 {
		goto L40
	} else {
		goto L216
	}
L203:
	;
	v672 = int32(8953159)
	goto L202
L204:
	;
	goto L205
L205:
	;
	v652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 172, 4)))
	v653 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 184, 1))))
	if v653 == int32(0) {
		goto L206
	} else {
		goto L207
	}
L206:
	;
	v657 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v648+v652)), 0, 1))))
	if v657 == int32(0) {
		v672 = v648
		goto L202
	} else {
		goto L209
	}
L207:
	;
	goto L208
L208:
	;
	v660 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 176, 4)))
	if base.Ui32(v660) <= base.Ui32(v652) {
		goto L211
	} else {
		goto L212
	}
L209:
	;
	goto L208
L210:
	;
	v671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	v672 = v671
	goto L202
L211:
	;
	v664 = F__ZN13Binary_string11realloc_rawEm(m, v128, v652+int32(1))
	mBase = m.M
	v665 = m.ExcPending
	if v665 != 0 {
		goto L40
	} else {
		goto L214
	}
L212:
	;
	v667 = v648
	goto L213
L213:
	;
	v669 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667+v652)), 0, 1))) = uint8(v669)
	goto L210
L214:
	;
	if v664 != 0 {
		goto L210
	} else {
		goto L215
	}
L215:
	;
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	v667 = v666
	goto L213
L216:
	;
	goto L39
L217:
	;
	v708 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 348, 1))) = uint8(v708)
	goto L220
L218:
	;
	goto L219
L219:
	;
	{
		m.ExcTag = uint32(v701)
		m.ExcVals[0] = uint64(v702)
		m.ExcPending = 1
	}
	goto L27
L220:
	;
	v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 332, 4)))
	F_my_free(m, v710)
	mBase = m.M
	v712 = m.ExcPending
	if v712 != 0 {
		goto L222
	} else {
		goto L223
	}
L221:
	;
	goto L219
L222:
	;
	m.ExcPending = 0
	m.G0 = v20
	F__ZSt9terminatev(m)
	mBase = m.M
	v718 = m.ExcPending
	if v718 != 0 {
		goto L27
	} else {
		goto L224
	}
L223:
	;
	goto L221
L224:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L225:
	;
	goto L35
L226:
	;
	v748 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 348, 1))) = uint8(v748)
	goto L227
L227:
	;
	v750 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 332, 4)))
	F_my_free(m, v750)
	mBase = m.M
	v752 = m.ExcPending
	if v752 != 0 {
		goto L229
	} else {
		goto L230
	}
L228:
	;
	v769 = v732
	goto L7
L229:
	;
	m.ExcPending = 0
	m.G0 = v20
	F__ZSt9terminatev(m)
	mBase = m.M
	v758 = m.ExcPending
	if v758 != 0 {
		goto L27
	} else {
		goto L231
	}
L230:
	;
	goto L228
L231:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L232:
	;
	v777 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v778 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v777)), 684, 4)))
	if v778 == int32(64) {
		goto L235
	} else {
		goto L236
	}
L233:
	;
	v938 = v769
	goto L234
L234:
	;
	if v938&int32(255) != 0 {
		goto L2
	} else {
		goto L275
	}
L235:
	;
	v781 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v777)), 344, 4)))
	v782 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	if v782 == int32(0) {
		goto L239
	} else {
		goto L240
	}
L236:
	;
	goto L237
L237:
	;
	v822 = l1 + int32(168)
	v823 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v777)), 260, 4)))
	v826 = v823 + v778*int32(120)
	v827 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v826)), 16, 4)))
	if v827 != v776 {
		goto L3
	} else {
		goto L253
	}
L238:
	;
	v811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4))) = v808
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = v781
	m.T0[v812].(func(*base.Module, int32, int32, int32, int32))(m, l0, int32(0), int32(8829023), v20+int32(16))
	mBase = m.M
	v820 = m.ExcPending
	if v820 != 0 {
		goto L27
	} else {
		goto L252
	}
L239:
	;
	v808 = int32(8953159)
	goto L238
L240:
	;
	goto L241
L241:
	;
	v786 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 172, 4)))
	v787 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 184, 1))))
	if v787 == int32(0) {
		goto L242
	} else {
		goto L243
	}
L242:
	;
	v791 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v782+v786)), 0, 1))))
	if v791 == int32(0) {
		v808 = v782
		goto L238
	} else {
		goto L245
	}
L243:
	;
	goto L244
L244:
	;
	v795 = l1 + int32(168)
	v796 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 176, 4)))
	if base.Ui32(v796) <= base.Ui32(v786) {
		goto L247
	} else {
		goto L248
	}
L245:
	;
	goto L244
L246:
	;
	v807 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v795)), 0, 4)))
	v808 = v807
	goto L238
L247:
	;
	v800 = F__ZN13Binary_string11realloc_rawEm(m, v795, v786+int32(1))
	mBase = m.M
	v801 = m.ExcPending
	if v801 != 0 {
		goto L27
	} else {
		goto L250
	}
L248:
	;
	v803 = v782
	goto L249
L249:
	;
	v805 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v803+v786)), 0, 1))) = uint8(v805)
	goto L246
L250:
	;
	if v800 != 0 {
		goto L246
	} else {
		goto L251
	}
L251:
	;
	v802 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v795)), 0, 4)))
	v803 = v802
	goto L249
L252:
	;
	goto L2
L253:
	;
	v832 = int32(0)
	v838 = int32(22)
	v839 = v832
	v840 = v776
	v843 = v832
	v844 = v769
	goto L254
L254:
	;
	v851 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	v853 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v851+v843)), 0, 4)))
	v855 = v853 + int32(1)
	v856 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v826)), 72, 4)))
	v858 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v856+v838)), 0, 2))))
	if v855 != v858 {
		goto L256
	} else {
		goto L257
	}
L255:
	;
	v938 = v918
	goto L234
L256:
	;
	v860 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v861 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v860)), 344, 4)))
	v862 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	if v862 == int32(0) {
		goto L260
	} else {
		goto L261
	}
L257:
	;
	v915 = v840
	v918 = v844
	goto L258
L258:
	;
	v926 = v839 + int32(1)
	if base.Ui32(v926) < base.Ui32(v915) {
		v838 = v838 + int32(28)
		v839 = v926
		v840 = v915
		v843 = v843 + int32(4)
		v844 = v918
		goto L254
	} else {
		goto L274
	}
L259:
	;
	v898 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v899 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v898)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(48))), 0, 4))) = v896
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 4))) = v895
	v902 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 40, 4))) = v839 + v902
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 36, 4))) = v894
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 32, 4))) = v861
	m.T0[v899].(func(*base.Module, int32, int32, int32, int32))(m, l0, int32(0), int32(8830961), v20+int32(32))
	mBase = m.M
	v913 = m.ExcPending
	if v913 != 0 {
		goto L27
	} else {
		goto L273
	}
L260:
	;
	v894 = int32(8953159)
	v895 = v855
	v896 = v858
	goto L259
L261:
	;
	goto L262
L262:
	;
	v866 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 172, 4)))
	v867 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 184, 1))))
	if v867 == int32(0) {
		goto L263
	} else {
		goto L264
	}
L263:
	;
	v871 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v862+v866)), 0, 1))))
	if v871 == int32(0) {
		v894 = v862
		v895 = v855
		v896 = v858
		goto L259
	} else {
		goto L266
	}
L264:
	;
	goto L265
L265:
	;
	v874 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 176, 4)))
	if base.Ui32(v874) <= base.Ui32(v866) {
		goto L268
	} else {
		goto L269
	}
L266:
	;
	goto L265
L267:
	;
	v885 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	v887 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885+v843)), 0, 4)))
	v890 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v826)), 72, 4)))
	v892 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v890+v838)), 0, 2))))
	v893 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v822)), 0, 4)))
	v894 = v893
	v895 = v887 + int32(1)
	v896 = v892
	goto L259
L268:
	;
	v878 = F__ZN13Binary_string11realloc_rawEm(m, v822, v866+int32(1))
	mBase = m.M
	v879 = m.ExcPending
	if v879 != 0 {
		goto L27
	} else {
		goto L271
	}
L269:
	;
	v881 = v862
	goto L270
L270:
	;
	v883 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v881+v866)), 0, 1))) = uint8(v883)
	goto L267
L271:
	;
	if v878 != 0 {
		goto L267
	} else {
		goto L272
	}
L272:
	;
	v880 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v822)), 0, 4)))
	v881 = v880
	goto L270
L273:
	;
	v914 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v826)), 16, 4)))
	v915 = v914
	v918 = v902
	goto L258
L274:
	;
	goto L255
L275:
	;
	v947 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v947)), 832, 4))) = l2
	goto L6
L276:
	;
	v970 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 4)))
	if v970 != 0 {
		v1075 = v966
		goto L1
	} else {
		goto L277
	}
L277:
	;
	v971 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v972 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v971)), 344, 4)))
	v973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	if v973 == int32(0) {
		goto L279
	} else {
		goto L280
	}
L278:
	;
	v1002 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1003 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1002)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4))) = v999
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v972
	m.T0[v1003].(func(*base.Module, int32, int32, int32, int32))(m, l0, int32(0), int32(8602342), v20)
	mBase = m.M
	v1009 = m.ExcPending
	if v1009 != 0 {
		goto L27
	} else {
		goto L292
	}
L279:
	;
	v999 = int32(8953159)
	goto L278
L280:
	;
	goto L281
L281:
	;
	v977 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 172, 4)))
	v978 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 184, 1))))
	if v978 == int32(0) {
		goto L282
	} else {
		goto L283
	}
L282:
	;
	v982 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v973+v977)), 0, 1))))
	if v982 == int32(0) {
		v999 = v973
		goto L278
	} else {
		goto L285
	}
L283:
	;
	goto L284
L284:
	;
	v986 = l1 + int32(168)
	v987 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 176, 4)))
	if base.Ui32(v987) <= base.Ui32(v977) {
		goto L287
	} else {
		goto L288
	}
L285:
	;
	goto L284
L286:
	;
	v998 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v986)), 0, 4)))
	v999 = v998
	goto L278
L287:
	;
	v991 = F__ZN13Binary_string11realloc_rawEm(m, v986, v977+int32(1))
	mBase = m.M
	v992 = m.ExcPending
	if v992 != 0 {
		goto L27
	} else {
		goto L290
	}
L288:
	;
	v994 = v973
	goto L289
L289:
	;
	v996 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v994+v977)), 0, 1))) = uint8(v996)
	goto L286
L290:
	;
	if v991 != 0 {
		goto L286
	} else {
		goto L291
	}
L291:
	;
	v993 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v986)), 0, 4)))
	v994 = v993
	goto L289
L292:
	;
	goto L2
L293:
	;
	v1041 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1042 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1041)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 76, 4))) = v1040
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 72, 4))) = v1039
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 68, 4))) = v1037
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 64, 4))) = v1010
	m.T0[v1042].(func(*base.Module, int32, int32, int32, int32))(m, l0, int32(0), int32(8834368), v20-int32(-64))
	mBase = m.M
	v1052 = m.ExcPending
	if v1052 != 0 {
		goto L27
	} else {
		goto L307
	}
L294:
	;
	v1037 = int32(8953159)
	v1039 = v776
	v1040 = v827
	goto L293
L295:
	;
	goto L296
L296:
	;
	v1015 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 172, 4)))
	v1016 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 184, 1))))
	if v1016 == int32(0) {
		goto L297
	} else {
		goto L298
	}
L297:
	;
	v1020 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1011+v1015)), 0, 1))))
	if v1020 == int32(0) {
		v1037 = v1011
		v1039 = v776
		v1040 = v827
		goto L293
	} else {
		goto L300
	}
L298:
	;
	goto L299
L299:
	;
	v1023 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 176, 4)))
	if base.Ui32(v1023) <= base.Ui32(v1015) {
		goto L302
	} else {
		goto L303
	}
L300:
	;
	goto L299
L301:
	;
	v1034 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v826)), 16, 4)))
	v1035 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v1036 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v822)), 0, 4)))
	v1037 = v1036
	v1039 = v1035
	v1040 = v1034
	goto L293
L302:
	;
	v1027 = F__ZN13Binary_string11realloc_rawEm(m, v822, v1015+int32(1))
	mBase = m.M
	v1028 = m.ExcPending
	if v1028 != 0 {
		goto L27
	} else {
		goto L305
	}
L303:
	;
	v1030 = v1011
	goto L304
L304:
	;
	v1032 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1030+v1015)), 0, 1))) = uint8(v1032)
	goto L301
L305:
	;
	if v1027 != 0 {
		goto L301
	} else {
		goto L306
	}
L306:
	;
	v1029 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v822)), 0, 4)))
	v1030 = v1029
	goto L304
L307:
	;
	goto L2
}
func F__ZN18cmp_item_timestamp11store_valueEP4Item(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	v4 = m.G1
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(372))), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18769956, 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 592, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32, int32, int32, int32) int32)(m, int32(18769956), v7, l1, l0+int32(12))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return
	} else {
		v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v15)
		return
	}
}
func F__ZN18cmp_item_timestampD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16242816)
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
	if v5 == int32(1) {
		v8 = m.G0
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v8
			F__ZSt9terminatev(m)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			return
		}
	} else {
		return
	}
}
func F__ZN19Interval_DDhhmmssffC2EP3THDPN8Temporal6StatusEbP4Itemm17time_round_mode_tj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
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
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v200, v200__h uint64
	_, _ = v200, v200__h
	var v207 int32
	_ = v207
	var v217 int32
	_ = v217
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v231 int32
	_ = v231
	var v240 int32
	_ = v240
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v254 int32
	_ = v254
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v269 int32
	_ = v269
	var v279 int32
	_ = v279
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v293 int32
	_ = v293
	var v302 int32
	_ = v302
	var v309 int32
	_ = v309
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v347 int32
	_ = v347
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v397 int32
	_ = v397
	var v401, v401__h uint64
	_, _ = v401, v401__h
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v430 int32
	_ = v430
	var v445 int32
	_ = v445
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v455 int32
	_ = v455
	var v460 int32
	_ = v460
	var v463 int32
	_ = v463
	var v470 int32
	_ = v470
	var v496 int32
	_ = v496
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v540 int32
	_ = v540
	var v544 int32
	_ = v544
	var v569 int32
	_ = v569
	var v579 int32
	_ = v579
	var v581 int32
	_ = v581
	var v583 int32
	_ = v583
	var v587 int32
	_ = v587
	var v589 int32
	_ = v589
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v595 int32
	_ = v595
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v614 int32
	_ = v614
	var v623 int32
	_ = v623
	var v626 int32
	_ = v626
	var v630 int32
	_ = v630
	var v631 int32
	_ = v631
	var v636 int32
	_ = v636
	var v638 int32
	_ = v638
	var v644 int32
	_ = v644
	var v648 int32
	_ = v648
	var v654 int32
	_ = v654
	var v658 int32
	_ = v658
	var v660 int32
	_ = v660
	var v668 int32
	_ = v668
	var v673 int32
	_ = v673
	var v678 int32
	_ = v678
	var v679 int32
	_ = v679
	var v683 int32
	_ = v683
	var v686 int32
	_ = v686
	var v687 int32
	_ = v687
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v693 int32
	_ = v693
	var v695 int32
	_ = v695
	var v708 int32
	_ = v708
	var v712 int32
	_ = v712
	var v714 int32
	_ = v714
	var v718 int32
	_ = v718
	var v720 int32
	_ = v720
	var v743 int32
	_ = v743
	var v744 int64
	_ = v744
	var v747 int32
	_ = v747
	var v750 int32
	_ = v750
	var v752 int32
	_ = v752
	var v754 int32
	_ = v754
	var v760 int32
	_ = v760
	var v786 int32
	_ = v786
	var v789 int32
	_ = v789
	var v791 int32
	_ = v791
	var v793 int32
	_ = v793
	var v799 int32
	_ = v799
	v23 = m.G0
	v25 = v23 - int32(1152)
	m.G0 = v25
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 92, 4)))
	v29 = m.T0[v28].(func(*base.Module, int32) int32)(m, l4)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L6
	} else {
		goto L7
	}
L1:
	;
	m.G0 = v25 + int32(1152)
	return l0
L2:
	;
	v786 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 556, 1))))
	if v786 != int32(1) {
		goto L1
	} else {
		goto L142
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(-2)
	goto L1
L4:
	;
	v65 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 552, 4))) = v65
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 536, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 556, 2))) = uint16(v65)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 544, 8))) = int64(343597383680)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 540, 4))) = v25 + int32(558)
	goto L15
L5:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 332, 4)))
	v40 = m.T0[v39].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l1, l0, int32(4))
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L6
	} else {
		goto L9
	}
L6:
	;
	return int32(0)
L7:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 56, 4)))
	v35 = m.T0[v34].(func(*base.Module, int32) int32)(m, v29)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	switch v35 {
	case 0, 1, 2, 4:
		goto L4
	case 3:
		goto L3
	case 5:
		goto L5
	default:
		goto L1
	}
L9:
	;
	if v40 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(-2)
	goto L1
L11:
	;
	goto L12
L12:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v44 == int32(2) {
		goto L1
	} else {
		goto L13
	}
L13:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v49 = v47 | int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v49
	base.MemoryFill(m, v25+int32(12), int32(0), int32(512))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 524, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4))) = int32(16060500)
	F__ZN19Interval_DDhhmmssff37push_warning_wrong_or_truncated_valueEP3THDRK7ErrConvi(m, l1, v25+int32(8), v49)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L6
	} else {
		goto L14
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(-2)
	goto L1
L15:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 148, 4)))
	v80 = m.T0[v79].(func(*base.Module, int32, int32) int32)(m, l4, v25+int32(536))
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v743 = int32(m.ExcTag)
	v744 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v25
	v747 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 556, 1))))
	if v747 == int32(1) {
		goto L134
	} else {
		goto L135
	}
L18:
	;
	if v80 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(-2)
	goto L2
L20:
	;
	goto L21
L21:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	v89 = m.G0
	v91 = v89 - int32(48)
	m.G0 = v91
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 13, 1))))
	if v93&int32(32) != 0 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 8, 4))) = v166
	v177 = int32(0)
	v178 = m.G0
	v180 = v178 - int32(32)
	m.G0 = v180
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 24, 4))) = v166
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 28, 4))) = v165
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v177
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(0)
	v188 = int32(1)
	v190 = v180 + int32(23)
	v192 = v180 + int32(28)
	v194 = v180 + int32(24)
	v200, v200__h = 0x0, 0x0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v177
	if v166 == v177 {
		v240 = v165
		goto L35
	} else {
		goto L36
	}
L23:
	;
	v99 = v91 + int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 4, 4))) = v99
	v116 = v86
	v117 = int32(0)
	goto L27
L24:
	;
	goto L25
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 4, 4))) = v86
	v165 = v86
	v166 = v87
	goto L22
L26:
	;
	v150 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))) = uint8(v150)
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91+int32(4))), 0, 4)))
	v165 = v152
	v166 = v147
	goto L22
L27:
	;
	v127 = v117 + v99
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 104, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 20, 4)))
	v132 = m.T0[v131].(func(*base.Module, int32, int32, int32, int32) int32)(m, v88, v91+int32(44), v116, v86+v87)
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L17
	} else {
		goto L29
	}
L28:
	;
	v147 = int32(31)
	v148 = v91 + int32(43)
	goto L26
L29:
	;
	if v132 <= int32(0) {
		v147 = v117
		v148 = v127
		goto L26
	} else {
		goto L30
	}
L30:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 44, 4)))
	if base.Ui32(int32(127)) < base.Ui32(v136) {
		v147 = v117
		v148 = v127
		goto L26
	} else {
		goto L31
	}
L31:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 1))) = uint8(v136)
	v142 = v117 + int32(1)
	if v142 != int32(31) {
		v116 = v116 + v132
		v117 = v142
		goto L27
	} else {
		goto L32
	}
L32:
	;
	goto L28
L33:
	;
	m.G0 = v180 + int32(32)
	m.G0 = v91 + int32(48)
	if v569 != 0 {
		goto L101
	} else {
		goto L102
	}
L34:
	;
	if v422 != 0 {
		v569 = v188
		goto L33
	} else {
		goto L81
	}
L35:
	;
	v247 = v165 - v240 + v166
	if v247 != 0 {
		goto L42
	} else {
		goto L43
	}
L36:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v217 = v165
	goto L37
L37:
	;
	v223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 1))))
	v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207+int32(1)+v223)), 0, 1))))
	if v225&int32(8) == int32(0) {
		v240 = v217
		goto L35
	} else {
		goto L39
	}
L38:
	;
	v240 = v231
	goto L35
L39:
	;
	v231 = v217 + int32(1)
	if base.Ui32(v231) < base.Ui32(v166+v165) {
		v217 = v231
		goto L37
	} else {
		goto L40
	}
L40:
	;
	goto L38
L41:
	;
	v264 = v240 - v262 + v247
	if v264 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L42:
	;
	v248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 1))))
	v250 = base.B2i32(v248 == int32(45))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 1))) = uint8(v250)
	if v250 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L43:
	;
	goto L44
L44:
	;
	v259 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 1))) = uint8(v259)
	v262 = v240
	goto L41
L45:
	;
	v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 1))))
	if v254 != int32(43) {
		v262 = v240
		goto L41
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v262 = v240 + int32(1)
	goto L41
L48:
	;
	goto L47
L49:
	;
	v309 = v262 - v302 + v264
	if v309 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L50:
	;
	v302 = v262
	goto L49
L51:
	;
	goto L52
L52:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v279 = v262
	goto L53
L53:
	;
	v285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 1))))
	v287 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269+int32(1)+v285)), 0, 1))))
	if v287&int32(8) == int32(0) {
		v302 = v279
		goto L49
	} else {
		goto L55
	}
L54:
	;
	v302 = v293
	goto L49
L55:
	;
	v293 = v279 + int32(1)
	if base.Ui32(v293) < base.Ui32(v262+v264) {
		v279 = v293
		goto L53
	} else {
		goto L56
	}
L56:
	;
	goto L54
L57:
	;
	goto L34
L58:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v397 | int32(4)
	v401, v401__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(16), v401, v401__h)
	base.Simd_p_v128_store(m, l0, int32(0), v200, v200__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(-1)
	v422 = int32(1)
	goto L57
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 4))) = v302
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4))) = int32(0)
	goto L58
L60:
	;
	goto L61
L61:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v320 = v318 + int32(1)
	v330 = int32(0)
	v331 = v309
	goto L63
L62:
	;
	if v364&int32(255) != 0 {
		goto L76
	} else {
		goto L77
	}
L63:
	;
	v335 = v331 + (v302 - int32(2))
	v338 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335+int32(1))), 0, 1))))
	v340 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320+v338)), 0, 1))))
	if v340&int32(20) == int32(0) {
		goto L66
	} else {
		goto L67
	}
L64:
	;
	v364 = v360
	v365 = int32(0)
	goto L62
L65:
	;
	v362 = v331 - int32(1)
	if v362 != 0 {
		v330 = v360
		v331 = v362
		goto L63
	} else {
		goto L75
	}
L66:
	;
	if v340&int32(8) != 0 {
		goto L69
	} else {
		goto L70
	}
L67:
	;
	goto L68
L68:
	;
	v364 = v330
	v365 = v331
	goto L62
L69:
	;
	v360 = v330
	goto L65
L70:
	;
	goto L71
L71:
	;
	v347 = int32(1)
	if v331 == v347 {
		v360 = v347
		goto L65
	} else {
		goto L72
	}
L72:
	;
	if v338 != int32(84) {
		v360 = v347
		goto L65
	} else {
		goto L73
	}
L73:
	;
	v352 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 1))))
	v354 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320+v352)), 0, 1))))
	if v354&int32(4) == int32(0) {
		v360 = v347
		goto L65
	} else {
		goto L74
	}
L74:
	;
	goto L68
L75:
	;
	goto L64
L76:
	;
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v368 | int32(1)
	goto L78
L77:
	;
	goto L78
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 4))) = v302
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4))) = v365
	if v365 == int32(0) {
		goto L58
	} else {
		goto L79
	}
L79:
	;
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v379 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 1))))
	v381 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378+v379)), 1, 1))))
	if v381&int32(4) != 0 {
		v422 = int32(0)
		goto L57
	} else {
		goto L80
	}
L80:
	;
	goto L58
L81:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 28, 4)))
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 24, 4)))
	if base.Ui32(int32(11)) < base.Ui32(v424) {
		goto L84
	} else {
		goto L85
	}
L82:
	;
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v544 | int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(-2)
	v569 = v188
	goto L33
L83:
	;
	v531 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 23, 1))))
	v532 = int32(-1)
	v536 = F_str_to_DDhhmmssff_internal(m, v531, v423, v424, l0, v532, v532, l2, v180+int32(16))
	mBase = m.M
	if v536 != 0 {
		v569 = v188
		goto L33
	} else {
		goto L96
	}
L84:
	;
	v496 = int32(0)
	v501 = F_str_to_datetime_or_date_body(m, v423, v424, l0, int64(0), v496, l2, v180+int32(12), v180+int32(16))
	mBase = m.M
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v496 <= v502 {
		goto L82
	} else {
		goto L95
	}
L85:
	;
	if base.Ui32(v424) < base.Ui32(int32(6)) {
		goto L83
	} else {
		goto L86
	}
L86:
	;
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v445 = v423
	v449 = v424
	v450 = v177
	goto L87
L87:
	;
	v455 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 1))))
	if v455 != int32(32) {
		goto L89
	} else {
		goto L90
	}
L88:
	;
	if v450 == int32(0) {
		goto L83
	} else {
		goto L94
	}
L89:
	;
	if v455 == int32(84) {
		goto L84
	} else {
		goto L92
	}
L90:
	;
	goto L91
L91:
	;
	goto L88
L92:
	;
	v460 = int32(1)
	v463 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455+(v430+int32(1)))), 0, 1))))
	v470 = v449 - v460
	if v470 != 0 {
		v445 = v445 + v460
		v449 = v470
		v450 = v450 + int32(base.Ui32(v463)>>(uint(int32(4))%32))&v460
		goto L87
	} else {
		goto L93
	}
L93:
	;
	goto L83
L94:
	;
	goto L84
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(0)
	goto L83
L96:
	;
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 16, 4)))
	if base.Ui32(v537) < base.Ui32(v424+v423) {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v540 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 0, 1))))
	if v540 == int32(45) {
		v569 = v188
		goto L33
	} else {
		goto L100
	}
L98:
	;
	goto L99
L99:
	;
	v569 = int32(0)
	goto L33
L100:
	;
	goto L99
L101:
	;
	if l3 != 0 {
		goto L104
	} else {
		goto L105
	}
L102:
	;
	goto L103
L103:
	;
	if l6 != int32(64) {
		goto L110
	} else {
		goto L111
	}
L104:
	;
	v579 = v25 + int32(12)
	v581 = int32(512)
	base.MemoryFill(m, v579, int32(0), v581)
	v583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 524, 4))) = v583
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4))) = int32(16060348)
	v587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 528, 4))) = v587
	v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 532, 4))) = v589
	v592 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v579, v581, v583, v587, v589)
	mBase = m.M
	v593 = m.ExcPending
	if v593 != 0 {
		goto L17
	} else {
		goto L107
	}
L105:
	;
	goto L106
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(-2)
	goto L2
L107:
	;
	v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522116, 0, 4)))
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595)), 40, 4)))
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 0, 4)))
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 2100, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4))) = v579
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = int32(8786221)
	v607 = m.T0[v596].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18522012), v25+int32(640), int32(512), v599, v25)
	mBase = m.M
	v608 = m.ExcPending
	if v608 != 0 {
		goto L17
	} else {
		goto L108
	}
L108:
	;
	F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, l1, int32(1), int32(1292), v25+int32(640))
	mBase = m.M
	v614 = m.ExcPending
	if v614 != 0 {
		goto L17
	} else {
		goto L109
	}
L109:
	;
	goto L106
L110:
	;
	v693 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if base.Ui32(l5) < base.Ui32(v693) {
		goto L129
	} else {
		goto L130
	}
L111:
	;
	v623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if base.Ui32(v623) < base.Ui32(int32(500)) {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v678 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-l7)<<(uint(int32(3))%32))), 18550368, 4)))
	v679 = base.I32_rem_s(v673, v678)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v673 - v679
	if v679 != v673 {
		goto L110
	} else {
		goto L124
	}
L113:
	;
	v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v630 = base.I32_div_u_s(v623+int32(500), int32(1000))
	v631 = v626 + v630
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v631
	if base.Ui32(v631) < base.Ui32(int32(1000000)) {
		goto L112
	} else {
		goto L114
	}
L114:
	;
	v636 = base.I32_rem_u_s(v631, int32(1000000))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v636
	v638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if base.Ui32(v638) <= base.Ui32(int32(58)) {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v644 = v638 + int32(1)
	goto L117
L116:
	;
	v644 = int32(0)
	goto L117
L117:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v644
	if base.Ui32(v638) < base.Ui32(int32(59)) {
		goto L112
	} else {
		goto L118
	}
L118:
	;
	v648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if base.Ui32(v648) <= base.Ui32(int32(58)) {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	v654 = v648 + int32(1)
	goto L121
L120:
	;
	v654 = int32(0)
	goto L121
L121:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v654
	if base.Ui32(v648) < base.Ui32(int32(59)) {
		goto L112
	} else {
		goto L122
	}
L122:
	;
	v658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v660 = v658 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v660
	if base.Ui32(v660) <= base.Ui32(l5) {
		goto L112
	} else {
		goto L123
	}
L123:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(999999)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(253403070523)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = l5
	v668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v668 | int32(2)
	goto L112
L124:
	;
	v683 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
	if v683 == int32(0) {
		goto L110
	} else {
		goto L125
	}
L125:
	;
	v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v686 != 0 {
		goto L110
	} else {
		goto L126
	}
L126:
	;
	v687 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v687 != 0 {
		goto L110
	} else {
		goto L127
	}
L127:
	;
	v688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v688 != 0 {
		goto L110
	} else {
		goto L128
	}
L128:
	;
	v689 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))) = uint8(v689)
	goto L110
L129:
	;
	v695 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v695 | int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(-2)
	goto L131
L130:
	;
	goto L131
L131:
	;
	if l3 == int32(0) {
		goto L2
	} else {
		goto L132
	}
L132:
	;
	base.MemoryFill(m, v25+int32(12), int32(0), int32(512))
	v708 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 524, 4))) = v708
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4))) = int32(16060348)
	v712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 528, 4))) = v712
	v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 532, 4))) = v714
	v718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	F__ZN19Interval_DDhhmmssff37push_warning_wrong_or_truncated_valueEP3THDRK7ErrConvi(m, l1, v25+int32(8), v718)
	mBase = m.M
	v720 = m.ExcPending
	if v720 != 0 {
		goto L17
	} else {
		goto L133
	}
L133:
	;
	goto L2
L134:
	;
	v750 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 556, 1))) = uint8(v750)
	goto L137
L135:
	;
	goto L136
L136:
	;
	{
		m.ExcTag = uint32(v743)
		m.ExcVals[0] = uint64(v744)
		m.ExcPending = 1
	}
	goto L6
L137:
	;
	v752 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 540, 4)))
	F_my_free(m, v752)
	mBase = m.M
	v754 = m.ExcPending
	if v754 != 0 {
		goto L139
	} else {
		goto L140
	}
L138:
	;
	goto L136
L139:
	;
	m.ExcPending = 0
	m.G0 = v25
	F__ZSt9terminatev(m)
	mBase = m.M
	v760 = m.ExcPending
	if v760 != 0 {
		goto L6
	} else {
		goto L141
	}
L140:
	;
	goto L138
L141:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L142:
	;
	v789 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 556, 1))) = uint8(v789)
	goto L143
L143:
	;
	v791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 540, 4)))
	F_my_free(m, v791)
	mBase = m.M
	v793 = m.ExcPending
	if v793 != 0 {
		goto L145
	} else {
		goto L146
	}
L144:
	;
	goto L1
L145:
	;
	m.ExcPending = 0
	m.G0 = v25
	F__ZSt9terminatev(m)
	mBase = m.M
	v799 = m.ExcPending
	if v799 != 0 {
		goto L6
	} else {
		goto L147
	}
L146:
	;
	goto L144
L147:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN19Natural_join_column11create_itemEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v4 != 0 {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v8 = F__Z17create_view_fieldP3THDP10TABLE_LISTPP4ItemP25st_mysql_const_lex_string(m, l1, v5, v4, v4+int32(4))
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			return v8
		}
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		return v13
	}
}
func F__ZN19Row_definition_list17resolve_type_refsEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
	if v7 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16994972, 0, 4)))
	v10 = v7
	v13 = v6
	goto L4
L2:
	;
	goto L3
L3:
	;
	return int32(0)
L4:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 132, 4)))
	if v15 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L3
L6:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
	if v39 != 0 {
		v10 = v39
		v13 = v38
		goto L4
	} else {
		goto L16
	}
L7:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 116, 4)))
	if v28 == int32(0) {
		goto L6
	} else {
		goto L13
	}
L8:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	if v18 != v9 {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v20 = F__ZN19Row_definition_list17resolve_type_refsEP3THD(m, v15, l1)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	return int32(0)
L11:
	;
	if v20 == int32(0) {
		goto L6
	} else {
		goto L12
	}
L12:
	;
	return int32(1)
L13:
	;
	v31 = F__ZNK22Qualified_column_ident16resolve_type_refEP3THDP17Column_definition(m, v28, l1, v10)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L10
	} else {
		goto L14
	}
L14:
	;
	if v31 == int32(0) {
		goto L6
	} else {
		goto L15
	}
L15:
	;
	return int32(1)
L16:
	;
	goto L5
}
func F__ZN19Sql_cmd_alter_table7executeEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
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
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v60 int64
	_ = v60
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int64
	_ = v104
	var v105 int64
	_ = v105
	var v109 int64
	_ = v109
	var v111, v111__h uint64
	_, _ = v111, v111__h
	var v114 int32
	_ = v114
	var v127 int32
	_ = v127
	var v131 int64
	_ = v131
	var v143 int32
	_ = v143
	var v157 int32
	_ = v157
	var v158 int64
	_ = v158
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v182 int32
	_ = v182
	var v188, v188__h uint64
	_, _ = v188, v188__h
	var v192 int32
	_ = v192
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v205 int32
	_ = v205
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	v11 = m.G0
	v13 = v11 - int32(1904)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 132, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 324, 4)))
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 3305, 1))))
	if v18&int32(16) == int32(0) {
		base.MemoryCopy(m, v13+int32(1536), v15+int32(3200), int32(368))
		v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		v53 = F__ZN10Alter_infoC2ERKS_P11st_mem_root(m, v13+int32(1336), v15+int32(4168), v52)
		mBase = m.M
		v54 = m.ExcPending
		if v54 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1856, 4))) = v53
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1328, 8))) = int64(0)
			v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10448, 1))))
			if v59 != 0 {
				v213 = int32(1)
				m.G0 = v13 + int32(1904)
				return v213
			} else {
				v60 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 112, 4))))
				if v60&int64(16388) != int64(0) {
				} else {
					if v60&int64(8192) == int64(0) {
						v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 104, 1))))
						if v69&int32(32) == int32(0) {
						} else {
						}
					} else {
					}
				}
				v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
				v76 = v17 + int32(504)
				if v76 != 0 {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 8))) = int64(1099511627775)
				} else {
				}
				v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 88, 4)))
				v82 = v13 + int32(1328)
				if v82 != 0 {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 8))) = int64(1099511627775)
				} else {
				}
				v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 113, 1))))
				if v86&int32(32) != 0 {
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
					v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 20, 4)))
					v92 = v89 + int32(504)
					if v92 != 0 {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 8))) = int64(1099511627775)
					} else {
					}
				} else {
				}
				v98 = v16 + int32(88)
				v100 = v15 + int32(2364)
				v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2364, 4)))
				if v101 == int32(0) {
					v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1596, 4)))
					if v160 != 0 {
						v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
						v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4)))
						v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 2472, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = int32(8717948)
						F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(1), int32(1618), v163, v13+int32(16))
						mBase = m.M
						v171 = m.ExcPending
						if v171 != 0 {
							return int32(0)
						} else {
							v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1600, 4)))
							if v173 != 0 {
								v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
								v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
								v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 2472, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(8717932)
								F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(1), int32(1618), v176, v13)
								mBase = m.M
								v182 = m.ExcPending
								if v182 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10620, 4))) = int32(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1596, 8))) = int64(0)
									v188, v188__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v13, int32(40), v188, v188__h)
									v192 = int32(24)
									base.Simd_p_v128_store(m, v13, v192, v188, v188__h)
									v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 396, 4)))
									v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 400, 4)))
									v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4058, 4)))
									v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 3528, 4)))
									v210 = F__Z17mysql_alter_tableP3THDPK25st_mysql_const_lex_stringS3_P22Table_specification_stP10TABLE_LISTP13Recreate_infoP10Alter_infojP8st_orderbb(m, l1, v98, v100, v13+int32(1536), v17, v13+v192, v53, v198, v199, int32(base.Ui32(v200&int32(4096))>>(uint(int32(12))%32)), int32(base.Ui32(v205&int32(64))>>(uint(int32(6))%32)))
									mBase = m.M
									v211 = m.ExcPending
									if v211 != 0 {
										return int32(0)
									} else {
										v213 = v210
										m.G0 = v13 + int32(1904)
										return v213
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10620, 4))) = int32(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1596, 8))) = int64(0)
								v188, v188__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v13, int32(40), v188, v188__h)
								v192 = int32(24)
								base.Simd_p_v128_store(m, v13, v192, v188, v188__h)
								v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 396, 4)))
								v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 400, 4)))
								v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4058, 4)))
								v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 3528, 4)))
								v210 = F__Z17mysql_alter_tableP3THDPK25st_mysql_const_lex_stringS3_P22Table_specification_stP10TABLE_LISTP13Recreate_infoP10Alter_infojP8st_orderbb(m, l1, v98, v100, v13+int32(1536), v17, v13+v192, v53, v198, v199, int32(base.Ui32(v200&int32(4096))>>(uint(int32(12))%32)), int32(base.Ui32(v205&int32(64))>>(uint(int32(6))%32)))
								mBase = m.M
								v211 = m.ExcPending
								if v211 != 0 {
									return int32(0)
								} else {
									v213 = v210
									m.G0 = v13 + int32(1904)
									return v213
								}
							}
						}
					} else {
						v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1600, 4)))
						if v173 != 0 {
							v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
							v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
							v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 2472, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(8717932)
							F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(1), int32(1618), v176, v13)
							mBase = m.M
							v182 = m.ExcPending
							if v182 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10620, 4))) = int32(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1596, 8))) = int64(0)
								v188, v188__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v13, int32(40), v188, v188__h)
								v192 = int32(24)
								base.Simd_p_v128_store(m, v13, v192, v188, v188__h)
								v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 396, 4)))
								v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 400, 4)))
								v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4058, 4)))
								v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 3528, 4)))
								v210 = F__Z17mysql_alter_tableP3THDPK25st_mysql_const_lex_stringS3_P22Table_specification_stP10TABLE_LISTP13Recreate_infoP10Alter_infojP8st_orderbb(m, l1, v98, v100, v13+int32(1536), v17, v13+v192, v53, v198, v199, int32(base.Ui32(v200&int32(4096))>>(uint(int32(12))%32)), int32(base.Ui32(v205&int32(64))>>(uint(int32(6))%32)))
								mBase = m.M
								v211 = m.ExcPending
								if v211 != 0 {
									return int32(0)
								} else {
									v213 = v210
									m.G0 = v13 + int32(1904)
									return v213
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10620, 4))) = int32(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1596, 8))) = int64(0)
							v188, v188__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v13, int32(40), v188, v188__h)
							v192 = int32(24)
							base.Simd_p_v128_store(m, v13, v192, v188, v188__h)
							v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 396, 4)))
							v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 400, 4)))
							v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4058, 4)))
							v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 3528, 4)))
							v210 = F__Z17mysql_alter_tableP3THDPK25st_mysql_const_lex_stringS3_P22Table_specification_stP10TABLE_LISTP13Recreate_infoP10Alter_infojP8st_orderbb(m, l1, v98, v100, v13+int32(1536), v17, v13+v192, v53, v198, v199, int32(base.Ui32(v200&int32(4096))>>(uint(int32(12))%32)), int32(base.Ui32(v205&int32(64))>>(uint(int32(6))%32)))
							mBase = m.M
							v211 = m.ExcPending
							if v211 != 0 {
								return int32(0)
							} else {
								v213 = v210
								m.G0 = v13 + int32(1904)
								return v213
							}
						}
					}
				} else {
					v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1328, 8)))
					v105 = int64(18)
					if v104&v105 == v105 {
						v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1596, 4)))
						if v160 != 0 {
							v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
							v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4)))
							v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 2472, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = int32(8717948)
							F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(1), int32(1618), v163, v13+int32(16))
							mBase = m.M
							v171 = m.ExcPending
							if v171 != 0 {
								return int32(0)
							} else {
								v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1600, 4)))
								if v173 != 0 {
									v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
									v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
									v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 2472, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(8717932)
									F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(1), int32(1618), v176, v13)
									mBase = m.M
									v182 = m.ExcPending
									if v182 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10620, 4))) = int32(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1596, 8))) = int64(0)
										v188, v188__h = 0x0, 0x0
										base.Simd_p_v128_store(m, v13, int32(40), v188, v188__h)
										v192 = int32(24)
										base.Simd_p_v128_store(m, v13, v192, v188, v188__h)
										v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 396, 4)))
										v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 400, 4)))
										v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4058, 4)))
										v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 3528, 4)))
										v210 = F__Z17mysql_alter_tableP3THDPK25st_mysql_const_lex_stringS3_P22Table_specification_stP10TABLE_LISTP13Recreate_infoP10Alter_infojP8st_orderbb(m, l1, v98, v100, v13+int32(1536), v17, v13+v192, v53, v198, v199, int32(base.Ui32(v200&int32(4096))>>(uint(int32(12))%32)), int32(base.Ui32(v205&int32(64))>>(uint(int32(6))%32)))
										mBase = m.M
										v211 = m.ExcPending
										if v211 != 0 {
											return int32(0)
										} else {
											v213 = v210
											m.G0 = v13 + int32(1904)
											return v213
										}
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10620, 4))) = int32(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1596, 8))) = int64(0)
									v188, v188__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v13, int32(40), v188, v188__h)
									v192 = int32(24)
									base.Simd_p_v128_store(m, v13, v192, v188, v188__h)
									v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 396, 4)))
									v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 400, 4)))
									v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4058, 4)))
									v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 3528, 4)))
									v210 = F__Z17mysql_alter_tableP3THDPK25st_mysql_const_lex_stringS3_P22Table_specification_stP10TABLE_LISTP13Recreate_infoP10Alter_infojP8st_orderbb(m, l1, v98, v100, v13+int32(1536), v17, v13+v192, v53, v198, v199, int32(base.Ui32(v200&int32(4096))>>(uint(int32(12))%32)), int32(base.Ui32(v205&int32(64))>>(uint(int32(6))%32)))
									mBase = m.M
									v211 = m.ExcPending
									if v211 != 0 {
										return int32(0)
									} else {
										v213 = v210
										m.G0 = v13 + int32(1904)
										return v213
									}
								}
							}
						} else {
							v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1600, 4)))
							if v173 != 0 {
								v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
								v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
								v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 2472, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(8717932)
								F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(1), int32(1618), v176, v13)
								mBase = m.M
								v182 = m.ExcPending
								if v182 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10620, 4))) = int32(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1596, 8))) = int64(0)
									v188, v188__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v13, int32(40), v188, v188__h)
									v192 = int32(24)
									base.Simd_p_v128_store(m, v13, v192, v188, v188__h)
									v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 396, 4)))
									v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 400, 4)))
									v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4058, 4)))
									v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 3528, 4)))
									v210 = F__Z17mysql_alter_tableP3THDPK25st_mysql_const_lex_stringS3_P22Table_specification_stP10TABLE_LISTP13Recreate_infoP10Alter_infojP8st_orderbb(m, l1, v98, v100, v13+int32(1536), v17, v13+v192, v53, v198, v199, int32(base.Ui32(v200&int32(4096))>>(uint(int32(12))%32)), int32(base.Ui32(v205&int32(64))>>(uint(int32(6))%32)))
									mBase = m.M
									v211 = m.ExcPending
									if v211 != 0 {
										return int32(0)
									} else {
										v213 = v210
										m.G0 = v13 + int32(1904)
										return v213
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10620, 4))) = int32(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1596, 8))) = int64(0)
								v188, v188__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v13, int32(40), v188, v188__h)
								v192 = int32(24)
								base.Simd_p_v128_store(m, v13, v192, v188, v188__h)
								v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 396, 4)))
								v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 400, 4)))
								v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4058, 4)))
								v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 3528, 4)))
								v210 = F__Z17mysql_alter_tableP3THDPK25st_mysql_const_lex_stringS3_P22Table_specification_stP10TABLE_LISTP13Recreate_infoP10Alter_infojP8st_orderbb(m, l1, v98, v100, v13+int32(1536), v17, v13+v192, v53, v198, v199, int32(base.Ui32(v200&int32(4096))>>(uint(int32(12))%32)), int32(base.Ui32(v205&int32(64))>>(uint(int32(6))%32)))
								mBase = m.M
								v211 = m.ExcPending
								if v211 != 0 {
									return int32(0)
								} else {
									v213 = v210
									m.G0 = v13 + int32(1904)
									return v213
								}
							}
						}
					} else {
						v109 = int64(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 544, 8))) = v109
						v111, v111__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v13, int32(528), v111, v111__h)
						v114 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 712, 4))) = v114
						base.Simd_p_v128_store(m, v13, int32(44), v111, v111__h)
						base.Simd_p_v128_store(m, v13, int32(60), v111, v111__h)
						base.Simd_p_v128_store(m, v13, int32(404), v111, v111__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 724, 4))) = v114
						v127 = int32(18586424)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 704, 4))) = v127
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1292, 8))) = v109
						v131 = int64(1)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1284, 8))) = v131
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1276, 8))) = v131
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1244, 8))) = v109
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1236, 8))) = v131
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1228, 8))) = v131
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 796, 4))) = v114
						v143 = int32(-1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 780, 4))) = v143
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 716, 4))) = v127
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 708, 4))) = v13 + int32(704)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 720, 4))) = v13 + int32(716)
						F__ZN10TABLE_LIST14init_one_tableEPK25st_mysql_const_lex_stringS2_S2_13thr_lock_type(m, v13+int32(24), v98, v100, v143)
						mBase = m.M
						v157 = m.ExcPending
						if v157 != 0 {
							return int32(0)
						} else {
							v158 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1328, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 528, 8))) = v158
							v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1596, 4)))
							if v160 != 0 {
								v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
								v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4)))
								v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 2472, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = int32(8717948)
								F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(1), int32(1618), v163, v13+int32(16))
								mBase = m.M
								v171 = m.ExcPending
								if v171 != 0 {
									return int32(0)
								} else {
									v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1600, 4)))
									if v173 != 0 {
										v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
										v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
										v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 2472, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(8717932)
										F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(1), int32(1618), v176, v13)
										mBase = m.M
										v182 = m.ExcPending
										if v182 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10620, 4))) = int32(0)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1596, 8))) = int64(0)
											v188, v188__h = 0x0, 0x0
											base.Simd_p_v128_store(m, v13, int32(40), v188, v188__h)
											v192 = int32(24)
											base.Simd_p_v128_store(m, v13, v192, v188, v188__h)
											v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 396, 4)))
											v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 400, 4)))
											v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4058, 4)))
											v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 3528, 4)))
											v210 = F__Z17mysql_alter_tableP3THDPK25st_mysql_const_lex_stringS3_P22Table_specification_stP10TABLE_LISTP13Recreate_infoP10Alter_infojP8st_orderbb(m, l1, v98, v100, v13+int32(1536), v17, v13+v192, v53, v198, v199, int32(base.Ui32(v200&int32(4096))>>(uint(int32(12))%32)), int32(base.Ui32(v205&int32(64))>>(uint(int32(6))%32)))
											mBase = m.M
											v211 = m.ExcPending
											if v211 != 0 {
												return int32(0)
											} else {
												v213 = v210
												m.G0 = v13 + int32(1904)
												return v213
											}
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10620, 4))) = int32(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1596, 8))) = int64(0)
										v188, v188__h = 0x0, 0x0
										base.Simd_p_v128_store(m, v13, int32(40), v188, v188__h)
										v192 = int32(24)
										base.Simd_p_v128_store(m, v13, v192, v188, v188__h)
										v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 396, 4)))
										v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 400, 4)))
										v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4058, 4)))
										v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 3528, 4)))
										v210 = F__Z17mysql_alter_tableP3THDPK25st_mysql_const_lex_stringS3_P22Table_specification_stP10TABLE_LISTP13Recreate_infoP10Alter_infojP8st_orderbb(m, l1, v98, v100, v13+int32(1536), v17, v13+v192, v53, v198, v199, int32(base.Ui32(v200&int32(4096))>>(uint(int32(12))%32)), int32(base.Ui32(v205&int32(64))>>(uint(int32(6))%32)))
										mBase = m.M
										v211 = m.ExcPending
										if v211 != 0 {
											return int32(0)
										} else {
											v213 = v210
											m.G0 = v13 + int32(1904)
											return v213
										}
									}
								}
							} else {
								v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1600, 4)))
								if v173 != 0 {
									v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
									v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
									v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 2472, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(8717932)
									F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(1), int32(1618), v176, v13)
									mBase = m.M
									v182 = m.ExcPending
									if v182 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10620, 4))) = int32(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1596, 8))) = int64(0)
										v188, v188__h = 0x0, 0x0
										base.Simd_p_v128_store(m, v13, int32(40), v188, v188__h)
										v192 = int32(24)
										base.Simd_p_v128_store(m, v13, v192, v188, v188__h)
										v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 396, 4)))
										v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 400, 4)))
										v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4058, 4)))
										v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 3528, 4)))
										v210 = F__Z17mysql_alter_tableP3THDPK25st_mysql_const_lex_stringS3_P22Table_specification_stP10TABLE_LISTP13Recreate_infoP10Alter_infojP8st_orderbb(m, l1, v98, v100, v13+int32(1536), v17, v13+v192, v53, v198, v199, int32(base.Ui32(v200&int32(4096))>>(uint(int32(12))%32)), int32(base.Ui32(v205&int32(64))>>(uint(int32(6))%32)))
										mBase = m.M
										v211 = m.ExcPending
										if v211 != 0 {
											return int32(0)
										} else {
											v213 = v210
											m.G0 = v13 + int32(1904)
											return v213
										}
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10620, 4))) = int32(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1596, 8))) = int64(0)
									v188, v188__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v13, int32(40), v188, v188__h)
									v192 = int32(24)
									base.Simd_p_v128_store(m, v13, v192, v188, v188__h)
									v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 396, 4)))
									v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 400, 4)))
									v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4058, 4)))
									v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 3528, 4)))
									v210 = F__Z17mysql_alter_tableP3THDPK25st_mysql_const_lex_stringS3_P22Table_specification_stP10TABLE_LISTP13Recreate_infoP10Alter_infojP8st_orderbb(m, l1, v98, v100, v13+int32(1536), v17, v13+v192, v53, v198, v199, int32(base.Ui32(v200&int32(4096))>>(uint(int32(12))%32)), int32(base.Ui32(v205&int32(64))>>(uint(int32(6))%32)))
									mBase = m.M
									v211 = m.ExcPending
									if v211 != 0 {
										return int32(0)
									} else {
										v213 = v210
										m.G0 = v13 + int32(1904)
										return v213
									}
								}
							}
						}
					}
				}
			}
		}
	} else {
		v23 = int32(1)
		v27 = v15 + int32(3340)
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 3328, 4)))
		v31 = F__ZN19Storage_engine_name33resolve_storage_engine_with_errorEP3THDPP10handlertonb(m, l0+int32(12), l1, v27, v28&v23)
		mBase = m.M
		v34 = m.ExcPending
		if v34 != 0 {
			return int32(0)
		} else {
			if v31 != 0 {
				v213 = v23
				m.G0 = v13 + int32(1904)
				return v213
			} else {
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
				if v35 != 0 {
				} else {
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 3304, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 3304, 4))) = v36 & int32(-4097)
				}
				base.MemoryCopy(m, v13+int32(1536), v15+int32(3200), int32(368))
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				v53 = F__ZN10Alter_infoC2ERKS_P11st_mem_root(m, v13+int32(1336), v15+int32(4168), v52)
				mBase = m.M
				v54 = m.ExcPending
				if v54 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1856, 4))) = v53
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1328, 8))) = int64(0)
					v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10448, 1))))
					if v59 != 0 {
						v213 = int32(1)
						m.G0 = v13 + int32(1904)
						return v213
					} else {
						v60 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 112, 4))))
						if v60&int64(16388) != int64(0) {
						} else {
							if v60&int64(8192) == int64(0) {
								v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 104, 1))))
								if v69&int32(32) == int32(0) {
								} else {
								}
							} else {
							}
						}
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
						v76 = v17 + int32(504)
						if v76 != 0 {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 8))) = int64(1099511627775)
						} else {
						}
						v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 88, 4)))
						v82 = v13 + int32(1328)
						if v82 != 0 {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 8))) = int64(1099511627775)
						} else {
						}
						v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 113, 1))))
						if v86&int32(32) != 0 {
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 20, 4)))
							v92 = v89 + int32(504)
							if v92 != 0 {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 8))) = int64(1099511627775)
							} else {
							}
						} else {
						}
						v98 = v16 + int32(88)
						v100 = v15 + int32(2364)
						v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2364, 4)))
						if v101 == int32(0) {
							v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1596, 4)))
							if v160 != 0 {
								v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
								v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4)))
								v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 2472, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = int32(8717948)
								F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(1), int32(1618), v163, v13+int32(16))
								mBase = m.M
								v171 = m.ExcPending
								if v171 != 0 {
									return int32(0)
								} else {
									v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1600, 4)))
									if v173 != 0 {
										v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
										v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
										v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 2472, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(8717932)
										F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(1), int32(1618), v176, v13)
										mBase = m.M
										v182 = m.ExcPending
										if v182 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10620, 4))) = int32(0)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1596, 8))) = int64(0)
											v188, v188__h = 0x0, 0x0
											base.Simd_p_v128_store(m, v13, int32(40), v188, v188__h)
											v192 = int32(24)
											base.Simd_p_v128_store(m, v13, v192, v188, v188__h)
											v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 396, 4)))
											v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 400, 4)))
											v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4058, 4)))
											v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 3528, 4)))
											v210 = F__Z17mysql_alter_tableP3THDPK25st_mysql_const_lex_stringS3_P22Table_specification_stP10TABLE_LISTP13Recreate_infoP10Alter_infojP8st_orderbb(m, l1, v98, v100, v13+int32(1536), v17, v13+v192, v53, v198, v199, int32(base.Ui32(v200&int32(4096))>>(uint(int32(12))%32)), int32(base.Ui32(v205&int32(64))>>(uint(int32(6))%32)))
											mBase = m.M
											v211 = m.ExcPending
											if v211 != 0 {
												return int32(0)
											} else {
												v213 = v210
												m.G0 = v13 + int32(1904)
												return v213
											}
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10620, 4))) = int32(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1596, 8))) = int64(0)
										v188, v188__h = 0x0, 0x0
										base.Simd_p_v128_store(m, v13, int32(40), v188, v188__h)
										v192 = int32(24)
										base.Simd_p_v128_store(m, v13, v192, v188, v188__h)
										v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 396, 4)))
										v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 400, 4)))
										v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4058, 4)))
										v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 3528, 4)))
										v210 = F__Z17mysql_alter_tableP3THDPK25st_mysql_const_lex_stringS3_P22Table_specification_stP10TABLE_LISTP13Recreate_infoP10Alter_infojP8st_orderbb(m, l1, v98, v100, v13+int32(1536), v17, v13+v192, v53, v198, v199, int32(base.Ui32(v200&int32(4096))>>(uint(int32(12))%32)), int32(base.Ui32(v205&int32(64))>>(uint(int32(6))%32)))
										mBase = m.M
										v211 = m.ExcPending
										if v211 != 0 {
											return int32(0)
										} else {
											v213 = v210
											m.G0 = v13 + int32(1904)
											return v213
										}
									}
								}
							} else {
								v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1600, 4)))
								if v173 != 0 {
									v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
									v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
									v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 2472, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(8717932)
									F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(1), int32(1618), v176, v13)
									mBase = m.M
									v182 = m.ExcPending
									if v182 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10620, 4))) = int32(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1596, 8))) = int64(0)
										v188, v188__h = 0x0, 0x0
										base.Simd_p_v128_store(m, v13, int32(40), v188, v188__h)
										v192 = int32(24)
										base.Simd_p_v128_store(m, v13, v192, v188, v188__h)
										v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 396, 4)))
										v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 400, 4)))
										v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4058, 4)))
										v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 3528, 4)))
										v210 = F__Z17mysql_alter_tableP3THDPK25st_mysql_const_lex_stringS3_P22Table_specification_stP10TABLE_LISTP13Recreate_infoP10Alter_infojP8st_orderbb(m, l1, v98, v100, v13+int32(1536), v17, v13+v192, v53, v198, v199, int32(base.Ui32(v200&int32(4096))>>(uint(int32(12))%32)), int32(base.Ui32(v205&int32(64))>>(uint(int32(6))%32)))
										mBase = m.M
										v211 = m.ExcPending
										if v211 != 0 {
											return int32(0)
										} else {
											v213 = v210
											m.G0 = v13 + int32(1904)
											return v213
										}
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10620, 4))) = int32(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1596, 8))) = int64(0)
									v188, v188__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v13, int32(40), v188, v188__h)
									v192 = int32(24)
									base.Simd_p_v128_store(m, v13, v192, v188, v188__h)
									v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 396, 4)))
									v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 400, 4)))
									v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4058, 4)))
									v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 3528, 4)))
									v210 = F__Z17mysql_alter_tableP3THDPK25st_mysql_const_lex_stringS3_P22Table_specification_stP10TABLE_LISTP13Recreate_infoP10Alter_infojP8st_orderbb(m, l1, v98, v100, v13+int32(1536), v17, v13+v192, v53, v198, v199, int32(base.Ui32(v200&int32(4096))>>(uint(int32(12))%32)), int32(base.Ui32(v205&int32(64))>>(uint(int32(6))%32)))
									mBase = m.M
									v211 = m.ExcPending
									if v211 != 0 {
										return int32(0)
									} else {
										v213 = v210
										m.G0 = v13 + int32(1904)
										return v213
									}
								}
							}
						} else {
							v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1328, 8)))
							v105 = int64(18)
							if v104&v105 == v105 {
								v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1596, 4)))
								if v160 != 0 {
									v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
									v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4)))
									v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 2472, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = int32(8717948)
									F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(1), int32(1618), v163, v13+int32(16))
									mBase = m.M
									v171 = m.ExcPending
									if v171 != 0 {
										return int32(0)
									} else {
										v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1600, 4)))
										if v173 != 0 {
											v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
											v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
											v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 2472, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(8717932)
											F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(1), int32(1618), v176, v13)
											mBase = m.M
											v182 = m.ExcPending
											if v182 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10620, 4))) = int32(0)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1596, 8))) = int64(0)
												v188, v188__h = 0x0, 0x0
												base.Simd_p_v128_store(m, v13, int32(40), v188, v188__h)
												v192 = int32(24)
												base.Simd_p_v128_store(m, v13, v192, v188, v188__h)
												v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 396, 4)))
												v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 400, 4)))
												v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4058, 4)))
												v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 3528, 4)))
												v210 = F__Z17mysql_alter_tableP3THDPK25st_mysql_const_lex_stringS3_P22Table_specification_stP10TABLE_LISTP13Recreate_infoP10Alter_infojP8st_orderbb(m, l1, v98, v100, v13+int32(1536), v17, v13+v192, v53, v198, v199, int32(base.Ui32(v200&int32(4096))>>(uint(int32(12))%32)), int32(base.Ui32(v205&int32(64))>>(uint(int32(6))%32)))
												mBase = m.M
												v211 = m.ExcPending
												if v211 != 0 {
													return int32(0)
												} else {
													v213 = v210
													m.G0 = v13 + int32(1904)
													return v213
												}
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10620, 4))) = int32(0)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1596, 8))) = int64(0)
											v188, v188__h = 0x0, 0x0
											base.Simd_p_v128_store(m, v13, int32(40), v188, v188__h)
											v192 = int32(24)
											base.Simd_p_v128_store(m, v13, v192, v188, v188__h)
											v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 396, 4)))
											v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 400, 4)))
											v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4058, 4)))
											v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 3528, 4)))
											v210 = F__Z17mysql_alter_tableP3THDPK25st_mysql_const_lex_stringS3_P22Table_specification_stP10TABLE_LISTP13Recreate_infoP10Alter_infojP8st_orderbb(m, l1, v98, v100, v13+int32(1536), v17, v13+v192, v53, v198, v199, int32(base.Ui32(v200&int32(4096))>>(uint(int32(12))%32)), int32(base.Ui32(v205&int32(64))>>(uint(int32(6))%32)))
											mBase = m.M
											v211 = m.ExcPending
											if v211 != 0 {
												return int32(0)
											} else {
												v213 = v210
												m.G0 = v13 + int32(1904)
												return v213
											}
										}
									}
								} else {
									v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1600, 4)))
									if v173 != 0 {
										v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
										v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
										v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 2472, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(8717932)
										F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(1), int32(1618), v176, v13)
										mBase = m.M
										v182 = m.ExcPending
										if v182 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10620, 4))) = int32(0)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1596, 8))) = int64(0)
											v188, v188__h = 0x0, 0x0
											base.Simd_p_v128_store(m, v13, int32(40), v188, v188__h)
											v192 = int32(24)
											base.Simd_p_v128_store(m, v13, v192, v188, v188__h)
											v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 396, 4)))
											v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 400, 4)))
											v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4058, 4)))
											v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 3528, 4)))
											v210 = F__Z17mysql_alter_tableP3THDPK25st_mysql_const_lex_stringS3_P22Table_specification_stP10TABLE_LISTP13Recreate_infoP10Alter_infojP8st_orderbb(m, l1, v98, v100, v13+int32(1536), v17, v13+v192, v53, v198, v199, int32(base.Ui32(v200&int32(4096))>>(uint(int32(12))%32)), int32(base.Ui32(v205&int32(64))>>(uint(int32(6))%32)))
											mBase = m.M
											v211 = m.ExcPending
											if v211 != 0 {
												return int32(0)
											} else {
												v213 = v210
												m.G0 = v13 + int32(1904)
												return v213
											}
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10620, 4))) = int32(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1596, 8))) = int64(0)
										v188, v188__h = 0x0, 0x0
										base.Simd_p_v128_store(m, v13, int32(40), v188, v188__h)
										v192 = int32(24)
										base.Simd_p_v128_store(m, v13, v192, v188, v188__h)
										v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 396, 4)))
										v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 400, 4)))
										v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4058, 4)))
										v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 3528, 4)))
										v210 = F__Z17mysql_alter_tableP3THDPK25st_mysql_const_lex_stringS3_P22Table_specification_stP10TABLE_LISTP13Recreate_infoP10Alter_infojP8st_orderbb(m, l1, v98, v100, v13+int32(1536), v17, v13+v192, v53, v198, v199, int32(base.Ui32(v200&int32(4096))>>(uint(int32(12))%32)), int32(base.Ui32(v205&int32(64))>>(uint(int32(6))%32)))
										mBase = m.M
										v211 = m.ExcPending
										if v211 != 0 {
											return int32(0)
										} else {
											v213 = v210
											m.G0 = v13 + int32(1904)
											return v213
										}
									}
								}
							} else {
								v109 = int64(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 544, 8))) = v109
								v111, v111__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v13, int32(528), v111, v111__h)
								v114 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 712, 4))) = v114
								base.Simd_p_v128_store(m, v13, int32(44), v111, v111__h)
								base.Simd_p_v128_store(m, v13, int32(60), v111, v111__h)
								base.Simd_p_v128_store(m, v13, int32(404), v111, v111__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 724, 4))) = v114
								v127 = int32(18586424)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 704, 4))) = v127
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1292, 8))) = v109
								v131 = int64(1)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1284, 8))) = v131
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1276, 8))) = v131
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1244, 8))) = v109
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1236, 8))) = v131
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1228, 8))) = v131
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 796, 4))) = v114
								v143 = int32(-1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 780, 4))) = v143
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 716, 4))) = v127
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 708, 4))) = v13 + int32(704)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 720, 4))) = v13 + int32(716)
								F__ZN10TABLE_LIST14init_one_tableEPK25st_mysql_const_lex_stringS2_S2_13thr_lock_type(m, v13+int32(24), v98, v100, v143)
								mBase = m.M
								v157 = m.ExcPending
								if v157 != 0 {
									return int32(0)
								} else {
									v158 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1328, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 528, 8))) = v158
									v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1596, 4)))
									if v160 != 0 {
										v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
										v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4)))
										v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 2472, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = int32(8717948)
										F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(1), int32(1618), v163, v13+int32(16))
										mBase = m.M
										v171 = m.ExcPending
										if v171 != 0 {
											return int32(0)
										} else {
											v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1600, 4)))
											if v173 != 0 {
												v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
												v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
												v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 2472, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(8717932)
												F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(1), int32(1618), v176, v13)
												mBase = m.M
												v182 = m.ExcPending
												if v182 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10620, 4))) = int32(0)
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1596, 8))) = int64(0)
													v188, v188__h = 0x0, 0x0
													base.Simd_p_v128_store(m, v13, int32(40), v188, v188__h)
													v192 = int32(24)
													base.Simd_p_v128_store(m, v13, v192, v188, v188__h)
													v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 396, 4)))
													v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 400, 4)))
													v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4058, 4)))
													v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 3528, 4)))
													v210 = F__Z17mysql_alter_tableP3THDPK25st_mysql_const_lex_stringS3_P22Table_specification_stP10TABLE_LISTP13Recreate_infoP10Alter_infojP8st_orderbb(m, l1, v98, v100, v13+int32(1536), v17, v13+v192, v53, v198, v199, int32(base.Ui32(v200&int32(4096))>>(uint(int32(12))%32)), int32(base.Ui32(v205&int32(64))>>(uint(int32(6))%32)))
													mBase = m.M
													v211 = m.ExcPending
													if v211 != 0 {
														return int32(0)
													} else {
														v213 = v210
														m.G0 = v13 + int32(1904)
														return v213
													}
												}
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10620, 4))) = int32(0)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1596, 8))) = int64(0)
												v188, v188__h = 0x0, 0x0
												base.Simd_p_v128_store(m, v13, int32(40), v188, v188__h)
												v192 = int32(24)
												base.Simd_p_v128_store(m, v13, v192, v188, v188__h)
												v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 396, 4)))
												v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 400, 4)))
												v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4058, 4)))
												v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 3528, 4)))
												v210 = F__Z17mysql_alter_tableP3THDPK25st_mysql_const_lex_stringS3_P22Table_specification_stP10TABLE_LISTP13Recreate_infoP10Alter_infojP8st_orderbb(m, l1, v98, v100, v13+int32(1536), v17, v13+v192, v53, v198, v199, int32(base.Ui32(v200&int32(4096))>>(uint(int32(12))%32)), int32(base.Ui32(v205&int32(64))>>(uint(int32(6))%32)))
												mBase = m.M
												v211 = m.ExcPending
												if v211 != 0 {
													return int32(0)
												} else {
													v213 = v210
													m.G0 = v13 + int32(1904)
													return v213
												}
											}
										}
									} else {
										v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1600, 4)))
										if v173 != 0 {
											v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
											v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
											v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 2472, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(8717932)
											F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(1), int32(1618), v176, v13)
											mBase = m.M
											v182 = m.ExcPending
											if v182 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10620, 4))) = int32(0)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1596, 8))) = int64(0)
												v188, v188__h = 0x0, 0x0
												base.Simd_p_v128_store(m, v13, int32(40), v188, v188__h)
												v192 = int32(24)
												base.Simd_p_v128_store(m, v13, v192, v188, v188__h)
												v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 396, 4)))
												v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 400, 4)))
												v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4058, 4)))
												v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 3528, 4)))
												v210 = F__Z17mysql_alter_tableP3THDPK25st_mysql_const_lex_stringS3_P22Table_specification_stP10TABLE_LISTP13Recreate_infoP10Alter_infojP8st_orderbb(m, l1, v98, v100, v13+int32(1536), v17, v13+v192, v53, v198, v199, int32(base.Ui32(v200&int32(4096))>>(uint(int32(12))%32)), int32(base.Ui32(v205&int32(64))>>(uint(int32(6))%32)))
												mBase = m.M
												v211 = m.ExcPending
												if v211 != 0 {
													return int32(0)
												} else {
													v213 = v210
													m.G0 = v13 + int32(1904)
													return v213
												}
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10620, 4))) = int32(0)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1596, 8))) = int64(0)
											v188, v188__h = 0x0, 0x0
											base.Simd_p_v128_store(m, v13, int32(40), v188, v188__h)
											v192 = int32(24)
											base.Simd_p_v128_store(m, v13, v192, v188, v188__h)
											v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 396, 4)))
											v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 400, 4)))
											v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4058, 4)))
											v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 3528, 4)))
											v210 = F__Z17mysql_alter_tableP3THDPK25st_mysql_const_lex_stringS3_P22Table_specification_stP10TABLE_LISTP13Recreate_infoP10Alter_infojP8st_orderbb(m, l1, v98, v100, v13+int32(1536), v17, v13+v192, v53, v198, v199, int32(base.Ui32(v200&int32(4096))>>(uint(int32(12))%32)), int32(base.Ui32(v205&int32(64))>>(uint(int32(6))%32)))
											mBase = m.M
											v211 = m.ExcPending
											if v211 != 0 {
												return int32(0)
											} else {
												v213 = v210
												m.G0 = v13 + int32(1904)
												return v213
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
func F__ZN19sequence_definition13adjust_valuesEx(m *base.Module, l0 int32, l1 int64) {
	mBase := m.M
	_ = mBase
	var v3 int64
	_ = v3
	var v7 int64
	_ = v7
	var v12 int64
	_ = v12
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int64
	_ = v22
	var v23 int32
	_ = v23
	var v27 int64
	_ = v27
	var v33 int64
	_ = v33
	var v34 int64
	_ = v34
	var v36 int64
	_ = v36
	var v41 int64
	_ = v41
	var v43 int64
	_ = v43
	var v44 int64
	_ = v44
	var v46 int64
	_ = v46
	var v50 int64
	_ = v50
	var v56 int64
	_ = v56
	v3 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 8))) = l1
	v7 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8))) = v7
	if v7 == v3 {
		v12 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27403172, 0, 4))))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8))) = v12
		if v12 != int64(1) {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403176, 0, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403172, 0, 4)))
			v20 = base.I32_rem_u_s(v17, v19)
			v22 = base.I64_extend_i32_u(v20)
		} else {
			v22 = v3
		}
		v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
		if v23 == int32(0) {
			v27 = base.I64_rem_s(l1, v12)
			v33 = base.I64_rem_s(v12+v22-(v27+v27>>(uint(int64(63))%64)&v12), v12)
			v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
			if v34 < l1 {
				v50 = v34
				v56 = v50 + int64(1)
			} else {
				v36 = l1 + v33
				if v34 < v36 {
					v50 = v34
					v56 = v50 + int64(1)
				} else {
					if v34-v33 < l1 {
						v50 = v34
						v56 = v50 + int64(1)
					} else {
						v56 = v36
					}
				}
			}
		} else {
			v41 = base.I64_rem_u_s(l1, v12)
			v43 = base.I64_rem_s(v12+v22-v41, v12)
			v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
			if base.Ui64(v44) < base.Ui64(l1) {
				v50 = v44
				v56 = v50 + int64(1)
			} else {
				v46 = l1 + v43
				if base.Ui64(v44) < base.Ui64(v46) {
					v50 = v44
					v56 = v50 + int64(1)
				} else {
					if base.Ui64(l1) <= base.Ui64(v44-v43) {
						v56 = v46
					} else {
						v50 = v44
						v56 = v50 + int64(1)
					}
				}
			}
		}
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 8))) = v56
	} else {
	}
	return
}
func F__ZN19sequence_definition18value_type_handlerEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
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
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	if base.Ui32(v3) <= base.Ui32(int32(255)) {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3<<(uint(int32(2))%32))), 16992840, 4)))
		v11 = v10
	} else {
		v11 = int32(18770040)
	}
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
	if v12 == int32(1) {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 140, 4)))
		v17 = m.T0[v16].(func(*base.Module, int32) int32)(m, v11)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			v21 = v17
			return v21
		}
	} else {
		v21 = v11
		return v21
	}
}
