// SPDX-License-Identifier: GPL-3.0-or-later

#include "textflag.h"
#include "go_asm.h"

// JNI names and signatures occupy consecutive 64-byte NUL-padded slots.
DATA methods<>+0(SB)/64, $"findViewById\x00"
DATA methods<>+64(SB)/64, $"(I)Landroid/view/View;\x00"
DATA methods<>+128(SB)/64, $"getChildAt\x00"
DATA methods<>+192(SB)/64, $"(I)Landroid/view/View;\x00"
DATA methods<>+256(SB)/64, $"setFocusableInTouchMode\x00"
DATA methods<>+320(SB)/64, $"(Z)V\x00"
DATA methods<>+384(SB)/64, $"requestFocus\x00"
DATA methods<>+448(SB)/64, $"()Z\x00"
DATA methods<>+512(SB)/64, $"getRootWindowInsets\x00"
DATA methods<>+576(SB)/64, $"()Landroid/view/WindowInsets;\x00"
DATA methods<>+640(SB)/64, $"getSystemWindowInsetLeft\x00"
DATA methods<>+704(SB)/64, $"()I\x00"
DATA methods<>+768(SB)/64, $"getSystemWindowInsetTop\x00"
DATA methods<>+832(SB)/64, $"()I\x00"
DATA methods<>+896(SB)/64, $"getSystemWindowInsetRight\x00"
DATA methods<>+960(SB)/64, $"()I\x00"
DATA methods<>+1024(SB)/64, $"getSystemWindowInsetBottom\x00"
DATA methods<>+1088(SB)/64, $"()I\x00"
DATA methods<>+1152(SB)/64, $"android/widget/EditText\x00"
DATA methods<>+1216(SB)/64, $"input_method\x00"
DATA methods<>+1280(SB)/64, $"<init>\x00"
DATA methods<>+1344(SB)/64, $"(Landroid/content/Context;)V\x00"
DATA methods<>+1408(SB)/64, $"addView\x00"
DATA methods<>+1472(SB)/64, $"(Landroid/view/View;II)V\x00"
DATA methods<>+1536(SB)/64, $"getSystemService\x00"
DATA methods<>+1600(SB)/64, $"(Ljava/lang/String;)Ljava/lang/Object;\x00"
DATA methods<>+1664(SB)/64, $"showSoftInput\x00"
DATA methods<>+1728(SB)/64, $"(Landroid/view/View;I)Z\x00"
DATA methods<>+1792(SB)/64, $"getText\x00"
DATA methods<>+1856(SB)/64, $"()Landroid/text/Editable;\x00"
DATA methods<>+1920(SB)/64, $"toString\x00"
DATA methods<>+1984(SB)/64, $"()Ljava/lang/String;\x00"
DATA methods<>+2048(SB)/64, $"removeView\x00"
DATA methods<>+2112(SB)/64, $"(Landroid/view/View;)V\x00"
DATA methods<>+2176(SB)/64, $"setAlpha\x00"
DATA methods<>+2240(SB)/64, $"(F)V\x00"
DATA methods<>+2304(SB)/64, $"setInputType\x00"
DATA methods<>+2368(SB)/64, $"(I)V\x00"
DATA methods<>+2432(SB)/64, $"clipboard\x00"
DATA methods<>+2560(SB)/64, $"setText\x00"
DATA methods<>+2624(SB)/64, $"(Ljava/lang/CharSequence;)V\x00"
DATA methods<>+2688(SB)/64, $"getPrimaryClip\x00"
DATA methods<>+2752(SB)/64, $"()Landroid/content/ClipData;\x00"
DATA methods<>+2816(SB)/64, $"getItemAt\x00"
DATA methods<>+2880(SB)/64, $"(I)Landroid/content/ClipData$Item;\x00"
DATA methods<>+2944(SB)/64, $"getText\x00"
DATA methods<>+3008(SB)/64, $"()Ljava/lang/CharSequence;\x00"
GLOBL methods<>(SB),RODATA,$3072

TEXT ·jniTable(SB),NOSPLIT|NOFRAME,$0-16
	MOVD $methods<>(SB), R0
	MOVD R0, ret_base+0(FP)
	MOVD $3072, R0
	MOVD R0, ret_len+8(FP)
	RET

// The key is initialized once before Go starts; its value lives on the UI thread.
GLOBL looperKey<>(SB),NOPTR,$4

