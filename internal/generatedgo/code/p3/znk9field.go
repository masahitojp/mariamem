package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK9Field_bit7key_cmpEPKhj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	if v7 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v66
L2:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 1))))
	v10 = int32(-1)
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
	if base.Ui32(int32(9)) <= base.Ui32(v7+v14) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v31 = l1
	goto L4
L4:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v38 = int32(0)
	if v37 == v38 {
		v62 = v38
		goto L10
	} else {
		goto L11
	}
L5:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1, 1))))
	v22 = v18<<(uint(int32(8))%32) | v9
	goto L7
L6:
	;
	v22 = v9
	goto L7
L7:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v28 = (v10<<(uint(v7)%32)^v10)&int32(base.Ui32(v22)>>(uint(v14)%32))&int32(255) - v27
	if v28 != 0 {
		v66 = v28
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v31 = l1 + int32(1)
	goto L4
L9:
	;
	v66 = v62
	goto L1
L10:
	;
	goto L9
L11:
	;
	v43 = v36
	v44 = v31
	v45 = v37
	goto L12
L12:
	;
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))))
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))))
	if v49 == v50 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v62 = v49 - v50
	goto L10
L14:
	;
	v52 = int32(1)
	v57 = v45 - v52
	if v57 != 0 {
		v43 = v43 + v52
		v44 = v44 + v52
		v45 = v57
		goto L12
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	goto L13
L17:
	;
	v62 = v38
	goto L10
}
func F__ZNK9Field_int18rpl_conv_type_fromERK11Conv_sourcePK14Relay_log_infoRK10Conv_param(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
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
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 248, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4)))
		v20 = m.T0[v19].(func(*base.Module, int32) int32)(m, v17)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			if v13 == v20 {
				v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))))
				if v23 == int32(0) {
					v79 = int32(0)
					m.G0 = v9 + int32(16)
					return v79
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(0)
					v30 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 160, 4)))
					v35 = m.T0[v34].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, v23, l2, v30, v9+int32(12))
					mBase = m.M
					v36 = m.ExcPending
					if v36 != 0 {
						return int32(0)
					} else {
						if v35 == int32(0) {
							v79 = int32(4)
						} else {
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
							if v41 < int32(0) {
								v44 = int32(2)
							} else {
								v44 = int32(3)
							}
							if v41 != 0 {
								v46 = v44
							} else {
								v46 = int32(0)
							}
							v79 = v46
						}
						m.G0 = v9 + int32(16)
						return v79
					}
				}
			} else {
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				if v47 == int32(18769752) {
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 288, 4)))
					v61 = m.T0[v60].(func(*base.Module, int32, int32) int32)(m, v47, l1)
					mBase = m.M
					v62 = m.ExcPending
					if v62 != 0 {
						return int32(0)
					} else {
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 236, 4)))
						v65 = m.T0[v64].(func(*base.Module, int32) int32)(m, l0)
						mBase = m.M
						v66 = m.ExcPending
						if v66 != 0 {
							return int32(0)
						} else {
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 480, 4)))
							v72 = m.T0[v71].(func(*base.Module, int32) int32)(m, l0)
							mBase = m.M
							v73 = m.ExcPending
							if v73 != 0 {
								return int32(0)
							} else {
								if base.Ui32(v72) < base.Ui32(v61) {
									v75 = int32(3)
								} else {
									v75 = int32(0)
								}
								if base.Ui32(v61) < base.Ui32(v72) {
									v77 = int32(2)
								} else {
									v77 = v75
								}
								v79 = v77
								m.G0 = v9 + int32(16)
								return v79
							}
						}
					}
				} else {
					if v47 == int32(18769716) {
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 288, 4)))
						v61 = m.T0[v60].(func(*base.Module, int32, int32) int32)(m, v47, l1)
						mBase = m.M
						v62 = m.ExcPending
						if v62 != 0 {
							return int32(0)
						} else {
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 236, 4)))
							v65 = m.T0[v64].(func(*base.Module, int32) int32)(m, l0)
							mBase = m.M
							v66 = m.ExcPending
							if v66 != 0 {
								return int32(0)
							} else {
								v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 480, 4)))
								v72 = m.T0[v71].(func(*base.Module, int32) int32)(m, l0)
								mBase = m.M
								v73 = m.ExcPending
								if v73 != 0 {
									return int32(0)
								} else {
									if base.Ui32(v72) < base.Ui32(v61) {
										v75 = int32(3)
									} else {
										v75 = int32(0)
									}
									if base.Ui32(v61) < base.Ui32(v72) {
										v77 = int32(2)
									} else {
										v77 = v75
									}
									v79 = v77
									m.G0 = v9 + int32(16)
									return v79
								}
							}
						}
					} else {
						if v47 == int32(18769740) {
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 288, 4)))
							v61 = m.T0[v60].(func(*base.Module, int32, int32) int32)(m, v47, l1)
							mBase = m.M
							v62 = m.ExcPending
							if v62 != 0 {
								return int32(0)
							} else {
								v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 236, 4)))
								v65 = m.T0[v64].(func(*base.Module, int32) int32)(m, l0)
								mBase = m.M
								v66 = m.ExcPending
								if v66 != 0 {
									return int32(0)
								} else {
									v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 480, 4)))
									v72 = m.T0[v71].(func(*base.Module, int32) int32)(m, l0)
									mBase = m.M
									v73 = m.ExcPending
									if v73 != 0 {
										return int32(0)
									} else {
										if base.Ui32(v72) < base.Ui32(v61) {
											v75 = int32(3)
										} else {
											v75 = int32(0)
										}
										if base.Ui32(v61) < base.Ui32(v72) {
											v77 = int32(2)
										} else {
											v77 = v75
										}
										v79 = v77
										m.G0 = v9 + int32(16)
										return v79
									}
								}
							}
						} else {
							if v47 == int32(18769692) {
								v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 288, 4)))
								v61 = m.T0[v60].(func(*base.Module, int32, int32) int32)(m, v47, l1)
								mBase = m.M
								v62 = m.ExcPending
								if v62 != 0 {
									return int32(0)
								} else {
									v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 236, 4)))
									v65 = m.T0[v64].(func(*base.Module, int32) int32)(m, l0)
									mBase = m.M
									v66 = m.ExcPending
									if v66 != 0 {
										return int32(0)
									} else {
										v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 480, 4)))
										v72 = m.T0[v71].(func(*base.Module, int32) int32)(m, l0)
										mBase = m.M
										v73 = m.ExcPending
										if v73 != 0 {
											return int32(0)
										} else {
											if base.Ui32(v72) < base.Ui32(v61) {
												v75 = int32(3)
											} else {
												v75 = int32(0)
											}
											if base.Ui32(v61) < base.Ui32(v72) {
												v77 = int32(2)
											} else {
												v77 = v75
											}
											v79 = v77
											m.G0 = v9 + int32(16)
											return v79
										}
									}
								}
							} else {
								if v47 == int32(18769704) {
									v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
									v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 288, 4)))
									v61 = m.T0[v60].(func(*base.Module, int32, int32) int32)(m, v47, l1)
									mBase = m.M
									v62 = m.ExcPending
									if v62 != 0 {
										return int32(0)
									} else {
										v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 236, 4)))
										v65 = m.T0[v64].(func(*base.Module, int32) int32)(m, l0)
										mBase = m.M
										v66 = m.ExcPending
										if v66 != 0 {
											return int32(0)
										} else {
											v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 480, 4)))
											v72 = m.T0[v71].(func(*base.Module, int32) int32)(m, l0)
											mBase = m.M
											v73 = m.ExcPending
											if v73 != 0 {
												return int32(0)
											} else {
												if base.Ui32(v72) < base.Ui32(v61) {
													v75 = int32(3)
												} else {
													v75 = int32(0)
												}
												if base.Ui32(v61) < base.Ui32(v72) {
													v77 = int32(2)
												} else {
													v77 = v75
												}
												v79 = v77
												m.G0 = v9 + int32(16)
												return v79
											}
										}
									}
								} else {
									v79 = int32(4)
									m.G0 = v9 + int32(16)
									return v79
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZNK9Field_num7size_ofEv(m *base.Module, l0 int32) int32 {
	return int32(144)
}
func F__ZNK9Field_str16binlog_type_infoEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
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
	var v16 int32
	_ = v16
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 236, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 4)))
		v10 = m.T0[v9].(func(*base.Module, int32) int32)(m, v6)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 444, 4)))
			v14 = m.T0[v13].(func(*base.Module, int32) int32)(m, l1)
			mBase = m.M
			v15 = m.ExcPending
			if v15 != 0 {
				return
			} else {
				v16 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v16)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 19, 1))) = uint8(v10)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 18, 1))) = uint8(v16)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 2))) = uint16(v16)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(2)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = int64(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v14
				return
			}
		}
	}
}
