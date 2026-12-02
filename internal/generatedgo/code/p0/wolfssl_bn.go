package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_BN_div(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	v6 = int32(0)
	if l0 != 0 {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v8 != 0 {
			v39 = l0
			v40 = v8
			if l1 == int32(0) {
				v62 = v6
			} else {
				if l2 == int32(0) {
					v62 = v6
				} else {
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					if v45 == int32(0) {
						v62 = v6
					} else {
						if l3 == int32(0) {
							v62 = v6
						} else {
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
							if v50 == int32(0) {
								v62 = v6
							} else {
								v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
								if v53 == int32(0) {
									v62 = v6
								} else {
									v56 = F_sp_div_2(m, v50, v53, v40, v45)
									mBase = m.M
									v62 = base.B2i32(v56 == int32(0))
								}
							}
						}
					}
				}
			}
			if l0 != v39 {
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
				F_wolfSSL_Free(m, v39)
				mBase = m.M
				v66 = m.ExcPending
				if v66 != 0 {
					return int32(0)
				} else {
					return v62
				}
			} else {
				return v62
			}
		} else {
			v12 = F_wolfSSL_Malloc(m, int32(2068))
			mBase = m.M
			v15 = m.ExcPending
			if v15 != 0 {
				return int32(0)
			} else {
				if v12 == int32(0) {
					return int32(0)
				} else {
					v20 = int32(0)
					base.MemoryFill(m, v12, v20, int32(2068))
					v24 = v12 + int32(8)
					if v24 == v20 {
					} else {
						v28 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v28)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4))) = v28
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 1))) = uint8(v28)
						v34 = int32(513)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2, 2))) = uint16(v34)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v24
					v39 = v12
					v40 = v24
					if l1 == int32(0) {
						v62 = v6
					} else {
						if l2 == int32(0) {
							v62 = v6
						} else {
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							if v45 == int32(0) {
								v62 = v6
							} else {
								if l3 == int32(0) {
									v62 = v6
								} else {
									v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
									if v50 == int32(0) {
										v62 = v6
									} else {
										v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
										if v53 == int32(0) {
											v62 = v6
										} else {
											v56 = F_sp_div_2(m, v50, v53, v40, v45)
											mBase = m.M
											v62 = base.B2i32(v56 == int32(0))
										}
									}
								}
							}
						}
					}
					if l0 != v39 {
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
						F_wolfSSL_Free(m, v39)
						mBase = m.M
						v66 = m.ExcPending
						if v66 != 0 {
							return int32(0)
						} else {
							return v62
						}
					} else {
						return v62
					}
				}
			}
		}
	} else {
		v12 = F_wolfSSL_Malloc(m, int32(2068))
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			if v12 == int32(0) {
				return int32(0)
			} else {
				v20 = int32(0)
				base.MemoryFill(m, v12, v20, int32(2068))
				v24 = v12 + int32(8)
				if v24 == v20 {
				} else {
					v28 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v28)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4))) = v28
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 1))) = uint8(v28)
					v34 = int32(513)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2, 2))) = uint16(v34)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v24
				v39 = v12
				v40 = v24
				if l1 == int32(0) {
					v62 = v6
				} else {
					if l2 == int32(0) {
						v62 = v6
					} else {
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						if v45 == int32(0) {
							v62 = v6
						} else {
							if l3 == int32(0) {
								v62 = v6
							} else {
								v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
								if v50 == int32(0) {
									v62 = v6
								} else {
									v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
									if v53 == int32(0) {
										v62 = v6
									} else {
										v56 = F_sp_div_2(m, v50, v53, v40, v45)
										mBase = m.M
										v62 = base.B2i32(v56 == int32(0))
									}
								}
							}
						}
					}
				}
				if l0 != v39 {
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
					F_wolfSSL_Free(m, v39)
					mBase = m.M
					v66 = m.ExcPending
					if v66 != 0 {
						return int32(0)
					} else {
						return v62
					}
				} else {
					return v62
				}
			}
		}
	}
}
func F_wolfSSL_BN_is_bit_set(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	v3 = int32(0)
	if l0 == v3 {
		return int32(0)
	} else {
		if l1 < int32(0) {
			v31 = v3
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v10 == int32(0) {
				v31 = v3
			} else {
				v13 = int32(0)
				if v10 == v13 {
					v28 = v13
				} else {
					v18 = int32(base.Ui32(l1) >> (uint(int32(5)) % 32))
					v19 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 2))))
					if base.Ui32(v19) <= base.Ui32(v18) {
						v28 = v13
					} else {
						v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+v18<<(uint(int32(2))%32))), 8, 4)))
						v28 = int32(base.Ui32(v24)>>(uint(l1)%32)) & int32(1)
					}
				}
				v31 = v28
			}
		}
		return v31
	}
}
func F_wolfSSL_BN_is_one(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	v2 = int32(0)
	if l0 == v2 {
		v40 = v2
	} else {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v5 == int32(0) {
			v40 = v2
		} else {
			v8 = int32(1)
			v10 = int32(-1)
			if v5 == int32(0) {
				v33 = v10
				v36 = v33
			} else {
				v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 1))))
				if v13 == int32(1) {
					v33 = v10
					v36 = v33
				} else {
					v16 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 2))))
					if base.Ui32(int32(1)) < base.Ui32(v16) {
						v36 = int32(1)
					} else {
						if v16 == int32(0) {
							v36 = int32(-1)
						} else {
							v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 4)))
							if base.Ui32(v8) < base.Ui32(v26) {
								v33 = int32(1)
							} else {
								if base.Ui32(v26) < base.Ui32(v8) {
									v31 = int32(-1)
								} else {
									v31 = int32(0)
								}
								v33 = v31
							}
							v36 = v33
						}
					}
				}
			}
			v40 = base.B2i32(v36 == int32(0))
		}
	}
	return v40
}
func F_wolfSSL_BN_mod_inverse(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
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
	if l1 == int32(0) {
		return int32(0)
	} else {
		if l2 == int32(0) {
			return int32(0)
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			if v10 == int32(0) {
				return int32(0)
			} else {
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
				if v13 == int32(0) {
					return int32(0)
				} else {
					if l0 != 0 {
						v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if v16 == int32(0) {
							return int32(0)
						} else {
							v20 = F_sp_invmod(m, v10, v13, v16)
							mBase = m.M
							if v20 != 0 {
								v21 = int32(0)
							} else {
								v21 = l0
							}
							return v21
						}
					} else {
						v24 = F_wolfSSL_Malloc(m, int32(2068))
						mBase = m.M
						v27 = m.ExcPending
						if v27 != 0 {
							return int32(0)
						} else {
							if v24 == int32(0) {
								return int32(0)
							} else {
								v30 = int32(0)
								base.MemoryFill(m, v24, v30, int32(2068))
								v34 = v24 + int32(8)
								if v34 == v30 {
								} else {
									v38 = int32(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 2))) = uint16(v38)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4))) = v38
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 1))) = uint8(v38)
									v44 = int32(513)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 2, 2))) = uint16(v44)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4))) = v34
								v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
								v51 = F_sp_invmod(m, v49, v50, v34)
								mBase = m.M
								if v51 == int32(0) {
									return v24
								} else {
									v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
									F_wolfSSL_Free(m, v24)
									mBase = m.M
									v57 = m.ExcPending
									if v57 != 0 {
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
		}
	}
}
func F_wolfSSL_BN_mod_mul(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v51 int32
	_ = v51
	v6 = int32(0)
	if l0 == v6 {
		v51 = v6
	} else {
		if l1 == int32(0) {
			v51 = v6
		} else {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v11 == int32(0) {
				v51 = v6
			} else {
				if l2 == int32(0) {
					v51 = v6
				} else {
					v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					if v16 == int32(0) {
						v51 = v6
					} else {
						if l3 == int32(0) {
							v51 = v6
						} else {
							v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
							if v21 == int32(0) {
								v51 = v6
							} else {
								v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
								if v24 == int32(0) {
									v51 = v6
								} else {
									v28 = int32(-98)
									if v16 == int32(0) {
										v44 = v28
									} else {
										if v21 == int32(0) {
											v44 = v28
										} else {
											if v24 == int32(0) {
												v44 = v28
											} else {
												if v11 == int32(0) {
													v44 = v28
												} else {
													if v24 != v11 {
														v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2, 2))))
														v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 2))))
														v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 2))))
														if base.Ui32(v38) < base.Ui32(v39+v40) {
															v44 = v28
														} else {
															v43 = F__sp_mulmod(m, v16, v21, v24, v11)
															mBase = m.M
															v44 = v43
														}
													} else {
														v43 = F__sp_mulmod(m, v16, v21, v24, v11)
														mBase = m.M
														v44 = v43
													}
												}
											}
										}
									}
									v51 = base.B2i32(v44 == int32(0))
								}
							}
						}
					}
				}
			}
		}
	}
	return v51
}
func F_wolfSSL_BN_one(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	v2 = int32(0)
	if l0 == v2 {
		v23 = v2
	} else {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v5 == int32(0) {
			v23 = v2
		} else {
			if v5 == int32(0) {
				v19 = int32(-98)
			} else {
				v12 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 1))) = uint8(v12)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 4))) = int32(1)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 2))) = uint16(int32(1))
				v19 = v12
			}
			v23 = base.B2i32(v19 == int32(0))
		}
	}
	return v23
}
func F_wolfSSL_BN_rshift(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	v4 = int32(0)
	if l0 == v4 {
		v23 = v4
	} else {
		if l1 == int32(0) {
			v23 = v4
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v9 == int32(0) {
				v23 = v4
			} else {
				if l2 < int32(0) {
					v23 = v4
				} else {
					v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					if v14 == int32(0) {
						v23 = v4
					} else {
						v17 = int32(0)
						v18 = F_sp_div_2d(m, v14, l2, v9, v17)
						mBase = m.M
						v23 = base.B2i32(v18 == v17)
					}
				}
			}
		}
	}
	return v23
}
func F_wolfSSL_BN_sub(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	v4 = int32(0)
	if l0 == v4 {
		v26 = v4
	} else {
		if l1 == int32(0) {
			v26 = v4
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v9 == int32(0) {
				v26 = v4
			} else {
				if l2 == int32(0) {
					v26 = v4
				} else {
					v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					if v14 == int32(0) {
						v26 = v4
					} else {
						v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
						if v17 == int32(0) {
							v26 = v4
						} else {
							v20 = F_sp_sub(m, v14, v17, v9)
							mBase = m.M
							v26 = base.B2i32(v20 == int32(0))
						}
					}
				}
			}
		}
	}
	return v26
}
func F_wolfSSL_BN_zero(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	if l0 == int32(0) {
	} else {
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v4 == int32(0) {
		} else {
			if v4 != 0 {
				v7 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 2))) = uint16(v7)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 8, 4))) = v7
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 1))) = uint8(v7)
			} else {
			}
		}
	}
	return
}