TEXT activity(SB),NOSPLIT|NOFRAME,$0
	STP.W (R25, R30), -32(RSP)
	MOVD R0, 16(RSP)
	MOVD $runtime·islibrary(SB), R1
	MOVBU (R1), R1
	CBZ R1, create
	MOVWU looperKey<>(SB), R0
	CALL android_getspecific(SB)
	CBZ R0, done
	MOVD R0, R25
	JMP bind
create:
	MOVD $looperKey<>(SB), R0
	MOVD ZR, R1
	CALL android_key_create(SB)
	CBNZW R0, done
	MOVD $1, R0
	MOVD $Activity__size, R1
	CALL android_calloc(SB)
	CBZ R0, done
	MOVD R0, R25
	MOVD R0, R1
	MOVWU looperKey<>(SB), R0
	CALL android_setspecific(SB)
	CBNZW R0, done
bind:
	MOVD 16(RSP), R0
	MOVD R25, 56(R0)
	ADD $(Activity_looper+looperState_Queue), R25, R1
	MOVD ZR, (R1)
	ADD $(Activity_looper+looperState_Owner), R25, R1
	MOVD R0, (R1)
	MOVD (R0), R1
	MOVD $resume<>(SB), R2
	MOVD R2, 8(R1)
	MOVD $pause<>(SB), R2
	MOVD R2, 24(R1)
	MOVD $surface<>(SB), R2
	MOVD R2, 56(R1)
	MOVD $resize<>(SB), R2
	MOVD R2, 64(R1)
	MOVD R2, 72(R1)
	MOVD $destroy<>(SB), R2
	MOVD R2, 40(R1)
	MOVD $lost<>(SB), R2
	MOVD R2, 80(R1)
	MOVD $attach<>(SB), R2
	MOVD R2, 88(R1)
	MOVD $detach<>(SB), R2
	MOVD R2, 96(R1)
	MOVD $content<>(SB), R2
	MOVD R2, 104(R1)
	MOVD $density<>(SB), R2
	MOVD R2, 112(R1)

	MOVD $runtime·islibrary(SB), R1
	MOVBU (R1), R2
	CBNZ R2, done
	MOVD 32(R0), R1
	ADD $Activity_path, R25, R2
	MOVD $4095, R4
copy:
	MOVBU.P 1(R1), R3
	MOVB.P R3, 1(R2)
	CBZ R3, start
	SUB $1, R4
	CBNZ R4, copy
start:
	STP.W (R29, R30), -16(RSP)
	ADD $Activity_events, R25, R0
	MOVD $0x80800, R1
	CALL android_pipe2(SB)
	CBNZW R0, failed
	MOVD ZR, R0
	MOVD $0x80000, R1
	CALL android_eventfd(SB)
	TBNZ $31, R0, failed
	ADD $Activity_wake, R25, R1
	MOVW R0, (R1)
	CALL android_ALooper_forThread(SB)
	ADD $Activity_wake, R25, R1
	MOVW (R1), R1
	MOVD $-1, R2
	MOVD $1, R3
	MOVD $present<>(SB), R4
	MOVD R25, R5
	CALL android_ALooper_addFd(SB)
	TBNZ $31, R0, failed
	LDP.P 16(RSP), (R29, R30)
	MOVD $1, R2
	MOVD $runtime·islibrary(SB), R1
	MOVB R2, (R1)
	STP.W (R29, R30), -32(RSP)
	ADD $16, RSP, R0 // pthread_create only needs the output slot during the call.
	MOVD ZR, R1
	MOVD $boot<>(SB), R2
	MOVD R25, R3
	CALL android_pthread_create(SB)
	LDP.P 32(RSP), (R29, R30)
	CBZW R0, done
	MOVD $runtime·islibrary(SB), R1
	MOVB ZR, (R1)
done:
	LDP.P 32(RSP), (R25, R30)
	RET
failed:
	LDP.P 16(RSP), (R29, R30)
	JMP done
	CALL probeSlot(SB)

TEXT ·bootActivity(SB),NOSPLIT,$0-8
	MOVD ZR, R0
	MOVD runtime·argv(SB), R1
	CBZ R1, missing
	MOVD 8(R1), R2
	MOVD $rasmAndroidMarker(SB), R3
	CMP R2, R3
	BNE missing
	MOVD (R1), R0
missing:
	MOVD R0, ret+0(FP)
	RET

