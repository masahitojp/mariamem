package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_PEM_read_PUBKEY(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	v5 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(160)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v5
	if l0 == v5 {
		v85 = v5
		F_FreeDer(m, v9)
		mBase = m.M
		v87 = m.ExcPending
		if v87 != 0 {
			return int32(0)
		} else {
			m.G0 = v9 + int32(160)
			return v85
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(0)
		v23 = F_wolfssl_read_file(m, l0, v9+int32(12), v9+int32(8))
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			if v23 != 0 {
				v85 = v5
				F_FreeDer(m, v9)
				mBase = m.M
				v87 = m.ExcPending
				if v87 != 0 {
					return int32(0)
				} else {
					m.G0 = v9 + int32(160)
					return v85
				}
			} else {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
				v31 = int32(0)
				base.MemoryFill(m, v9+int32(16), v31, int32(140))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = l3
				if l3 != 0 {
					v37 = int32(724)
				} else {
					v37 = v31
				}
				if l2 != 0 {
					v38 = l2
				} else {
					v38 = v37
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v38
				v41 = int32(0)
				v45 = F_PemToDer(m, v28, v27, int32(14), v9, v41, v9+int32(16), v41)
				mBase = m.M
				v46 = m.ExcPending
				if v46 != 0 {
					return int32(0)
				} else {
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
					if v28 != 0 {
						F_wolfSSL_Free(m, v28)
						mBase = m.M
						v49 = m.ExcPending
						if v49 != 0 {
							return int32(0)
						} else {
							v50 = int32(0)
							if v45 < v50 {
								v85 = v50
								F_FreeDer(m, v9)
								mBase = m.M
								v87 = m.ExcPending
								if v87 != 0 {
									return int32(0)
								} else {
									m.G0 = v9 + int32(160)
									return v85
								}
							} else {
								if v47 < int32(0) {
									v85 = v50
									F_FreeDer(m, v9)
									mBase = m.M
									v87 = m.ExcPending
									if v87 != 0 {
										return int32(0)
									} else {
										m.G0 = v9 + int32(160)
										return v85
									}
								} else {
									v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
									if v55 == int32(0) {
										v85 = v50
										F_FreeDer(m, v9)
										mBase = m.M
										v87 = m.ExcPending
										if v87 != 0 {
											return int32(0)
										} else {
											m.G0 = v9 + int32(160)
											return v85
										}
									} else {
										v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v58
										if l1 == int32(0) {
										} else {
											v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
											if v62 == int32(0) {
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v62
											}
										}
										v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4)))
										v72 = F_wolfSSL_d2i_PUBKEY(m, v9+int32(4), v9+int32(16), v71)
										mBase = m.M
										v73 = m.ExcPending
										if v73 != 0 {
											return int32(0)
										} else {
											if v72 == int32(0) {
												v85 = int32(0)
											} else {
												v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
												if l1 == int32(0) {
													v85 = v77
												} else {
													if v77 == int32(0) {
														v85 = v77
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v77
														v85 = v77
													}
												}
											}
											F_FreeDer(m, v9)
											mBase = m.M
											v87 = m.ExcPending
											if v87 != 0 {
												return int32(0)
											} else {
												m.G0 = v9 + int32(160)
												return v85
											}
										}
									}
								}
							}
						}
					} else {
						v50 = int32(0)
						if v45 < v50 {
							v85 = v50
							F_FreeDer(m, v9)
							mBase = m.M
							v87 = m.ExcPending
							if v87 != 0 {
								return int32(0)
							} else {
								m.G0 = v9 + int32(160)
								return v85
							}
						} else {
							if v47 < int32(0) {
								v85 = v50
								F_FreeDer(m, v9)
								mBase = m.M
								v87 = m.ExcPending
								if v87 != 0 {
									return int32(0)
								} else {
									m.G0 = v9 + int32(160)
									return v85
								}
							} else {
								v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
								if v55 == int32(0) {
									v85 = v50
									F_FreeDer(m, v9)
									mBase = m.M
									v87 = m.ExcPending
									if v87 != 0 {
										return int32(0)
									} else {
										m.G0 = v9 + int32(160)
										return v85
									}
								} else {
									v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v58
									if l1 == int32(0) {
									} else {
										v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										if v62 == int32(0) {
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v62
										}
									}
									v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4)))
									v72 = F_wolfSSL_d2i_PUBKEY(m, v9+int32(4), v9+int32(16), v71)
									mBase = m.M
									v73 = m.ExcPending
									if v73 != 0 {
										return int32(0)
									} else {
										if v72 == int32(0) {
											v85 = int32(0)
										} else {
											v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
											if l1 == int32(0) {
												v85 = v77
											} else {
												if v77 == int32(0) {
													v85 = v77
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v77
													v85 = v77
												}
											}
										}
										F_FreeDer(m, v9)
										mBase = m.M
										v87 = m.ExcPending
										if v87 != 0 {
											return int32(0)
										} else {
											m.G0 = v9 + int32(160)
											return v85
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
func F_wolfSSL_PEM_read_PrivateKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	v5 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(176)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v5
	if l0 == v5 {
		v108 = v5
		F_FreeDer(m, v9+int32(16))
		mBase = m.M
		v112 = m.ExcPending
		if v112 != 0 {
			return int32(0)
		} else {
			m.G0 = v9 + int32(176)
			return v108
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = int32(0)
		v25 = F_wolfssl_read_file(m, l0, v9+int32(28), v9+int32(24))
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return int32(0)
		} else {
			if v25 != 0 {
				v108 = v5
				F_FreeDer(m, v9+int32(16))
				mBase = m.M
				v112 = m.ExcPending
				if v112 != 0 {
					return int32(0)
				} else {
					m.G0 = v9 + int32(176)
					return v108
				}
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
				v33 = int32(0)
				base.MemoryFill(m, v9+int32(32), v33, int32(140))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = l3
				if l3 != 0 {
					v39 = int32(724)
				} else {
					v39 = v33
				}
				if l2 != 0 {
					v40 = l2
				} else {
					v40 = v39
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = v40
				v50 = F_PemToDer(m, v30, v29, int32(1), v9+int32(16), int32(0), v9+int32(32), v9+int32(12))
				mBase = m.M
				v51 = m.ExcPending
				if v51 != 0 {
					return int32(0)
				} else {
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4)))
					if v30 != 0 {
						F_wolfSSL_Free(m, v30)
						mBase = m.M
						v54 = m.ExcPending
						if v54 != 0 {
							return int32(0)
						} else {
							v55 = int32(0)
							if v50 < v55 {
								v108 = v55
								F_FreeDer(m, v9+int32(16))
								mBase = m.M
								v112 = m.ExcPending
								if v112 != 0 {
									return int32(0)
								} else {
									m.G0 = v9 + int32(176)
									return v108
								}
							} else {
								if v52 < int32(0) {
									v108 = v55
									F_FreeDer(m, v9+int32(16))
									mBase = m.M
									v112 = m.ExcPending
									if v112 != 0 {
										return int32(0)
									} else {
										m.G0 = v9 + int32(176)
										return v108
									}
								} else {
									v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
									v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = v61
									v63 = int32(16)
									v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
									if v64 <= int32(826901526) {
										if v64 == int32(0) {
											v81 = v63
										} else {
											if v64 != int32(826901010) {
												v81 = int32(-1)
											} else {
												v81 = int32(17)
											}
										}
									} else {
										if v64 == int32(826901527) {
											v81 = int32(18)
										} else {
											if v64 == int32(2025223203) {
												v81 = v63
											} else {
												if v64 != int32(2058777635) {
													v81 = int32(-1)
												} else {
													v81 = int32(28)
												}
											}
										}
									}
									if l1 == int32(0) {
									} else {
										v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										if v84 == int32(0) {
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v84
										}
									}
									v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
									v95 = F_d2i_evp_pkey(m, v81, v9+int32(20), v9+int32(32), v93, int32(1))
									mBase = m.M
									v96 = m.ExcPending
									if v96 != 0 {
										return int32(0)
									} else {
										if v95 == int32(0) {
											v108 = int32(0)
										} else {
											v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4)))
											if l1 == int32(0) {
												v108 = v100
											} else {
												if v100 == int32(0) {
													v108 = v100
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v100
													v108 = v100
												}
											}
										}
										F_FreeDer(m, v9+int32(16))
										mBase = m.M
										v112 = m.ExcPending
										if v112 != 0 {
											return int32(0)
										} else {
											m.G0 = v9 + int32(176)
											return v108
										}
									}
								}
							}
						}
					} else {
						v55 = int32(0)
						if v50 < v55 {
							v108 = v55
							F_FreeDer(m, v9+int32(16))
							mBase = m.M
							v112 = m.ExcPending
							if v112 != 0 {
								return int32(0)
							} else {
								m.G0 = v9 + int32(176)
								return v108
							}
						} else {
							if v52 < int32(0) {
								v108 = v55
								F_FreeDer(m, v9+int32(16))
								mBase = m.M
								v112 = m.ExcPending
								if v112 != 0 {
									return int32(0)
								} else {
									m.G0 = v9 + int32(176)
									return v108
								}
							} else {
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = v61
								v63 = int32(16)
								v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
								if v64 <= int32(826901526) {
									if v64 == int32(0) {
										v81 = v63
									} else {
										if v64 != int32(826901010) {
											v81 = int32(-1)
										} else {
											v81 = int32(17)
										}
									}
								} else {
									if v64 == int32(826901527) {
										v81 = int32(18)
									} else {
										if v64 == int32(2025223203) {
											v81 = v63
										} else {
											if v64 != int32(2058777635) {
												v81 = int32(-1)
											} else {
												v81 = int32(28)
											}
										}
									}
								}
								if l1 == int32(0) {
								} else {
									v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									if v84 == int32(0) {
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v84
									}
								}
								v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
								v95 = F_d2i_evp_pkey(m, v81, v9+int32(20), v9+int32(32), v93, int32(1))
								mBase = m.M
								v96 = m.ExcPending
								if v96 != 0 {
									return int32(0)
								} else {
									if v95 == int32(0) {
										v108 = int32(0)
									} else {
										v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4)))
										if l1 == int32(0) {
											v108 = v100
										} else {
											if v100 == int32(0) {
												v108 = v100
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v100
												v108 = v100
											}
										}
									}
									F_FreeDer(m, v9+int32(16))
									mBase = m.M
									v112 = m.ExcPending
									if v112 != 0 {
										return int32(0)
									} else {
										m.G0 = v9 + int32(176)
										return v108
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
func F_wolfSSL_PEM_read_RSAPrivateKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	v5 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(160)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v5
	if l0 == v5 {
		v105 = v5
		goto L1
	} else {
		goto L2
	}
L1:
	;
	F_FreeDer(m, v9+int32(4))
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L3
	} else {
		goto L43
	}
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(0)
	v23 = F_wolfssl_read_file(m, l0, v9+int32(12), v9+int32(8))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v23 != 0 {
		v105 = v5
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
	v31 = int32(0)
	base.MemoryFill(m, v9+int32(16), v31, int32(140))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = l3
	if l3 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v37 = int32(724)
	goto L8
L7:
	;
	v37 = v31
	goto L8
L8:
	;
	if l2 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v38 = l2
	goto L11
L10:
	;
	v38 = v37
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v38
	v46 = F_PemToDer(m, v28, v27, int32(1), v9+int32(4), int32(0), v9+int32(16), v9)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L3
	} else {
		goto L12
	}
L12:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
	if v28 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	F_wolfSSL_Free(m, v28)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L3
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v51 = int32(0)
	if v46 < v51 {
		v105 = v51
		goto L1
	} else {
		goto L17
	}
L16:
	;
	goto L15
L17:
	;
	if v48 < int32(0) {
		v105 = v51
		goto L1
	} else {
		goto L18
	}
L18:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	if l1 != 0 {
		goto L27
	} else {
		goto L28
	}
L19:
	;
	v105 = int32(0)
	goto L1
L20:
	;
	if v98 != 0 {
		v105 = v98
		goto L1
	} else {
		goto L42
	}
L21:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v95 != 0 {
		v98 = v94
		goto L20
	} else {
		goto L41
	}
L22:
	;
	if l1 == int32(0) {
		v98 = v90
		goto L20
	} else {
		goto L40
	}
L23:
	;
	F_wolfSSL_RSA_free(m, v85)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L3
	} else {
		goto L39
	}
L24:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v81 == v82 {
		goto L19
	} else {
		goto L38
	}
L25:
	;
	if l1 == int32(0) {
		v85 = v64
		goto L23
	} else {
		goto L37
	}
L26:
	;
	v74 = F_wolfSSL_RSA_LoadDer_ex(m, v59, v58, v57, int32(1))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L3
	} else {
		goto L35
	}
L27:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v59 != 0 {
		goto L26
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	v61 = int32(0)
	v64 = F_wolfSSL_RSA_new_ex(m, v61, int32(-2))
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L3
	} else {
		goto L31
	}
L30:
	;
	goto L29
L31:
	;
	if v64 == int32(0) {
		v90 = v61
		goto L22
	} else {
		goto L32
	}
L32:
	;
	v69 = F_wolfSSL_RSA_LoadDer_ex(m, v64, v58, v57, int32(1))
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L3
	} else {
		goto L33
	}
L33:
	;
	if v69 != int32(1) {
		goto L25
	} else {
		goto L34
	}
L34:
	;
	v90 = v64
	goto L22
L35:
	;
	if v74 != int32(1) {
		v81 = v59
		goto L24
	} else {
		goto L36
	}
L36:
	;
	v94 = v59
	goto L21
L37:
	;
	v81 = v64
	goto L24
L38:
	;
	v85 = v81
	goto L23
L39:
	;
	v90 = int32(0)
	goto L22
L40:
	;
	v94 = v90
	goto L21
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v94
	v98 = v94
	goto L20
L42:
	;
	goto L19
L43:
	;
	if l1 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	m.G0 = v9 + int32(160)
	return v105
L45:
	;
	if v105 == int32(0) {
		goto L44
	} else {
		goto L46
	}
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v105
	goto L44
}
func F_wolfSSL_PEM_read_RSA_PUBKEY(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	v5 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(160)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v5
	if l0 == v5 {
		v105 = v5
		goto L1
	} else {
		goto L2
	}
L1:
	;
	F_FreeDer(m, v9+int32(4))
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L3
	} else {
		goto L43
	}
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(0)
	v23 = F_wolfssl_read_file(m, l0, v9+int32(12), v9+int32(8))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v23 != 0 {
		v105 = v5
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
	v31 = int32(0)
	base.MemoryFill(m, v9+int32(16), v31, int32(140))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = l3
	if l3 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v37 = int32(724)
	goto L8
L7:
	;
	v37 = v31
	goto L8
L8:
	;
	if l2 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v38 = l2
	goto L11
L10:
	;
	v38 = v37
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v38
	v46 = F_PemToDer(m, v28, v27, int32(14), v9+int32(4), int32(0), v9+int32(16), v9)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L3
	} else {
		goto L12
	}
L12:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
	if v28 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	F_wolfSSL_Free(m, v28)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L3
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v51 = int32(0)
	if v46 < v51 {
		v105 = v51
		goto L1
	} else {
		goto L17
	}
L16:
	;
	goto L15
L17:
	;
	if v48 < int32(0) {
		v105 = v51
		goto L1
	} else {
		goto L18
	}
L18:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	if l1 != 0 {
		goto L27
	} else {
		goto L28
	}
L19:
	;
	v105 = int32(0)
	goto L1
L20:
	;
	if v98 != 0 {
		v105 = v98
		goto L1
	} else {
		goto L42
	}
L21:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v95 != 0 {
		v98 = v94
		goto L20
	} else {
		goto L41
	}
L22:
	;
	if l1 == int32(0) {
		v98 = v90
		goto L20
	} else {
		goto L40
	}
L23:
	;
	F_wolfSSL_RSA_free(m, v85)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L3
	} else {
		goto L39
	}
L24:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v81 == v82 {
		goto L19
	} else {
		goto L38
	}
L25:
	;
	if l1 == int32(0) {
		v85 = v64
		goto L23
	} else {
		goto L37
	}
L26:
	;
	v74 = F_wolfSSL_RSA_LoadDer_ex(m, v59, v58, v57, int32(2))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L3
	} else {
		goto L35
	}
