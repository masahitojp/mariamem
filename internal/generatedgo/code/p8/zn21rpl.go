package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN21rpl_binlog_state_base12reset_nolockEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v3 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v5 = int32(0)
	goto L4
L2:
	;
	goto L3
L3:
	;
	F_my_hash_reset(m, l0)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L10
	} else {
		goto L13
	}
L4:
	;
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if base.Ui32(v5) < base.Ui32(v7) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L3
L6:
	;
	F_my_hash_free(m, v14+int32(4))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+v5*int32(12))), 8, 4)))
	v14 = v13
	goto L9
L8:
	;
	v14 = int32(0)
	goto L9
L9:
	;
	goto L6
L10:
	;
	return
L11:
	;
	v20 = v5 + int32(1)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if base.Ui32(v20) < base.Ui32(v21) {
		v5 = v20
		goto L4
	} else {
		goto L12
	}
L12:
	;
	goto L5
L13:
	;
	return
}
func F__ZN21rpl_binlog_state_base20alloc_element_nolockEPK8rpl_gtid(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int64
	_ = v37
	var v39 int32
	_ = v39
	var v40, v40__h uint64
	_, _ = v40, v40__h
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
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
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	v3 = int32(0)
	v9 = F_my_malloc(m, int32(80), v3)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		v15 = F_my_malloc(m, int32(16), int32(0))
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			if v9 == int32(0) {
				if v9 == int32(0) {
					v61 = v15
					v63 = int32(1)
					if v61 == int32(0) {
						v69 = v63
						return v69
					} else {
						F_my_free(m, v61)
						mBase = m.M
						v67 = m.ExcPending
						if v67 != 0 {
							return int32(0)
						} else {
							v69 = v63
							return v69
						}
					}
				} else {
					v57 = v15
					F_my_free(m, v9)
					mBase = m.M
					v60 = m.ExcPending
					if v60 != 0 {
						return int32(0)
					} else {
						v61 = v57
						v63 = int32(1)
						if v61 == int32(0) {
							v69 = v63
							return v69
						} else {
							F_my_free(m, v61)
							mBase = m.M
							v67 = m.ExcPending
							if v67 != 0 {
								return int32(0)
							} else {
								v69 = v63
								return v69
							}
						}
					}
				}
			} else {
				if v15 == int32(0) {
					if v9 == int32(0) {
						v61 = v15
						v63 = int32(1)
						if v61 == int32(0) {
							v69 = v63
							return v69
						} else {
							F_my_free(m, v61)
							mBase = m.M
							v67 = m.ExcPending
							if v67 != 0 {
								return int32(0)
							} else {
								v69 = v63
								return v69
							}
						}
					} else {
						v57 = v15
						F_my_free(m, v9)
						mBase = m.M
						v60 = m.ExcPending
						if v60 != 0 {
							return int32(0)
						} else {
							v61 = v57
							v63 = int32(1)
							if v61 == int32(0) {
								v69 = v63
								return v69
							} else {
								F_my_free(m, v61)
								mBase = m.M
								v67 = m.ExcPending
								if v67 != 0 {
									return int32(0)
								} else {
									v69 = v63
									return v69
								}
							}
						}
					}
				} else {
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v21
					v23 = int32(0)
					v24 = int32(4)
					v25 = v9 + v24
					v34 = F_my_hash_init2(m, v23, v25, v23, int32(18521900), int32(32), v24, v24, v23, int32(663), int32(1))
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 68, 4))) = v15
						v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 8))) = v37
						v39 = int32(0)
						base.Simd_p_fx0(m, l1, v15)
						v43 = F_my_hash_insert(m, v25, v15)
						mBase = m.M
						v44 = m.ExcPending
						if v44 != 0 {
							return int32(0)
						} else {
							if v43 == int32(0) {
								v47 = F_my_hash_insert(m, l0, v9)
								mBase = m.M
								v48 = m.ExcPending
								if v48 != 0 {
									return int32(0)
								} else {
									if v47 == int32(0) {
										v69 = v3
										return v69
									} else {
										v52 = int32(0)
										F_my_hash_free(m, v25)
										mBase = m.M
										v54 = m.ExcPending
										if v54 != 0 {
											return int32(0)
										} else {
											v57 = v52
											F_my_free(m, v9)
											mBase = m.M
											v60 = m.ExcPending
											if v60 != 0 {
												return int32(0)
											} else {
												v61 = v57
												v63 = int32(1)
												if v61 == int32(0) {
													v69 = v63
													return v69
												} else {
													F_my_free(m, v61)
													mBase = m.M
													v67 = m.ExcPending
													if v67 != 0 {
														return int32(0)
													} else {
														v69 = v63
														return v69
													}
												}
											}
										}
									}
								}
							} else {
								v52 = v15
								F_my_hash_free(m, v25)
								mBase = m.M
								v54 = m.ExcPending
								if v54 != 0 {
									return int32(0)
								} else {
									v57 = v52
									F_my_free(m, v9)
									mBase = m.M
									v60 = m.ExcPending
									if v60 != 0 {
										return int32(0)
									} else {
										v61 = v57
										v63 = int32(1)
										if v61 == int32(0) {
											v69 = v63
											return v69
										} else {
											F_my_free(m, v61)
											mBase = m.M
											v67 = m.ExcPending
											if v67 != 0 {
												return int32(0)
											} else {
												v69 = v63
												return v69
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