TEXT boot<>(SB),NOSPLIT|NOFRAME,$0
	SUB $80, RSP
	MOVD R0, R25
	// Keep the process driver mailbox beyond the terminating auxv pair.
	CALL rasmStartDriver(SB)
	MOVD R0, 72(RSP)
	MOVD $6, R0
	CALL android_getauxval(SB)
	MOVD $2, R1
	STP (R1, R25), (RSP)
	MOVD $rasmAndroidMarker(SB), R1
	STP (R1, ZR), 16(RSP)
	MOVD ZR, 32(RSP)
	MOVD $6, R1
	STP (R1, R0), 40(RSP)
	STP (ZR, ZR), 56(RSP)
	JMP _rt0_arm64_android(SB)

#define CHECK_OWNER \
	ADD $(Activity_looper+looperState_Owner), R25, R9; \
	MOVD (R9), R9; \
	CMP R0, R9; \
	BEQ 2(PC); \
	RET

// Atomic pipe records: event kind and up to three 64-bit arguments.
TEXT send<>(SB),NOSPLIT|NOFRAME,$0
	STP.W (R29, R30), -48(RSP)
	STP (R0, R1), 16(RSP)
	STP (R2, R3), 32(RSP)
	ADD $Activity_events, R25, R1
	MOVW 4(R1), R0
	ADD $16, RSP, R1
	MOVD $32, R2
	CALL android_write(SB)
	CMP $32, R0
	BEQ sent
	MOVD 16(RSP), R0
	CMP $14, R0
	BNE overflow
	ADD $Activity_editorBusy, R25, R1
	STLRW ZR, (R1)
overflow:
	ADD $Activity_overflow, R25, R1
	MOVD $1, R2
	STLRW R2, (R1)
sent:
	LDP.P 48(RSP), (R29, R30)
	RET

#define CALLBACK(source, target) \
	STP.W (R25, R30), -16(RSP); \
	MOVD source, R25; \
	CALL target<>(SB); \
	LDP.P 16(RSP), (R25, R30); \
	RET

TEXT resume<>(SB),NOSPLIT|NOFRAME,$0
	CALLBACK(56(R0), resumeImpl)

TEXT resumeImpl<>(SB),NOSPLIT|NOFRAME,$0
	CHECK_OWNER
	STP.W (R29, R30), -16(RSP)
	CALL density<>(SB)
	LDP.P 16(RSP), (R29, R30)
	MOVD $1, R0
	ADD $Activity_resumed, R25, R1
	STLRW R0, (R1)
	JMP send<>(SB)

TEXT pause<>(SB),NOSPLIT|NOFRAME,$0
	CALLBACK(56(R0), pauseImpl)

TEXT pauseImpl<>(SB),NOSPLIT|NOFRAME,$0
	CHECK_OWNER
	ADD $Activity_resumed, R25, R1
	STLRW ZR, (R1)
	MOVD $2, R0
	JMP send<>(SB)

TEXT destroy<>(SB),NOSPLIT|NOFRAME,$0
	CALLBACK(56(R0), destroyImpl)

TEXT destroyImpl<>(SB),NOSPLIT|NOFRAME,$0
	CHECK_OWNER
	STP.W (R0, R30), -16(RSP)
	CALL revoke<>(SB)
	MOVD (RSP), R0
	MOVD $2, R2
	CALL editor<>(SB)
	LDP.P 16(RSP), (R0, R30)
	ADD $(Activity_looper+looperState_Owner), R25, R1
	MOVD ZR, (R1)
	ADD $(Activity_looper+looperState_Queue), R25, R1
	MOVD ZR, (R1)
	ADD $(Activity_looper+looperState_Window), R25, R1
	MOVD ZR, (R1)
	ADD $Activity_extent, R25, R1
	STLR ZR, (R1)
	ADD $Activity_resumed, R25, R1
	STLRW ZR, (R1)
	MOVD $4, R0
	JMP send<>(SB)

TEXT content<>(SB),NOSPLIT|NOFRAME,$0
	CALLBACK(56(R0), contentImpl)

TEXT contentImpl<>(SB),NOSPLIT|NOFRAME,$0
	CHECK_OWNER
	STP.W (R1, R30), -16(RSP)
	CALL view<>(SB)
	LDP.P 16(RSP), (R1, R30)
	LDP (R1), (R2, R3)
	MOVD $8, R0
	JMP send<>(SB)

TEXT density<>(SB),NOSPLIT|NOFRAME,$0
	CALLBACK(56(R0), densityImpl)

