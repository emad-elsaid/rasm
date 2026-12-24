// SPDX-License-Identifier: GPL-3.0-or-later

#include "textflag.h"
#include "funcdata.h"
#include "go_asm.h"

DATA rasmAndroidMarker(SB)/8, $"android"
GLOBL rasmAndroidMarker(SB),RODATA,$8

// Called by the NativeActivity bootstrap before Go starts. Android supplies
// the driver thread's pthread stack and TLS, including Bionic's loader state.
TEXT rasmStartDriver(SB),NOSPLIT|NOFRAME,$0
	STP.W (R19, R30), -32(RSP)
	MOVD $1, R0
	MOVD $driverQueue__size, R1
	CALL vk_calloc(SB)
	CBZ R0, done
	MOVD R0, R19
	MOVD R0, R3
	ADD $16, RSP, R0
	MOVD ZR, R1
	MOVD $driver<>(SB), R2
	CALL vk_pthread_create(SB)
	CMPW $0, R0
	CSEL EQ, R19, ZR, R0
done:
	LDP.P 32(RSP), (R19, R30)
	RET

// argv starts one word after argc. Only the marked bootstrap provides the
// mailbox at offset 72 from argc. Standalone Go tests have no such mailbox.
TEXT ·driverMailbox(SB),NOSPLIT,$0-8
	MOVD ZR, R0
	MOVD runtime·argv(SB), R1
	CBZ R1, done
	MOVD 8(R1), R2
	MOVD $rasmAndroidMarker(SB), R3
	CMP R2, R3
	BNE done
	MOVD 64(R1), R0
done:
	MOVD R0, ret+0(FP)
	RET

TEXT ·openAddress(SB),NOSPLIT,$0-8
	MOVD $open<>(SB), R0
	MOVD R0, ret+0(FP)
	RET

TEXT ·symbolAddress(SB),NOSPLIT,$0-8
	MOVD $symbol<>(SB), R0
	MOVD R0, ret+0(FP)
	RET

TEXT ·closeAddress(SB),NOSPLIT,$0-8
	MOVD $close<>(SB), R0
	MOVD R0, ret+0(FP)
	RET

TEXT open<>(SB),NOSPLIT|NOFRAME,$0
	JMP vk_dlopen(SB)

TEXT symbol<>(SB),NOSPLIT|NOFRAME,$0
	JMP vk_dlsym(SB)

TEXT close<>(SB),NOSPLIT|NOFRAME,$0
	JMP vk_dlclose(SB)

// Exchange a single request using FUTEX_WAKE_PRIVATE and FUTEX_WAIT_PRIVATE.
// Both sides recheck pending after interruptions and spurious wakes.
#define FUTEX(addr, op, val) \
	MOVD addr, R0; \
	MOVD $op, R1; \
	MOVD $val, R2; \
	MOVD ZR, R3; \
	MOVD $98, R8; \
	SVC

TEXT ·invokeNative(SB),NOSPLIT,$0-8
	NO_LOCAL_POINTERS
	CALL runtime·entersyscall(SB)
	MOVD q+0(FP), R9
	MOVD $1, R10
	STLRW R10, (R9)
	FUTEX(R9, 129, 1)
wait:
	LDARW (R9), R10
	CBZW R10, done
	FUTEX(R9, 128, 1)
	JMP wait
done:
	CALL runtime·exitsyscall(SB)
	RET

TEXT driver<>(SB),NOSPLIT|NOFRAME,$0
	MOVD R0, R20
next:
	LDARW (R20), R9
	CBNZW R9, run
	FUTEX(R20, 128, 0)
	JMP next
run:
	ADD $driverQueue_words, R20, R0
	CALL invoke<>(SB)
	STLRW ZR, (R20)
	FUTEX(R20, 129, 1)
	JMP next

// The Vulkan table contains only integer and pointer arguments. AAPCS64
// passes the first eight in registers, then two stack slots for barriers.
TEXT invoke<>(SB),NOSPLIT|NOFRAME,$0
	STP.W (R19, R30), -16(RSP)
	MOVD R0, R19
	LDP 72(R19), (R9, R10)
	STP.W (R9, R10), -16(RSP)
	MOVD (R19), R8
	LDP 8(R19), (R0, R1)
	LDP 24(R19), (R2, R3)
	LDP 40(R19), (R4, R5)
	LDP 56(R19), (R6, R7)
	CALL (R8)
	MOVD R0, (R19)
	ADD $16, RSP
	LDP.P 16(RSP), (R19, R30)
	RET
