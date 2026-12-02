package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL7eq_treeP7SEL_ARGS0_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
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
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v55 int32
	_ = v55
	if l0 == l1 {
		v55 = int32(1)
		return v55
	} else {
		v8 = int32(0)
		if l0 == v8 {
			v55 = v8
			return v55
		} else {
			if l1 == int32(0) {
				v55 = v8
				return v55
			} else {
				v13 = F__ZNK7SEL_ARG7is_sameEPKS_(m, l0, l1)
				mBase = m.M
				v16 = m.ExcPending
				if v16 != 0 {
					return int32(0)
				} else {
					if v13 == int32(0) {
						v55 = v8
						return v55
					} else {
						v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
						v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
						if v20 != int32(18558896) {
							if v19 == int32(18558896) {
								v55 = v8
								return v55
							} else {
								v25 = F__ZL7eq_treeP7SEL_ARGS0_(m, v20, v19)
								mBase = m.M
								v26 = m.ExcPending
								if v26 != 0 {
									return int32(0)
								} else {
									if v25 != 0 {
										v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
										v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
										if v30 != int32(18558896) {
											if v29 == int32(18558896) {
												v55 = v8
												return v55
											} else {
												v35 = F__ZL7eq_treeP7SEL_ARGS0_(m, v30, v29)
												mBase = m.M
												v36 = m.ExcPending
												if v36 != 0 {
													return int32(0)
												} else {
													if v35 != 0 {
														v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
														v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
														if v39 != v40 {
															v42 = int32(0)
															if base.B2i32(v39 == v42) == base.B2i32(v40 != v42) {
																v55 = v8
																return v55
															} else {
																v47 = F__ZL7eq_treeP7SEL_ARGS0_(m, v39, v40)
																mBase = m.M
																v48 = m.ExcPending
																if v48 != 0 {
																	return int32(0)
																} else {
																	if v47 == int32(0) {
																		v55 = v8
																	} else {
																		v55 = int32(1)
																	}
																	return v55
																}
															}
														} else {
															v55 = int32(1)
															return v55
														}
													} else {
														v55 = v8
														return v55
													}
												}
											}
										} else {
											if v29 != int32(18558896) {
												v55 = v8
												return v55
											} else {
												v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
												v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
												if v39 != v40 {
													v42 = int32(0)
													if base.B2i32(v39 == v42) == base.B2i32(v40 != v42) {
														v55 = v8
														return v55
													} else {
														v47 = F__ZL7eq_treeP7SEL_ARGS0_(m, v39, v40)
														mBase = m.M
														v48 = m.ExcPending
														if v48 != 0 {
															return int32(0)
														} else {
															if v47 == int32(0) {
																v55 = v8
															} else {
																v55 = int32(1)
															}
															return v55
														}
													}
												} else {
													v55 = int32(1)
													return v55
												}
											}
										}
									} else {
										v55 = v8
										return v55
									}
								}
							}
						} else {
							if v19 != int32(18558896) {
								v55 = v8
								return v55
							} else {
								v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
								v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
								if v30 != int32(18558896) {
									if v29 == int32(18558896) {
										v55 = v8
										return v55
									} else {
										v35 = F__ZL7eq_treeP7SEL_ARGS0_(m, v30, v29)
										mBase = m.M
										v36 = m.ExcPending
										if v36 != 0 {
											return int32(0)
										} else {
											if v35 != 0 {
												v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
												v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
												if v39 != v40 {
													v42 = int32(0)
													if base.B2i32(v39 == v42) == base.B2i32(v40 != v42) {
														v55 = v8
														return v55
													} else {
														v47 = F__ZL7eq_treeP7SEL_ARGS0_(m, v39, v40)
														mBase = m.M
														v48 = m.ExcPending
														if v48 != 0 {
															return int32(0)
														} else {
															if v47 == int32(0) {
																v55 = v8
															} else {
																v55 = int32(1)
															}
															return v55
														}
													}
												} else {
													v55 = int32(1)
													return v55
												}
											} else {
												v55 = v8
												return v55
											}
										}
									}
								} else {
									if v29 != int32(18558896) {
										v55 = v8
										return v55
									} else {
										v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
										v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
										if v39 != v40 {
											v42 = int32(0)
											if base.B2i32(v39 == v42) == base.B2i32(v40 != v42) {
												v55 = v8
												return v55
											} else {
												v47 = F__ZL7eq_treeP7SEL_ARGS0_(m, v39, v40)
												mBase = m.M
												v48 = m.ExcPending
												if v48 != 0 {
													return int32(0)
												} else {
													if v47 == int32(0) {
														v55 = v8
													} else {
														v55 = int32(1)
													}
													return v55
												}
											}
										} else {
											v55 = int32(1)
											return v55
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