TEXT densityImpl<>(SB),NOSPLIT|NOFRAME,$0
	CHECK_OWNER
	STP.W (R19, R30), -32(RSP)
	MOVD 64(R0), R19
	CALL android_AConfiguration_new(SB)
	CBZ R0, nodensity
	MOVD R0, 16(RSP)
	MOVD R19, R1
	CALL android_AConfiguration_fromAssetManager(SB)
	MOVD 16(RSP), R0
	CALL android_AConfiguration_getDensity(SB)
	MOVWU R0, R19
	MOVD 16(RSP), R0
	CALL android_AConfiguration_delete(SB)
	MOVD R19, R1
	MOVD $12, R0
	CALL send<>(SB)
nodensity:
	LDP.P 32(RSP), (R19, R30)
	RET

TEXT surface<>(SB),NOSPLIT|NOFRAME,$0
	CALLBACK(56(R0), surfaceImpl)

TEXT surfaceImpl<>(SB),NOSPLIT|NOFRAME,$0
	CHECK_OWNER
	STP.W (R1, R30), -16(RSP)
	CALL view<>(SB)
	MOVD (RSP), R1
	ADD $(Activity_looper+looperState_Window), R25, R2
	MOVD R1, (R2)
	MOVD R1, R0
	MOVD ZR, R1
	MOVD ZR, R2
	MOVD $1, R3
	CALL android_ANativeWindow_setBuffersGeometry(SB)
	LDP.P 16(RSP), (R1, R30)
	ADD $Activity_surface, R25, R2
	STLR R1, (R2)
	MOVD $3, R0
	JMP dimensions<>(SB)

TEXT resize<>(SB),NOSPLIT|NOFRAME,$0
	CALLBACK(56(R0), resizeImpl)

TEXT resizeImpl<>(SB),NOSPLIT|NOFRAME,$0
	CHECK_OWNER
	MOVD $7, R0
	JMP dimensions<>(SB)

TEXT dimensions<>(SB),NOSPLIT|NOFRAME,$0
	STP.W (R1, R30), -32(RSP)
	MOVD R0, 24(RSP)
	MOVD R1, R0
	CALL android_ANativeWindow_getWidth(SB)
	CMPW $0, R0
	BLE invalid
	MOVW R0, 16(RSP)
	MOVD (RSP), R0
	CALL android_ANativeWindow_getHeight(SB)
	CMPW $0, R0
	BLE invalid
	MOVWU 16(RSP), R1
	ORR R0<<32, R1, R1
	ADD $Activity_extent, R25, R2
	STLR R1, (R2)
	MOVD 24(RSP), R0
	CALL send<>(SB)
invalid:
	LDP.P 32(RSP), (R1, R30)
	RET

TEXT lost<>(SB),NOSPLIT|NOFRAME,$0
	CALLBACK(56(R0), lostImpl)

TEXT lostImpl<>(SB),NOSPLIT|NOFRAME,$0
	CHECK_OWNER
	STP.W (R29, R30), -16(RSP)
	CALL revoke<>(SB)
	LDP.P 16(RSP), (R29, R30)
	ADD $(Activity_looper+looperState_Window), R25, R1
	MOVD ZR, (R1)
	ADD $Activity_extent, R25, R1
	STLR ZR, (R1)
	MOVD $5, R0
	JMP send<>(SB)

// Revoke the window before returning from onNativeWindowDestroyed. If the
// renderer owns it, wait for that final submission with FUTEX_WAIT_PRIVATE.
TEXT revoke<>(SB),NOSPLIT|NOFRAME,$0
	ADD $Activity_surface, R25, R9
retry:
	LDAXR (R9), R10
	CMP $1, R10
	BEQ borrowed
	STLXR ZR, (R9), R11
	CBNZW R11, retry
	JMP done
borrowed:
	MOVD $2, R10
	STLXR R10, (R9), R11
	CBNZW R11, retry
wait:
	LDAR (R9), R10
	CBZ R10, done
	MOVD R9, R0
	MOVD $128, R1
	MOVD $2, R2
	MOVD ZR, R3
	MOVD $98, R8
	SVC
	JMP wait
done:
	// Never lock a replacement window for a pending readback frame.
	ADD $Activity_ready, R25, R9
	STLR ZR, (R9)
	RET

TEXT ·wakeSurface(SB),NOSPLIT,$0-8
	MOVD a+0(FP), R0
	ADD $Activity_surface, R0
	MOVD $129, R1
	MOVD $1, R2
	MOVD $98, R8
	SVC
	RET