L27:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v59 != 0 {
		goto L26
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	v61 = int32(0)
	v64 = F_wolfSSL_RSA_new_ex(m, v61, int32(-2))
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L3
	} else {
		goto L31
	}
L30:
	;
	goto L29
L31:
	;
	if v64 == int32(0) {
		v90 = v61
		goto L22
	} else {
		goto L32
	}
L32:
	;
	v69 = F_wolfSSL_RSA_LoadDer_ex(m, v64, v58, v57, int32(2))
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L3
	} else {
		goto L33
	}
L33:
	;
	if v69 != int32(1) {
		goto L25
	} else {
		goto L34
	}
L34:
	;
	v90 = v64
	goto L22
L35:
	;
	if v74 != int32(1) {
		v81 = v59
		goto L24
	} else {
		goto L36
	}
L36:
	;
	v94 = v59
	goto L21
L37:
	;
	v81 = v64
	goto L24
L38:
	;
	v85 = v81
	goto L23
L39:
	;
	v90 = int32(0)
	goto L22
L40:
	;
	v94 = v90
	goto L21
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v94
	v98 = v94
	goto L20
L42:
	;
	goto L19
L43:
	;
	if l1 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	m.G0 = v9 + int32(160)
	return v105
L45:
	;
	if v105 == int32(0) {
		goto L44
	} else {
		goto L46
	}
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v105
	goto L44
}
func F_wolfSSL_PEM_write_bio_ECPrivateKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v12
	if l0 == v12 {
		v46 = v12
		m.G0 = v10 + int32(16)
		return v46
	} else {
		if l1 == int32(0) {
			v46 = v12
			m.G0 = v10 + int32(16)
			return v46
		} else {
			v25 = F_wolfSSL_PEM_write_mem_ECPrivateKey(m, l1, l2, l3, l4, v10+int32(12), v10+int32(8))
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return int32(0)
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
				if v25 == int32(0) {
					v39 = v12
					if v29 == int32(0) {
						v46 = v39
						m.G0 = v10 + int32(16)
						return v46
					} else {
						F_wolfSSL_Free(m, v29)
						mBase = m.M
						v43 = m.ExcPending
						if v43 != 0 {
							return int32(0)
						} else {
							v46 = v39
							m.G0 = v10 + int32(16)
							return v46
						}
					}
				} else {
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
					v34 = F_wolfSSL_BIO_write(m, l0, v29, v33)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return int32(0)
					} else {
						if v34 == v33 {
							v39 = int32(1)
						} else {
							v39 = int32(0)
						}
						if v29 == int32(0) {
							v46 = v39
							m.G0 = v10 + int32(16)
							return v46
						} else {
							F_wolfSSL_Free(m, v29)
							mBase = m.M
							v43 = m.ExcPending
							if v43 != 0 {
								return int32(0)
							} else {
								v46 = v39
								m.G0 = v10 + int32(16)
								return v46
							}
						}
					}
				}
			}
		}
	}
}
