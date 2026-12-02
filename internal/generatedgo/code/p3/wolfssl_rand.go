package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_RAND_write_file(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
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
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	v2 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(1024)
	m.G0 = v7
	if l0 == v2 {
		v85 = v2
		m.G0 = v7 + int32(1024)
		return v85
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
		if v12 != 0 {
			v46 = F_wc_RNG_GenerateBlock(m, int32(18995684), v7, int32(1024))
			mBase = m.M
			v47 = m.ExcPending
			if v47 != 0 {
				return int32(0)
			} else {
				if v46 == int32(0) {
					v51 = F_fopen(m, l0, int32(8707411))
					mBase = m.M
					v52 = m.ExcPending
					if v52 != 0 {
						return int32(0)
					} else {
						if v51 != 0 {
							v57 = F_fwrite(m, v7, int32(1), int32(1024), v51)
							mBase = m.M
							v58 = m.ExcPending
							if v58 != 0 {
								return int32(0)
							} else {
								v59 = F_fclose(m, v51)
								mBase = m.M
								v60 = m.ExcPending
								if v60 != 0 {
									return int32(0)
								} else {
									v61 = base.AtomicFence(m)
									if base.Ui32(int32(4)) <= base.Ui32(v57) {
										v65 = v57 & int32(-4)
										if v65 != 0 {
											base.MemoryFill(m, v7, int32(0), v65)
										} else {
										}
										v71 = v57 & int32(3)
										v72 = v65 + v7
									} else {
										v71 = v57
										v72 = v7
									}
									if v71 == int32(0) {
										v81 = v57
									} else {
										if v71 == int32(0) {
											v81 = v57
										} else {
											base.MemoryFill(m, v72, int32(0), v71)
											v81 = v57
										}
									}
									v82 = base.AtomicFence(m)
									v85 = v81
									m.G0 = v7 + int32(1024)
									return v85
								}
							}
						} else {
							v54 = base.AtomicFence(m)
							v81 = v2
							v82 = base.AtomicFence(m)
							v85 = v81
							m.G0 = v7 + int32(1024)
							return v85
						}
					}
				} else {
					v54 = base.AtomicFence(m)
					v81 = v2
					v82 = base.AtomicFence(m)
					v85 = v81
					m.G0 = v7 + int32(1024)
					return v85
				}
			}
		} else {
			v16 = F___pthread_mutex_lock(m, int32(18995844))
			mBase = m.M
			if v16 != 0 {
				v85 = v2
				m.G0 = v7 + int32(1024)
				return v85
			} else {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
				if v19 == int32(0) {
					v23 = F_wc_InitRng(m, int32(18995684))
					mBase = m.M
					v26 = m.ExcPending
					if v26 != 0 {
						return int32(0)
					} else {
						if v23 != 0 {
							v39 = F___pthread_mutex_unlock(m, int32(18995844))
							mBase = m.M
							if v23 != int32(1) {
								v85 = v2
								m.G0 = v7 + int32(1024)
								return v85
							} else {
								v46 = F_wc_RNG_GenerateBlock(m, int32(18995684), v7, int32(1024))
								mBase = m.M
								v47 = m.ExcPending
								if v47 != 0 {
									return int32(0)
								} else {
									if v46 == int32(0) {
										v51 = F_fopen(m, l0, int32(8707411))
										mBase = m.M
										v52 = m.ExcPending
										if v52 != 0 {
											return int32(0)
										} else {
											if v51 != 0 {
												v57 = F_fwrite(m, v7, int32(1), int32(1024), v51)
												mBase = m.M
												v58 = m.ExcPending
												if v58 != 0 {
													return int32(0)
												} else {
													v59 = F_fclose(m, v51)
													mBase = m.M
													v60 = m.ExcPending
													if v60 != 0 {
														return int32(0)
													} else {
														v61 = base.AtomicFence(m)
														if base.Ui32(int32(4)) <= base.Ui32(v57) {
															v65 = v57 & int32(-4)
															if v65 != 0 {
																base.MemoryFill(m, v7, int32(0), v65)
															} else {
															}
															v71 = v57 & int32(3)
															v72 = v65 + v7
														} else {
															v71 = v57
															v72 = v7
														}
														if v71 == int32(0) {
															v81 = v57
														} else {
															if v71 == int32(0) {
																v81 = v57
															} else {
																base.MemoryFill(m, v72, int32(0), v71)
																v81 = v57
															}
														}
														v82 = base.AtomicFence(m)
														v85 = v81
														m.G0 = v7 + int32(1024)
														return v85
													}
												}
											} else {
												v54 = base.AtomicFence(m)
												v81 = v2
												v82 = base.AtomicFence(m)
												v85 = v81
												m.G0 = v7 + int32(1024)
												return v85
											}
										}
									} else {
										v54 = base.AtomicFence(m)
										v81 = v2
										v82 = base.AtomicFence(m)
										v85 = v81
										m.G0 = v7 + int32(1024)
										return v85
									}
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4))) = int32(1)
							v34 = F___pthread_mutex_unlock(m, int32(18995844))
							mBase = m.M
							v46 = F_wc_RNG_GenerateBlock(m, int32(18995684), v7, int32(1024))
							mBase = m.M
							v47 = m.ExcPending
							if v47 != 0 {
								return int32(0)
							} else {
								if v46 == int32(0) {
									v51 = F_fopen(m, l0, int32(8707411))
									mBase = m.M
									v52 = m.ExcPending
									if v52 != 0 {
										return int32(0)
									} else {
										if v51 != 0 {
											v57 = F_fwrite(m, v7, int32(1), int32(1024), v51)
											mBase = m.M
											v58 = m.ExcPending
											if v58 != 0 {
												return int32(0)
											} else {
												v59 = F_fclose(m, v51)
												mBase = m.M
												v60 = m.ExcPending
												if v60 != 0 {
													return int32(0)
												} else {
													v61 = base.AtomicFence(m)
													if base.Ui32(int32(4)) <= base.Ui32(v57) {
														v65 = v57 & int32(-4)
														if v65 != 0 {
															base.MemoryFill(m, v7, int32(0), v65)
														} else {
														}
														v71 = v57 & int32(3)
														v72 = v65 + v7
													} else {
														v71 = v57
														v72 = v7
													}
													if v71 == int32(0) {
														v81 = v57
													} else {
														if v71 == int32(0) {
															v81 = v57
														} else {
															base.MemoryFill(m, v72, int32(0), v71)
															v81 = v57
														}
													}
													v82 = base.AtomicFence(m)
													v85 = v81
													m.G0 = v7 + int32(1024)
													return v85
												}
											}
										} else {
											v54 = base.AtomicFence(m)
											v81 = v2
											v82 = base.AtomicFence(m)
											v85 = v81
											m.G0 = v7 + int32(1024)
											return v85
										}
									}
								} else {
									v54 = base.AtomicFence(m)
									v81 = v2
									v82 = base.AtomicFence(m)
									v85 = v81
									m.G0 = v7 + int32(1024)
									return v85
								}
							}
						}
					}
				} else {
					v34 = F___pthread_mutex_unlock(m, int32(18995844))
					mBase = m.M
					v46 = F_wc_RNG_GenerateBlock(m, int32(18995684), v7, int32(1024))
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						return int32(0)
					} else {
						if v46 == int32(0) {
							v51 = F_fopen(m, l0, int32(8707411))
							mBase = m.M
							v52 = m.ExcPending
							if v52 != 0 {
								return int32(0)
							} else {
								if v51 != 0 {
									v57 = F_fwrite(m, v7, int32(1), int32(1024), v51)
									mBase = m.M
									v58 = m.ExcPending
									if v58 != 0 {
										return int32(0)
									} else {
										v59 = F_fclose(m, v51)
										mBase = m.M
										v60 = m.ExcPending
										if v60 != 0 {
											return int32(0)
										} else {
											v61 = base.AtomicFence(m)
											if base.Ui32(int32(4)) <= base.Ui32(v57) {
												v65 = v57 & int32(-4)
												if v65 != 0 {
													base.MemoryFill(m, v7, int32(0), v65)
												} else {
												}
												v71 = v57 & int32(3)
												v72 = v65 + v7
											} else {
												v71 = v57
												v72 = v7
											}
											if v71 == int32(0) {
												v81 = v57
											} else {
												if v71 == int32(0) {
													v81 = v57
												} else {
													base.MemoryFill(m, v72, int32(0), v71)
													v81 = v57
												}
											}
											v82 = base.AtomicFence(m)
											v85 = v81
											m.G0 = v7 + int32(1024)
											return v85
										}
									}
								} else {
									v54 = base.AtomicFence(m)
									v81 = v2
									v82 = base.AtomicFence(m)
									v85 = v81
									m.G0 = v7 + int32(1024)
									return v85
								}
							}
						} else {
							v54 = base.AtomicFence(m)
							v81 = v2
							v82 = base.AtomicFence(m)
							v85 = v81
							m.G0 = v7 + int32(1024)
							return v85
						}
					}
				}
			}
		}
	}
}