// Only the Activity looper locks and posts CPU buffers.
TEXT present<>(SB),NOSPLIT|NOFRAME,$0
	CALLBACK(R2, presentImpl)

TEXT presentImpl<>(SB),NOSPLIT|NOFRAME,$0
	STP.W (R29, R30), -128(RSP)
	STP (R19, R20), 16(RSP)
	STP (R21, R22), 32(RSP)
	STP (R23, R24), 48(RSP)
	ADD $64, RSP, R1
	MOVD $8, R2
	CALL android_read(SB)
	ADD $Activity_clipCommand, R25, R1
	LDARW (R1), R2
	CBZ R2, noClip
	CALL clipboard<>(SB)
noClip:
	ADD $(Activity_looper+looperState_Owner), R25, R1
	MOVD (R1), R0
	CBZ R0, drop
	ADD $Activity_keyboard, R25, R1
command:
	LDAXRW (R1), R2
	CBZ R2, picture
	STLXRW ZR, (R1), R3
	CBNZW R3, command
	CALL editor<>(SB)
picture:
	ADD $Activity_ready, R25, R1
	LDAR (R1), R2
	CBZ R2, done
	ADD $(Activity_looper+looperState_Window), R25, R1
	MOVD (R1), R19
	CBZ R19, drop
	MOVD R19, R0
	ADD $64, RSP, R1
	MOVD ZR, R2
	CALL android_ANativeWindow_lock(SB)
	CBNZW R0, drop
	ADD $Activity_ready, R25, R1
	LDAR (R1), R2
	MOVD 64(RSP), R3
	CMP R2, R3
	BNE unlock
	MOVWU 76(RSP), R1
	CMP $1, R1
	BNE unlock
	ADD $Activity_pixels, R25, R1
	MOVD (R1), R20
	MOVD 80(RSP), R21
	MOVWU 64(RSP), R22
	MOVWU 68(RSP), R23
	MOVWU 72(RSP), R24
row:
	MOVD R21, R0
	MOVD R20, R1
	LSL $2, R22, R2
	CALL android_memcpy(SB)
	ADD R22<<2, R20, R20
	ADD R24<<2, R21, R21
	SUB $1, R23
	CBNZ R23, row
	MOVD R19, R0
	CALL android_ANativeWindow_unlockAndPost(SB)
	CBNZW R0, drop
	MOVD $6, R0
	JMP finish
unlock:
	MOVD R19, R0
	CALL android_ANativeWindow_unlockAndPost(SB)
drop:
	MOVD $11, R0
finish:
	ADD $Activity_ready, R25, R1
	STLR ZR, (R1)
	CALL send<>(SB)
done:
	LDP 48(RSP), (R23, R24)
	LDP 32(RSP), (R21, R22)
	LDP 16(RSP), (R19, R20)
	LDP.P 128(RSP), (R29, R30)
	MOVD $1, R0
	RET

TEXT attach<>(SB),NOSPLIT|NOFRAME,$0
	CALLBACK(56(R0), attachImpl)

TEXT attachImpl<>(SB),NOSPLIT|NOFRAME,$0
	CHECK_OWNER
	ADD $(Activity_looper+looperState_Queue), R25, R2
	MOVD R1, (R2)
	STP.W (R1, R30), -16(RSP)
	CALL android_ALooper_forThread(SB)
	MOVD R0, R1
	LDP.P 16(RSP), (R0, R30)
	MOVD $-1, R2
	MOVD $input<>(SB), R3
	MOVD R0, R4
	JMP android_AInputQueue_attachLooper(SB)

TEXT detach<>(SB),NOSPLIT|NOFRAME,$0
	CALLBACK(56(R0), detachImpl)

TEXT detachImpl<>(SB),NOSPLIT|NOFRAME,$0
	ADD $(Activity_looper+looperState_Queue), R25, R2
	MOVD (R2), R3
	CMP R1, R3
	BNE detach
	MOVD ZR, (R2)
detach:
	MOVD R1, R0
	JMP android_AInputQueue_detachLooper(SB)

TEXT input<>(SB),NOSPLIT|NOFRAME,$0
	STP.W (R25, R30), -32(RSP)
	MOVD R2, 16(RSP)
	MOVWU looperKey<>(SB), R0
	CALL android_getspecific(SB)
	CBZ R0, stale
	MOVD R0, R25
	MOVD 16(RSP), R2
	CALL inputImpl<>(SB)
stale:
	LDP.P 32(RSP), (R25, R30)
	RET

