package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN14Rows_log_event13get_data_sizeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int64
	_ = v17
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v36 int64
	_ = v36
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		v16 = v7 + int32(6)
		v17 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))))
		if base.Ui64(v17) <= base.Ui64(int64(250)) {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))) = uint8(v17)
			v45 = v7 + int32(7)
		} else {
			if base.Ui64(v17) <= base.Ui64(int64(65535)) {
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 2))) = uint16(v17)
				v26 = int32(252)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))) = uint8(v26)
				v45 = v7 + int32(9)
			} else {
				if base.Ui64(v17) <= base.Ui64(int64(16777215)) {
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 2))) = uint16(v17)
					v33 = int32(253)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))) = uint8(v33)
					v36 = int64(base.Ui64(v17) >> (uint(int64(16)) % 64))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 3, 1))) = uint8(v36)
					v45 = v7 + int32(10)
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 8))) = v17
					v41 = int32(254)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))) = uint8(v41)
					v45 = v7 + int32(15)
				}
			}
		}
		v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 16, 4)))
		v51 = m.T0[v50].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v52 = m.ExcPending
		if v52 != 0 {
			return int32(0)
		} else {
			if base.Ui32(v51-int32(169)) < base.Ui32(int32(3)) {
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
				if v63 == int32(0) {
					v70 = int32(10)
				} else {
					v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))))
					v70 = v66 + int32(11)
				}
			} else {
				if base.Ui32(v51-int32(30)) <= base.Ui32(int32(2)) {
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
					if v63 == int32(0) {
						v70 = int32(10)
					} else {
						v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))))
						v70 = v66 + int32(11)
					}
				} else {
					v70 = int32(8)
				}
			}
			v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
			v77 = v45 - (v7 + int32(6)) + v70 + int32(base.Ui32(v72+int32(7))>>(uint(int32(3))%32))
			if v11 == int32(31) {
				v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
				v86 = int32(base.Ui32(v80+int32(7))>>(uint(int32(3))%32)) + v77
			} else {
				v86 = v77
			}
			v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
			v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
			m.G0 = v7 + int32(16)
			return v86 + v87 - v88
		}
	}
}
func F__ZN14Rows_log_event16write_compressedEP16Log_event_writer(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v22 int32
	_ = v22
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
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
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	v17 = v15 - v16
	v18 = F_compressBound(m, v17)
	mBase = m.M
	v22 = (v18 + int32(13)) & int32(-8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v22
	if base.Ui32(v22) <= base.Ui32(int32(4096)) {
		v30 = v13 - (v22+int32(15))&int32(-16)
		m.G0 = v30
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v30
		v40 = v30
		v41 = int32(1)
		v44 = F__Z19binlog_buf_compressPKhPhjPj(m, v16, v40, v17, v13+int32(12))
		mBase = m.M
		v45 = m.ExcPending
		if v45 != 0 {
			return int32(0)
		} else {
			if v44 != 0 {
				v68 = v41
				if base.Ui32(v22) < base.Ui32(int32(4097)) {
					v78 = v68
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v15
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v16
					m.G0 = v13 + int32(16)
					return v78
				} else {
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
					v73 = v68
					v74 = v71
					F_my_free(m, v74)
					mBase = m.M
					v76 = m.ExcPending
					if v76 != 0 {
						return int32(0)
					} else {
						v78 = v73
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v15
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v16
						m.G0 = v13 + int32(16)
						return v78
					}
				}
			} else {
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v46 + v47
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 40, 4)))
				v52 = m.T0[v51].(func(*base.Module, int32) int32)(m, l0)
				mBase = m.M
				v53 = m.ExcPending
				if v53 != 0 {
					return int32(0)
				} else {
					v54 = F__ZN9Log_event12write_headerEP16Log_event_writerm(m, l0, l1, v52)
					mBase = m.M
					v55 = m.ExcPending
					if v55 != 0 {
						return int32(0)
					} else {
						if v54 != 0 {
							v68 = v41
							if base.Ui32(v22) < base.Ui32(int32(4097)) {
								v78 = v68
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v15
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v16
								m.G0 = v13 + int32(16)
								return v78
							} else {
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
								v73 = v68
								v74 = v71
								F_my_free(m, v74)
								mBase = m.M
								v76 = m.ExcPending
								if v76 != 0 {
									return int32(0)
								} else {
									v78 = v73
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v15
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v16
									m.G0 = v13 + int32(16)
									return v78
								}
							}
						} else {
							v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4)))
							v58 = m.T0[v57].(func(*base.Module, int32, int32) int32)(m, l0, l1)
							mBase = m.M
							v59 = m.ExcPending
							if v59 != 0 {
								return int32(0)
							} else {
								if v58 != 0 {
									v68 = v41
									if base.Ui32(v22) < base.Ui32(int32(4097)) {
										v78 = v68
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v15
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v16
										m.G0 = v13 + int32(16)
										return v78
									} else {
										v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
										v73 = v68
										v74 = v71
										F_my_free(m, v74)
										mBase = m.M
										v76 = m.ExcPending
										if v76 != 0 {
											return int32(0)
										} else {
											v78 = v73
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v15
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v16
											m.G0 = v13 + int32(16)
											return v78
										}
									}
								} else {
									v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4)))
									v62 = m.T0[v61].(func(*base.Module, int32, int32) int32)(m, l0, l1)
									mBase = m.M
									v63 = m.ExcPending
									if v63 != 0 {
										return int32(0)
									} else {
										if v62 != 0 {
											v68 = v41
											if base.Ui32(v22) < base.Ui32(int32(4097)) {
												v78 = v68
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v15
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v16
												m.G0 = v13 + int32(16)
												return v78
											} else {
												v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
												v73 = v68
												v74 = v71
												F_my_free(m, v74)
												mBase = m.M
												v76 = m.ExcPending
												if v76 != 0 {
													return int32(0)
												} else {
													v78 = v73
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v15
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v16
													m.G0 = v13 + int32(16)
													return v78
												}
											}
										} else {
											v64 = F__ZN16Log_event_writer12write_footerEv(m, l1)
											mBase = m.M
											v65 = m.ExcPending
											if v65 != 0 {
												return int32(0)
											} else {
												v68 = base.B2i32(v64 != int32(0))
												if base.Ui32(v22) < base.Ui32(int32(4097)) {
													v78 = v68
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v15
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v16
													m.G0 = v13 + int32(16)
													return v78
												} else {
													v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
													v73 = v68
													v74 = v71
													F_my_free(m, v74)
													mBase = m.M
													v76 = m.ExcPending
													if v76 != 0 {
														return int32(0)
													} else {
														v78 = v73
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v15
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v16
														m.G0 = v13 + int32(16)
														return v78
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
		v34 = F_my_malloc(m, v22, int32(65552))
		mBase = m.M
		v37 = m.ExcPending
		if v37 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v34
			if v34 != 0 {
				v40 = v34
				v41 = int32(1)
				v44 = F__Z19binlog_buf_compressPKhPhjPj(m, v16, v40, v17, v13+int32(12))
				mBase = m.M
				v45 = m.ExcPending
				if v45 != 0 {
					return int32(0)
				} else {
					if v44 != 0 {
						v68 = v41
						if base.Ui32(v22) < base.Ui32(int32(4097)) {
							v78 = v68
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v15
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v16
							m.G0 = v13 + int32(16)
							return v78
						} else {
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
							v73 = v68
							v74 = v71
							F_my_free(m, v74)
							mBase = m.M
							v76 = m.ExcPending
							if v76 != 0 {
								return int32(0)
							} else {
								v78 = v73
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v15
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v16
								m.G0 = v13 + int32(16)
								return v78
							}
						}
					} else {
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v46 + v47
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 40, 4)))
						v52 = m.T0[v51].(func(*base.Module, int32) int32)(m, l0)
						mBase = m.M
						v53 = m.ExcPending
						if v53 != 0 {
							return int32(0)
						} else {
							v54 = F__ZN9Log_event12write_headerEP16Log_event_writerm(m, l0, l1, v52)
							mBase = m.M
							v55 = m.ExcPending
							if v55 != 0 {
								return int32(0)
							} else {
								if v54 != 0 {
									v68 = v41
									if base.Ui32(v22) < base.Ui32(int32(4097)) {
										v78 = v68
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v15
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v16
										m.G0 = v13 + int32(16)
										return v78
									} else {
										v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
										v73 = v68
										v74 = v71
										F_my_free(m, v74)
										mBase = m.M
										v76 = m.ExcPending
										if v76 != 0 {
											return int32(0)
										} else {
											v78 = v73
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v15
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v16
											m.G0 = v13 + int32(16)
											return v78
										}
									}
								} else {
									v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4)))
									v58 = m.T0[v57].(func(*base.Module, int32, int32) int32)(m, l0, l1)
									mBase = m.M
									v59 = m.ExcPending
									if v59 != 0 {
										return int32(0)
									} else {
										if v58 != 0 {
											v68 = v41
											if base.Ui32(v22) < base.Ui32(int32(4097)) {
												v78 = v68
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v15
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v16
												m.G0 = v13 + int32(16)
												return v78
											} else {
												v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
												v73 = v68
												v74 = v71
												F_my_free(m, v74)
												mBase = m.M
												v76 = m.ExcPending
												if v76 != 0 {
													return int32(0)
												} else {
													v78 = v73
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v15
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v16
													m.G0 = v13 + int32(16)
													return v78
												}
											}
										} else {
											v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4)))
											v62 = m.T0[v61].(func(*base.Module, int32, int32) int32)(m, l0, l1)
											mBase = m.M
											v63 = m.ExcPending
											if v63 != 0 {
												return int32(0)
											} else {
												if v62 != 0 {
													v68 = v41
													if base.Ui32(v22) < base.Ui32(int32(4097)) {
														v78 = v68
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v15
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v16
														m.G0 = v13 + int32(16)
														return v78
													} else {
														v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
														v73 = v68
														v74 = v71
														F_my_free(m, v74)
														mBase = m.M
														v76 = m.ExcPending
														if v76 != 0 {
															return int32(0)
														} else {
															v78 = v73
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v15
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v16
															m.G0 = v13 + int32(16)
															return v78
														}
													}
												} else {
													v64 = F__ZN16Log_event_writer12write_footerEv(m, l1)
													mBase = m.M
													v65 = m.ExcPending
													if v65 != 0 {
														return int32(0)
													} else {
														v68 = base.B2i32(v64 != int32(0))
														if base.Ui32(v22) < base.Ui32(int32(4097)) {
															v78 = v68
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v15
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v16
															m.G0 = v13 + int32(16)
															return v78
														} else {
															v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
															v73 = v68
															v74 = v71
															F_my_free(m, v74)
															mBase = m.M
															v76 = m.ExcPending
															if v76 != 0 {
																return int32(0)
															} else {
																v78 = v73
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v15
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v16
																m.G0 = v13 + int32(16)
																return v78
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
				v73 = int32(1)
				v74 = int32(0)
				F_my_free(m, v74)
				mBase = m.M
				v76 = m.ExcPending
				if v76 != 0 {
					return int32(0)
				} else {
					v78 = v73
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v15
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v16
					m.G0 = v13 + int32(16)
					return v78
				}
			}
		}
	}
}
func F__ZN14Rows_log_eventC2EP3THDP5TABLEyPK9st_bitmapb14Log_event_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int64
	_ = v34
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
	var v57 int64
	_ = v57
	var v60 int64
	_ = v60
	var v65 int32
	_ = v65
	var v68 int64
	_ = v68
	var v69 int64
	_ = v69
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v78 int64
	_ = v78
	var v79 int32
	_ = v79
	var v80 int64
	_ = v80
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v169, v169__h uint64
	_, _ = v169, v169__h
	var v172 int32
	_ = v172
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v205 int64
	_ = v205
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v226 int64
	_ = v226
	var v227 int64
	_ = v227
	var v228 int64
	_ = v228
	var v234 int32
	_ = v234
	var v235 int64
	_ = v235
	var v236 int64
	_ = v236
	var v241 int32
	_ = v241
	var v242 int64
	_ = v242
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	v8 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v8
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16749940)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v23
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7416, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v25
	v27 = int32(1)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7420, 4)))
	if l5 != 0 {
		v31 = int32(2)
	} else {
		v31 = v27
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v28
	v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1904, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16750712)
	v45 = base.I32_wrap_i64(int64(base.Ui64(v34)>>(uint(int64(22))%64))) & int32(32768)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 2))) = uint16(v45)
	if l2 != 0 {
		v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 588, 4)))
		v49 = v48
	} else {
		v49 = v27
	}
	v50 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = v50
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4))) = l6
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 2))) = uint16(v50)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v50
	v57 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 8))) = v57
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v49
	v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1904, 8)))
	if v60&int64(67108864) != v57 {
		v65 = int32(2)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 2))) = uint16(v65)
		v68 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1904, 8)))
		v69 = v68
		v70 = v65
	} else {
		v69 = v60
		v70 = v8
	}
	if v69&int64(134217728) != int64(0) {
		v76 = v70 | int32(4)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 2))) = uint16(v76)
		v78 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1904, 8)))
		v79 = v76
		v80 = v78
	} else {
		v79 = v70
		v80 = v69
	}
	if v80&int64(32768) != int64(0) {
		v86 = v79 | int32(128)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 2))) = uint16(v86)
	} else {
	}
	v88 = m.G0
	v90 = l0 + int32(72)
	if base.Ui32(v49) < base.Ui32(int32(129)) {
		v96 = l0 + int32(128)
	} else {
		v96 = int32(0)
	}
	v97 = F_my_bitmap_init(m, v90, v96, v49)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		v241 = int32(m.ExcTag)
		v242 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v88
		v245 = F__ZN9Log_eventD2Ev(m, l0)
		mBase = m.M
		v248 = m.ExcPending
		if v248 != 0 {
		} else {
			{
				m.ExcTag = uint32(v241)
				m.ExcVals[0] = uint64(v242)
				m.ExcPending = 1
			}
		}
		return int32(0)
	} else {
		if l4 == int32(0) {
		} else {
			if v97 != 0 {
			} else {
				v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
				v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
				v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 16, 4)))
				v115 = int32(63)
				v117 = int32(6)
				v118 = int32(base.Ui32(v114+v115) >> (uint(v117) % 32))
				v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4)))
				v123 = int32(base.Ui32(v119+v115) >> (uint(v117) % 32))
				v125 = v123 - int32(1)
				if base.Ui32(v118) < base.Ui32(v125) {
					v127 = v118
				} else {
					v127 = v125
				}
				if v127 == int32(0) {
					v214 = v112
					v217 = v113
				} else {
					v134 = v112 + v127<<(uint(int32(3))%32)
					v136 = v112 + int32(8)
					if base.Ui32(v136) < base.Ui32(v134) {
						v138 = v134
					} else {
						v138 = v136
					}
					v139 = v112 ^ int32(-1) + v138
					if base.Ui32(v139) < base.Ui32(int32(40)) {
						v181 = v112
						v184 = v113
						v194 = v181
						v197 = v184
						for {
							v205 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 8))) = v205
							v207 = int32(8)
							v208 = v197 + v207
							v210 = v194 + v207
							if base.Ui32(v210) < base.Ui32(v134) {
								v194 = v210
								v197 = v208
								continue
							} else {
								break
							}
							break
						}
						v214 = v210
						v217 = v208
					} else {
						if base.Ui32(int32(-16)) < base.Ui32(v113-v112) {
							v181 = v112
							v184 = v113
							v194 = v181
							v197 = v184
							for {
								v205 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 8))) = v205
								v207 = int32(8)
								v208 = v197 + v207
								v210 = v194 + v207
								if base.Ui32(v210) < base.Ui32(v134) {
									v194 = v210
									v197 = v208
									continue
								} else {
									break
								}
								break
							}
							v214 = v210
							v217 = v208
						} else {
							v145 = int32(3)
							v148 = int32(base.Ui32(v139)>>(uint(v145)%32)) + int32(1)
							v150 = v148 & int32(1073741822)
							v152 = v150 << (uint(v145) % 32)
							v153 = v113 + v152
							v154 = v152 + v112
							v158 = v112
							v159 = v113
							v164 = v150
							for {
								v168 = int32(0)
								base.Simd_p_fx0(m, v159, v158)
								v172 = int32(16)
								v177 = v164 - int32(2)
								if v177 != 0 {
									v158 = v158 + v172
									v159 = v159 + v172
									v164 = v177
									continue
								} else {
									break
								}
								break
							}
							if v150 == v148 {
								v214 = v154
								v217 = v153
							} else {
								v181 = v154
								v184 = v153
								v194 = v181
								v197 = v184
								for {
									v205 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 8))) = v205
									v207 = int32(8)
									v208 = v197 + v207
									v210 = v194 + v207
									if base.Ui32(v210) < base.Ui32(v134) {
										v194 = v210
										v197 = v208
										continue
									} else {
										break
									}
									break
								}
								v214 = v210
								v217 = v208
							}
						}
					}
				}
				if base.Ui32(v123) <= base.Ui32(v118) {
					v226 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 8)))
					v227 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 8)))
					v228 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 8))) = v226&(v227^v228) ^ v227
				} else {
				}
				v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 4, 4)))
				v235 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 8)))
				v236 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 8, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 8))) = v235 & (v236 ^ int64(-1))
			}
		}
		return l0
	}
}
