package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_BN_dec2bn(m *base.Module, l0 int32, l1 int32) int32 {
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = F_wolfssl_bn_radix2bn(m, l0, l1, int32(10))
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return v4
	}
}
func F_wolfSSL_BN_dup(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	if l0 == int32(0) {
		return int32(0)
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v7 == int32(0) {
			return int32(0)
		} else {
			v11 = F_wolfSSL_Malloc(m, int32(2068))
			mBase = m.M
			v14 = m.ExcPending
			if v14 != 0 {
				return int32(0)
			} else {
				if v11 == int32(0) {
					return int32(0)
				} else {
					v17 = int32(0)
					base.MemoryFill(m, v11, v17, int32(2068))
					v21 = v11 + int32(8)
					if v21 == v17 {
					} else {
						v25 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 2))) = uint16(v25)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = v25
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 1))) = uint8(v25)
						v31 = int32(513)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 2, 2))) = uint16(v31)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v21
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					if v36 != 0 {
						v37 = int32(0)
						v46 = base.B2i32(v36 == v37) | base.B2i32(v21 == v37)
						if v46 != 0 {
							v47 = int32(-98)
						} else {
							v47 = v37
						}
						v49 = base.B2i32(v36 == v21)
						if v36 == v21 {
							v50 = v47
						} else {
							v50 = int32(-98)
						}
						if v36 == v21 {
							v74 = v50
						} else {
							if v46 != 0 {
								v74 = v50
							} else {
								v52 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 2))))
								v53 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 2, 2))))
								if base.Ui32(v53) < base.Ui32(v52) {
									v74 = int32(-98)
								} else {
									if v52 == int32(0) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = int32(0)
									} else {
										v60 = v52 << (uint(int32(2)) % 32)
										if v60 == int32(0) {
										} else {
											base.MemoryCopy(m, v11+int32(16), v36+int32(8), v60)
										}
									}
									v69 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 2))))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 2))) = uint16(v69)
									v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 1))) = uint8(v71)
									v74 = int32(0)
								}
							}
						}
						if v74 == int32(0) {
							v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v78
							return v11
						} else {
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
							F_wolfSSL_Free(m, v11)
							mBase = m.M
							v85 = m.ExcPending
							if v85 != 0 {
								return int32(0)
							} else {
								return int32(0)
							}
						}
					} else {
						F_wolfSSL_Free(m, v11)
						mBase = m.M
						v85 = m.ExcPending
						if v85 != 0 {
							return int32(0)
						} else {
							return int32(0)
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_BN_gcd(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	v5 = int32(0)
	if l0 == v5 {
		v27 = v5
	} else {
		if l1 == int32(0) {
			v27 = v5
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v10 == int32(0) {
				v27 = v5
			} else {
				if l2 == int32(0) {
					v27 = v5
				} else {
					v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					if v15 == int32(0) {
						v27 = v5
					} else {
						v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
						if v18 == int32(0) {
							v27 = v5
						} else {
							v21 = F_sp_gcd(m, v15, v18, v10)
							mBase = m.M
							v27 = base.B2i32(v21 == int32(0))
						}
					}
				}
			}
		}
	}
	return v27
}
func F_wolfSSL_BN_is_zero(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	v2 = int32(0)
	if l0 == v2 {
		v12 = v2
	} else {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v5 == int32(0) {
			v12 = v2
		} else {
			v8 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 2))))
			v12 = base.B2i32(v8 == int32(0))
		}
	}
	return v12
}
func F_wolfSSL_BN_mod_exp(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v46 int32
	_ = v46
	v6 = int32(0)
	if l0 == v6 {
		v46 = v6
	} else {
		if l1 == int32(0) {
			v46 = v6
		} else {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v11 == int32(0) {
				v46 = v6
			} else {
				if l2 == int32(0) {
					v46 = v6
				} else {
					v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					if v16 == int32(0) {
						v46 = v6
					} else {
						if l3 == int32(0) {
							v46 = v6
						} else {
							v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
							if v21 == int32(0) {
								v46 = v6
							} else {
								v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
								if v24 == int32(0) {
									v46 = v6
								} else {
									v28 = int32(-98)
									if v16 == int32(0) {
										v39 = v28
									} else {
										if v21 == int32(0) {
											v39 = v28
										} else {
											if v24 == int32(0) {
												v39 = v28
											} else {
												if v11 == int32(0) {
													v39 = v28
												} else {
													v37 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 2))))
													v38 = F_sp_exptmod_ex(m, v16, v21, v37, v24, v11)
													mBase = m.M
													v39 = v38
												}
											}
										}
									}
									v46 = base.B2i32(v39 == int32(0))
								}
							}
						}
					}
				}
			}
		}
	}
	return v46
}
func F_wolfssl_bn_radix2bn(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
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
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	v4 = int32(0)
	if l0 == v4 {
		v63 = v4
		return v63
	} else {
		if l1 == int32(0) {
			v63 = v4
			return v63
		} else {
			v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
			if v10 == int32(0) {
				v63 = v4
				return v63
			} else {
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				if v13 == int32(0) {
					v17 = F_wolfSSL_Malloc(m, int32(2068))
					mBase = m.M
					v20 = m.ExcPending
					if v20 != 0 {
						return int32(0)
					} else {
						if v17 == int32(0) {
							v58 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
							v63 = v58
							return v63
						} else {
							v24 = int32(0)
							base.MemoryFill(m, v17, v24, int32(2068))
							v28 = v17 + int32(8)
							if v28 == v24 {
							} else {
								v32 = int32(0)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 2))) = uint16(v32)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4))) = v32
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 1))) = uint8(v32)
								v38 = int32(513)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 2, 2))) = uint16(v38)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v28
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
							v44 = v17
							v45 = v17
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
							v47 = F_sp_read_radix(m, v46, l1, l2)
							mBase = m.M
							v48 = int32(0)
							v49 = base.B2i32(v47 == v48)
							if v45 == v48 {
								v63 = v49
								return v63
							} else {
								if v47 == int32(0) {
									v63 = v49
									return v63
								} else {
									v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
									F_wolfSSL_Free(m, v45)
									mBase = m.M
									v56 = m.ExcPending
									if v56 != 0 {
										return int32(0)
									} else {
										v58 = v49
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
										v63 = v58
										return v63
									}
								}
							}
						}
					}
				} else {
					v44 = v13
					v45 = v4
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
					v47 = F_sp_read_radix(m, v46, l1, l2)
					mBase = m.M
					v48 = int32(0)
					v49 = base.B2i32(v47 == v48)
					if v45 == v48 {
						v63 = v49
						return v63
					} else {
						if v47 == int32(0) {
							v63 = v49
							return v63
						} else {
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
							F_wolfSSL_Free(m, v45)
							mBase = m.M
							v56 = m.ExcPending
							if v56 != 0 {
								return int32(0)
							} else {
								v58 = v49
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
								v63 = v58
								return v63
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfssl_bn_set_value(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v99 int32
	_ = v99
	v3 = int32(0)
	v5 = int32(-1)
	if l0 == v3 {
		v99 = v5
		return v99
	} else {
		if l1 == int32(0) {
			v99 = v5
			return v99
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			if v10 == int32(0) {
				v14 = F_wolfSSL_Malloc(m, int32(2068))
				mBase = m.M
				v17 = m.ExcPending
				if v17 != 0 {
					return int32(0)
				} else {
					if v14 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
						v99 = int32(-1)
						return v99
					} else {
						v20 = int32(0)
						base.MemoryFill(m, v14, v20, int32(2068))
						v24 = v14 + int32(8)
						if v24 == v20 {
						} else {
							v28 = int32(0)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v28)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4))) = v28
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 1))) = uint8(v28)
							v34 = int32(513)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2, 2))) = uint16(v34)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v24
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v14
						v40 = v14
						v41 = v14
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4)))
						v45 = int32(0)
						v54 = base.B2i32(l1 == v45) | base.B2i32(v44 == v45)
						if v54 != 0 {
							v55 = int32(-98)
						} else {
							v55 = v45
						}
						v57 = base.B2i32(l1 == v44)
						if l1 == v44 {
							v58 = v55
						} else {
							v58 = int32(-98)
						}
						if l1 == v44 {
							v82 = v58
						} else {
							if v54 != 0 {
								v82 = v58
							} else {
								v60 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
								v61 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2, 2))))
								if base.Ui32(v61) < base.Ui32(v60) {
									v82 = int32(-98)
								} else {
									if v60 == int32(0) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 4))) = int32(0)
									} else {
										v68 = v60 << (uint(int32(2)) % 32)
										if v68 == int32(0) {
										} else {
											v71 = int32(8)
											base.MemoryCopy(m, v44+v71, l1+v71, v68)
										}
									}
									v77 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 2))) = uint16(v77)
									v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 1))) = uint8(v79)
									v82 = int32(0)
								}
							}
						}
						if v82 != 0 {
							v84 = int32(-1)
						} else {
							v84 = int32(1)
						}
						if v41 == int32(0) {
							v99 = v84
							return v99
						} else {
							if v82 == int32(0) {
								v99 = v84
								return v99
							} else {
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
								F_wolfSSL_Free(m, v41)
								mBase = m.M
								v91 = m.ExcPending
								if v91 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
									v99 = int32(-1)
									return v99
								}
							}
						}
					}
				}
			} else {
				v40 = v10
				v41 = v3
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4)))
				v45 = int32(0)
				v54 = base.B2i32(l1 == v45) | base.B2i32(v44 == v45)
				if v54 != 0 {
					v55 = int32(-98)
				} else {
					v55 = v45
				}
				v57 = base.B2i32(l1 == v44)
				if l1 == v44 {
					v58 = v55
				} else {
					v58 = int32(-98)
				}
				if l1 == v44 {
					v82 = v58
				} else {
					if v54 != 0 {
						v82 = v58
					} else {
						v60 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
						v61 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2, 2))))
						if base.Ui32(v61) < base.Ui32(v60) {
							v82 = int32(-98)
						} else {
							if v60 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 4))) = int32(0)
							} else {
								v68 = v60 << (uint(int32(2)) % 32)
								if v68 == int32(0) {
								} else {
									v71 = int32(8)
									base.MemoryCopy(m, v44+v71, l1+v71, v68)
								}
							}
							v77 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 2))) = uint16(v77)
							v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 1))) = uint8(v79)
							v82 = int32(0)
						}
					}
				}
				if v82 != 0 {
					v84 = int32(-1)
				} else {
					v84 = int32(1)
				}
				if v41 == int32(0) {
					v99 = v84
					return v99
				} else {
					if v82 == int32(0) {
						v99 = v84
						return v99
					} else {
						v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
						F_wolfSSL_Free(m, v41)
						mBase = m.M
						v91 = m.ExcPending
						if v91 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
							v99 = int32(-1)
							return v99
						}
					}
				}
			}
		}
	}
}