TEXT inputImpl<>(SB),NOSPLIT|NOFRAME,$0
	ADD $(Activity_looper+looperState_Queue), R25, R1
	MOVD (R1), R1
	CMP R1, R2
	BEQ current
	MOVD ZR, R0
	RET
current:
	STP.W (R2, R30), -32(RSP)
next:
	MOVD (RSP), R0
	ADD $16, RSP, R1
	CALL android_AInputQueue_getEvent(SB)
	TBNZ $31, R0, empty
	MOVD 16(RSP), R0
	CALL android_AInputEvent_getType(SB)
	CMPW $2, R0
	BNE key
	MOVD 16(RSP), R0
	CALL motion<>(SB)
	MOVD $1, R2
	JMP finishEvent
key:
	MOVD 16(RSP), R0
	CALL android_AKeyEvent_getKeyCode(SB)
	MOVD ZR, R2
	CMPW $4, R0
	BEQ finishEvent
	MOVW R0, 24(RSP)
	MOVD 16(RSP), R0
	CALL android_AKeyEvent_getAction(SB)
	MOVW R0, 28(RSP)
	MOVD 16(RSP), R0
	CALL android_AKeyEvent_getMetaState(SB)
	MOVWU R0, R2
	MOVD 24(RSP), R1
	MOVD $10, R0
	CALL send<>(SB)
	MOVD $1, R2
finishEvent:
	MOVD (RSP), R0
	MOVD 16(RSP), R1
	CALL android_AInputQueue_finishEvent(SB)
	JMP next
empty:
	LDP.P 32(RSP), (R2, R30)
	MOVD $1, R0
	RET

// MOVE carries all contacts; pointer transitions carry the indexed contact.
TEXT motion<>(SB),NOSPLIT|NOFRAME,$0
	STP.W (R19, R30), -80(RSP)
	STP (R20, R21), 16(RSP)
	STP (R22, R23), 32(RSP)
	MOVD R0, R19
	CALL android_AMotionEvent_getAction(SB)
	AND $255, R0, R20
	UBFX $8, R0, $8, R21
	ADD $1, R21, R22
	CMP $2, R20
	BNE stamp
	MOVD R19, R0
	CALL android_AMotionEvent_getPointerCount(SB)
	MOVD R0, R22
stamp:
	MOVD R19, R0
	CALL android_AMotionEvent_getEventTime(SB)
	MOVD R0, R23
contact:
	MOVD R19, R0
	MOVD R21, R1
	CALL android_AMotionEvent_getPointerId(SB)
	MOVW R0, 48(RSP)
	MOVW R20, 52(RSP)
	MOVD R19, R0
	MOVD R21, R1
	CALL android_AMotionEvent_getX(SB)
	FMOVS F0, 56(RSP)
	MOVD R19, R0
	MOVD R21, R1
	CALL android_AMotionEvent_getY(SB)
	FMOVS F0, 60(RSP)
	MOVD $9, R0
	LDP 48(RSP), (R1, R2)
	MOVD R23, R3
	CALL send<>(SB)
	ADD $1, R21
	CMP R22, R21
	BLT contact
	LDP 32(RSP), (R22, R23)
	LDP 16(RSP), (R20, R21)
	LDP.P 80(RSP), (R19, R30)
	RET

// JNI calls stay on the Activity thread and share one bounded local frame.
#define JNI(index) \
	MOVD R19, R0; \
	MOVD (R0), R9; \
	MOVD (index*8)(R9), R9; \
	CALL (R9)

#define INVOKE(index, slot, arg) \
	MOVD $index, R2; \
	MOVD $slot, R3; \
	MOVD $arg, R4; \
	CALL invoke<>(SB)

TEXT view<>(SB),NOSPLIT|NOFRAME,$0
	STP.W (R19, R30), -64(RSP)
	STP (R20, R21), 16(RSP)
	LDP 16(R0), (R19, R20)
	MOVD $32, R1
	JNI(19)
	CBNZW R0, viewDone
	MOVD R20, R1
	INVOKE(0, 36, 0x01020002)
	CBZ R0, pop
	MOVD R0, R1
	INVOKE(1, 36, 0)
	CBZ R0, pop
	MOVD R0, R20
	MOVD R20, R1
	INVOKE(4, 36, 0)
	CBZ R0, pop
	MOVD R0, R20
	MOVD $0, R21
inset:
	MOVD R20, R1
	ADD $5, R21, R2
	MOVD $51, R3
	MOVD ZR, R4
	CALL invoke<>(SB)
	ADD $32, RSP, R1
	MOVW R0, (R1)(R21<<2)
	ADD $1, R21
	CMP $4, R21
	BLT inset
	LDP 32(RSP), (R2, R3)
	MOVD $13, R0
	CALL send<>(SB)
pop:
	MOVD ZR, R1
	JNI(20)
viewDone:
	LDP 16(RSP), (R20, R21)
	LDP.P 64(RSP), (R19, R30)
	RET

// Resolve the method on the receiver class, then call its typed JNI A slot.
TEXT invoke<>(SB),NOSPLIT|NOFRAME,$0
	STP.W (R1, R30), -64(RSP)
	STP (R2, R3), 16(RSP)
	MOVD R4, 32(RSP)
	STP (R5, R6), 40(RSP)
	JNI(31)
	MOVD R0, R1
	MOVD 16(RSP), R2
	MOVD $methods<>(SB), R3
	ADD R2<<7, R3, R2
	ADD $64, R2, R3
	JNI(33)
	CBZ R0, exception
	MOVD R0, R2
	MOVD (RSP), R1
	ADD $32, RSP, R3
	MOVD R19, R0
	MOVD (R0), R9
	MOVD 24(RSP), R10
	MOVD (R9)(R10<<3), R9
	CALL (R9)
	MOVD R0, 56(RSP)
	JNI(228)
	TBNZ $0, R0, exception
	MOVD 56(RSP), R0
	JMP returned
exception:
	JNI(17)
	MOVD ZR, R0
returned:
	LDP.P 64(RSP), (R1, R30)
	RET

// ClipboardManager runs on the Activity looper with its own local references.
TEXT clipboard<>(SB),NOSPLIT|NOFRAME,$0
	STP.W (R19, R30), -48(RSP)
	STP (R20, R21), 16(RSP)
	STP (R22, R23), 32(RSP)
	MOVD R2, R21
	ADD $Activity_clipLength, R25, R22
	MOVW (R22), R23
	MOVD $-1, R1
	MOVW R1, (R22)
	ADD $(Activity_looper+looperState_Owner), R25, R1
	MOVD (R1), R0
	CBZ R0, finishClip
	LDP 16(R0), (R19, R20)
	MOVD $16, R1
	JNI(19)
	CBZW R0, clipService
	JNI(17)
	JMP finishClip
clipService:
	MOVD $methods<>+2432(SB), R1
	JNI(167)
	CBZ R0, clearClipException
	MOVD R0, R4
	MOVD R20, R1
	MOVD $12, R2
	MOVD $36, R3
	CALL invoke<>(SB)
	CBZ R0, popClip
	MOVD R0, R20
	CMPW $1, R21
	BEQ readClip
	ADD $Activity_clipText, R25, R1
	MOVD (R1), R1
	MOVD R23, R2
	JNI(163)
	CBZ R0, clearClipException
	MOVD R0, R4
	MOVD R20, R1
	MOVD $20, R2
	MOVD $63, R3
	CALL invoke<>(SB)
	MOVW ZR, (R22)
	JMP popClip
readClip:
	MOVD R20, R1
	INVOKE(21, 36, 0)
	CBZ R0, emptyClip
	MOVD R0, R1
	INVOKE(22, 36, 0)
	CBZ R0, popClip
	MOVD R0, R1
	INVOKE(23, 36, 0)
	CBZ R0, emptyClip
	MOVD R0, R1
	INVOKE(15, 36, 0)
	CBZ R0, popClip
	MOVD R0, R20
	MOVD R20, R1
	JNI(164)
	MOVWU R0, R23
	CMP $const_clipLimit, R23
	BHI popClip
	MOVD R20, R1
	MOVD ZR, R2
	MOVD R23, R3
	ADD $Activity_clipText, R25, R4
	MOVD (R4), R4
	JNI(220)
	JNI(228)
	TBNZ $0, R0, clearClipException
	MOVW R23, (R22)
	JMP popClip
emptyClip:
	MOVW ZR, (R22)
	JMP popClip
clearClipException:
	JNI(17)
popClip:
	MOVD ZR, R1
	JNI(20)
finishClip:
	ADD $Activity_clipCommand, R25, R1
	STLRW ZR, (R1)
	LDP 32(RSP), (R22, R23)
	LDP 16(RSP), (R20, R21)
	LDP.P 48(RSP), (R19, R30)
	RET


// NativeContentView has no InputConnection; a transparent editor serves the IME.
TEXT editor<>(SB),NOSPLIT|NOFRAME,$0
	STP.W (R19, R30), -80(RSP)
	STP (R20, R21), 16(RSP)
	STP (R22, R23), 32(RSP)
	LDP 16(R0), (R19, R20)
	LSR $8, R2, R1
	MOVW R1, 56(RSP)
	AND $255, R2, R21
	ADD $(Activity_looper+looperState_Field), R25, R1
	MOVD (R1), R22
	MOVD $24, R1
	JNI(19)
	CBNZW R0, endEditor
	CMPW $3, R21
	BEQ sample
	MOVD R20, R1
	INVOKE(0, 36, 0x01020002)
	CBZ R0, cleanup
	MOVD R0, R23
	CBZ R22, create
	MOVD R23, R1
	MOVD R22, R4
	MOVD $16, R2
	MOVD $63, R3
	CALL invoke<>(SB)
	MOVD R22, R1
	JNI(22)
	ADD $(Activity_looper+looperState_Field), R25, R1
	MOVD ZR, (R1)
create:
	CMPW $2, R21
	BEQ dismiss
	MOVWU 56(RSP), R1
	ADD $(Activity_looper+looperState_Generation), R25, R2
	MOVW R1, (R2)
	MOVD $methods<>+1152(SB), R1
	JNI(6)
	CBZ R0, failed
	MOVD R0, R21
	MOVD R21, R1
	MOVD $methods<>+1280(SB), R2
	ADD $64, R2, R3
	JNI(33)
	CBZ R0, failed
	MOVD R21, R1
	MOVD R0, R2
	MOVD R20, 48(RSP)
	ADD $48, RSP, R3
	JNI(30)
	CBZ R0, failed
	MOVD R0, R1
	JNI(21)
	CBZ R0, failed
	MOVD R0, R22
	ADD $(Activity_looper+looperState_Field), R25, R1
	MOVD R22, (R1)
	MOVD R22, R1
	INVOKE(17, 63, 0)
	MOVD R22, R1
	INVOKE(18, 63, 0x80001)
	MOVD R23, R1
	MOVD R22, R4
	MOVD $1, R5
	MOVD $1, R6
	MOVD $11, R2
	MOVD $63, R3
	CALL invoke<>(SB)
	MOVD R22, R1
	INVOKE(3, 39, 0)
	MOVD $methods<>+1216(SB), R1
	JNI(167)
	CBZ R0, failed
	MOVD R0, R4
	MOVD R20, R1
	MOVD $12, R2
	MOVD $36, R3
	CALL invoke<>(SB)
	CBZ R0, cleanup
	MOVD R0, R1
	MOVD R22, R4
	MOVD ZR, R5
	MOVD $13, R2
	MOVD $39, R3
	CALL invoke<>(SB)
	JMP cleanup
dismiss:
	CBZ R22, cleanup
	ADD $(Activity_looper+looperState_Owner), R25, R1
	MOVD (R1), R0
	MOVD ZR, R1
	CALL android_ANativeActivity_hideSoftInput(SB)
	JMP cleanup
sample:
	CBZ R22, cleanup
	ADD $Activity_editorBusy, R25, R1
	LDARW (R1), R2
	CBNZW R2, cleanup
	MOVD R22, R1
	INVOKE(14, 36, 0)
	CBZ R0, cleanup
	MOVD R0, R1
	INVOKE(15, 36, 0)
	CBZ R0, cleanup
	MOVD R0, R21
	MOVD R21, R1
	JNI(164)
	MOVWU R0, R23
	ADD $Activity_editorText, R25, R4
	MOVD 8(R4), R1
	LSR $1, R1
	CMP R1, R23
	BHI publish
	CBZ R23, publish
	MOVD R21, R1
	MOVD ZR, R2
	MOVD R23, R3
	MOVD (R4), R4
	JNI(220)
publish:
	ADD $Activity_editorBusy, R25, R1
	MOVD $1, R2
	STLRW R2, (R1)
	MOVD $14, R0
	MOVD R23, R1
	ADD $(Activity_looper+looperState_Generation), R25, R2
	MOVWU (R2), R2
	CALL send<>(SB)
	JMP cleanup
failed:
	JNI(17)
cleanup:
	MOVD ZR, R1
	JNI(20)
endEditor:
	LDP 32(RSP), (R22, R23)
	LDP 16(RSP), (R20, R21)
	LDP.P 80(RSP), (R19, R30)
	RET
