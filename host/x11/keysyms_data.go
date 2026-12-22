//go:build linux

// SPDX-License-Identifier: GPL-3.0-or-later

package x11

import "github.com/jezek/xgb/xproto"

func keysymRow(ks xproto.Keysym) string {
	switch ks >> 8 {
	case 0x0:
		return pageRow(keysyms00, ks-0x20)
	case 0x1:
		return pageRow(keysyms01, ks-0x1a1)
	case 0x2:
		return pageRow(keysyms02, ks-0x2a1)
	case 0x3:
		return pageRow(keysyms03, ks-0x3a2)
	case 0x4:
		return pageRow(keysyms04, ks-0x47e)
	case 0x5:
		return pageRow(keysyms05, ks-0x5ac)
	case 0x6:
		return pageRow(keysyms06, ks-0x6a1)
	case 0x7:
		return pageRow(keysyms07, ks-0x7a1)
	case 0x8:
		return pageRow(keysyms08, ks-0x8a1)
	case 0x9:
		return pageRow(keysyms09, ks-0x9df)
	case 0xa:
		return pageRow(keysyms0A, ks-0xaa1)
	case 0xb:
		return pageRow(keysyms0B, ks-0xba3)
	case 0xc:
		return pageRow(keysyms0C, ks-0xcdf)
	case 0xd:
		return pageRow(keysyms0D, ks-0xda1)
	case 0xe:
		return pageRow(keysyms0E, ks-0xea1)
	case 0x13:
		return pageRow(keysyms13, ks-0x13bc)
	case 0x20:
		return pageRow(keysyms20, ks-0x20ac)
	}

	page, first := extendedKeysymPage(ks >> 8)

	return pageRow(page, ks-first)
}

func extendedKeysymPage(page xproto.Keysym) (string, xproto.Keysym) {
	switch page {
	case 0xfd:
		return keysymsFD, 0xfd01
	case 0xfe:
		return keysymsFE, 0xfe01
	case 0xff:
		return keysymsFF, 0xff08
	case 0xffff:
		return keysymsFFFF, 0xffffff
	case 0x10001:
		return keysyms10001, 0x100012c
	case 0x10002:
		return keysyms10002, 0x1000259
	case 0x10003:
		return keysyms10003, 0x1000300
	case 0x10004:
		return keysyms10004, 0x1000492
	case 0x10005:
		return keysyms10005, 0x1000531
	case 0x10006:
		return keysyms10006, 0x1000653
	case 0x1000d:
		return keysyms1000D, 0x1000d82
	case 0x10010:
		return keysyms10010, 0x10010d0
	case 0x1001e:
		return keysyms1001E, 0x1001e02
	case 0x10020:
		return keysyms10020, 0x1002039
	case 0x10022:
		return keysyms10022, 0x1002202
	case 0x10028:
		return keysyms10028, 0x1002800
	case 0x1008ff:
		return keysyms1008FF, 0x1008ff02
	}

	return "", 0
}

// Each page has one fixed-width row per keysym, including gaps.
func pageRow(page string, index xproto.Keysym) string {
	const width = len("00000020 space                       0020\n")

	if uint(index) >= uint(len(page)/width) {
		return ""
	}

	start := int(index) * width

	return page[start : start+width]
}

const keysyms00 = `00000020 space                       0020
00000021 exclam                      0021
00000022 quotedbl                    0022
00000023 numbersign                  0023
00000024 dollar                      0024
00000025 percent                     0025
00000026 ampersand                   0026
00000027 apostrophe                  0027
00000028 parenleft                   0028
00000029 parenright                  0029
0000002a asterisk                    002a
0000002b plus                        002b
0000002c comma                       002c
0000002d minus                       002d
0000002e period                      002e
0000002f slash                       002f
00000030 0                           0030
00000031 1                           0031
00000032 2                           0032
00000033 3                           0033
00000034 4                           0034
00000035 5                           0035
00000036 6                           0036
00000037 7                           0037
00000038 8                           0038
00000039 9                           0039
0000003a colon                       003a
0000003b semicolon                   003b
0000003c less                        003c
0000003d equal                       003d
0000003e greater                     003e
0000003f question                    003f
00000040 at                          0040
00000041 A                           0041
00000042 B                           0042
00000043 C                           0043
00000044 D                           0044
00000045 E                           0045
00000046 F                           0046
00000047 G                           0047
00000048 H                           0048
00000049 I                           0049
0000004a J                           004a
0000004b K                           004b
0000004c L                           004c
0000004d M                           004d
0000004e N                           004e
0000004f O                           004f
00000050 P                           0050
00000051 Q                           0051
00000052 R                           0052
00000053 S                           0053
00000054 T                           0054
00000055 U                           0055
00000056 V                           0056
00000057 W                           0057
00000058 X                           0058
00000059 Y                           0059
0000005a Z                           005a
0000005b bracketleft                 005b
0000005c backslash                   005c
0000005d bracketright                005d
0000005e asciicircum                 005e
0000005f underscore                  005f
00000060 grave                       0060
00000061 a                           0061
00000062 b                           0062
00000063 c                           0063
00000064 d                           0064
00000065 e                           0065
00000066 f                           0066
00000067 g                           0067
00000068 h                           0068
00000069 i                           0069
0000006a j                           006a
0000006b k                           006b
0000006c l                           006c
0000006d m                           006d
0000006e n                           006e
0000006f o                           006f
00000070 p                           0070
00000071 q                           0071
00000072 r                           0072
00000073 s                           0073
00000074 t                           0074
00000075 u                           0075
00000076 v                           0076
00000077 w                           0077
00000078 x                           0078
00000079 y                           0079
0000007a z                           007a
0000007b braceleft                   007b
0000007c bar                         007c
0000007d braceright                  007d
0000007e asciitilde                  007e
0000007f                             0000
00000080                             0000
00000081                             0000
00000082                             0000
00000083                             0000
00000084                             0000
00000085                             0000
00000086                             0000
00000087                             0000
00000088                             0000
00000089                             0000
0000008a                             0000
0000008b                             0000
0000008c                             0000
0000008d                             0000
0000008e                             0000
0000008f                             0000
00000090                             0000
00000091                             0000
00000092                             0000
00000093                             0000
00000094                             0000
00000095                             0000
00000096                             0000
00000097                             0000
00000098                             0000
00000099                             0000
0000009a                             0000
0000009b                             0000
0000009c                             0000
0000009d                             0000
0000009e                             0000
0000009f                             0000
000000a0 nobreakspace                00a0
000000a1 exclamdown                  00a1
000000a2 cent                        00a2
000000a3 sterling                    00a3
000000a4 currency                    00a4
000000a5 yen                         00a5
000000a6 brokenbar                   00a6
000000a7 section                     00a7
000000a8 diaeresis                   00a8
000000a9 copyright                   00a9
000000aa ordfeminine                 00aa
000000ab guillemotleft               00ab
000000ac notsign                     00ac
000000ad hyphen                      00ad
000000ae registered                  00ae
000000af macron                      00af
000000b0 degree                      00b0
000000b1 plusminus                   00b1
000000b2 twosuperior                 00b2
000000b3 threesuperior               00b3
000000b4 acute                       00b4
000000b5 mu                          00b5
000000b6 paragraph                   00b6
000000b7 periodcentered              00b7
000000b8 cedilla                     00b8
000000b9 onesuperior                 00b9
000000ba masculine                   00ba
000000bb guillemotright              00bb
000000bc onequarter                  00bc
000000bd onehalf                     00bd
000000be threequarters               00be
000000bf questiondown                00bf
000000c0 Agrave                      00c0
000000c1 Aacute                      00c1
000000c2 Acircumflex                 00c2
000000c3 Atilde                      00c3
000000c4 Adiaeresis                  00c4
000000c5 Aring                       00c5
000000c6 AE                          00c6
000000c7 Ccedilla                    00c7
000000c8 Egrave                      00c8
000000c9 Eacute                      00c9
000000ca Ecircumflex                 00ca
000000cb Ediaeresis                  00cb
000000cc Igrave                      00cc
000000cd Iacute                      00cd
000000ce Icircumflex                 00ce
000000cf Idiaeresis                  00cf
000000d0 ETH                         00d0
000000d1 Ntilde                      00d1
000000d2 Ograve                      00d2
000000d3 Oacute                      00d3
000000d4 Ocircumflex                 00d4
000000d5 Otilde                      00d5
000000d6 Odiaeresis                  00d6
000000d7 multiply                    00d7
000000d8 Oslash                      00d8
000000d9 Ugrave                      00d9
000000da Uacute                      00da
000000db Ucircumflex                 00db
000000dc Udiaeresis                  00dc
000000dd Yacute                      00dd
000000de THORN                       00de
000000df ssharp                      00df
000000e0 agrave                      00e0
000000e1 aacute                      00e1
000000e2 acircumflex                 00e2
000000e3 atilde                      00e3
000000e4 adiaeresis                  00e4
000000e5 aring                       00e5
000000e6 ae                          00e6
000000e7 ccedilla                    00e7
000000e8 egrave                      00e8
000000e9 eacute                      00e9
000000ea ecircumflex                 00ea
000000eb ediaeresis                  00eb
000000ec igrave                      00ec
000000ed iacute                      00ed
000000ee icircumflex                 00ee
000000ef idiaeresis                  00ef
000000f0 eth                         00f0
000000f1 ntilde                      00f1
000000f2 ograve                      00f2
000000f3 oacute                      00f3
000000f4 ocircumflex                 00f4
000000f5 otilde                      00f5
000000f6 odiaeresis                  00f6
000000f7 division                    00f7
000000f8 oslash                      00f8
000000f9 ugrave                      00f9
000000fa uacute                      00fa
000000fb ucircumflex                 00fb
000000fc udiaeresis                  00fc
000000fd yacute                      00fd
000000fe thorn                       00fe
000000ff ydiaeresis                  00ff
`

const keysyms01 = `000001a1 Aogonek                     0104
000001a2 breve                       02d8
000001a3 Lstroke                     0141
000001a4                             0000
000001a5 Lcaron                      013d
000001a6 Sacute                      015a
000001a7                             0000
000001a8                             0000
000001a9 Scaron                      0160
000001aa Scedilla                    015e
000001ab Tcaron                      0164
000001ac Zacute                      0179
000001ad                             0000
000001ae Zcaron                      017d
000001af Zabovedot                   017b
000001b0                             0000
000001b1 aogonek                     0105
000001b2 ogonek                      02db
000001b3 lstroke                     0142
000001b4                             0000
000001b5 lcaron                      013e
000001b6 sacute                      015b
000001b7 caron                       02c7
000001b8                             0000
000001b9 scaron                      0161
000001ba scedilla                    015f
000001bb tcaron                      0165
000001bc zacute                      017a
000001bd doubleacute                 02dd
000001be zcaron                      017e
000001bf zabovedot                   017c
000001c0 Racute                      0154
000001c1                             0000
000001c2                             0000
000001c3 Abreve                      0102
000001c4                             0000
000001c5 Lacute                      0139
000001c6 Cacute                      0106
000001c7                             0000
000001c8 Ccaron                      010c
000001c9                             0000
000001ca Eogonek                     0118
000001cb                             0000
000001cc Ecaron                      011a
000001cd                             0000
000001ce                             0000
000001cf Dcaron                      010e
000001d0 Dstroke                     0110
000001d1 Nacute                      0143
000001d2 Ncaron                      0147
000001d3                             0000
000001d4                             0000
000001d5 Odoubleacute                0150
000001d6                             0000
000001d7                             0000
000001d8 Rcaron                      0158
000001d9 Uring                       016e
000001da                             0000
000001db Udoubleacute                0170
000001dc                             0000
000001dd                             0000
000001de Tcedilla                    0162
000001df                             0000
000001e0 racute                      0155
000001e1                             0000
000001e2                             0000
000001e3 abreve                      0103
000001e4                             0000
000001e5 lacute                      013a
000001e6 cacute                      0107
000001e7                             0000
000001e8 ccaron                      010d
000001e9                             0000
000001ea eogonek                     0119
000001eb                             0000
000001ec ecaron                      011b
000001ed                             0000
000001ee                             0000
000001ef dcaron                      010f
000001f0 dstroke                     0111
000001f1 nacute                      0144
000001f2 ncaron                      0148
000001f3                             0000
000001f4                             0000
000001f5 odoubleacute                0151
000001f6                             0000
000001f7                             0000
000001f8 rcaron                      0159
000001f9 uring                       016f
000001fa                             0000
000001fb udoubleacute                0171
000001fc                             0000
000001fd                             0000
000001fe tcedilla                    0163
000001ff abovedot                    02d9
`

const keysyms02 = `000002a1 Hstroke                     0126
000002a2                             0000
000002a3                             0000
000002a4                             0000
000002a5                             0000
000002a6 Hcircumflex                 0124
000002a7                             0000
000002a8                             0000
000002a9 Iabovedot                   0130
000002aa                             0000
000002ab Gbreve                      011e
000002ac Jcircumflex                 0134
000002ad                             0000
000002ae                             0000
000002af                             0000
000002b0                             0000
000002b1 hstroke                     0127
000002b2                             0000
000002b3                             0000
000002b4                             0000
000002b5                             0000
000002b6 hcircumflex                 0125
000002b7                             0000
000002b8                             0000
000002b9 idotless                    0131
000002ba                             0000
000002bb gbreve                      011f
000002bc jcircumflex                 0135
000002bd                             0000
000002be                             0000
000002bf                             0000
000002c0                             0000
000002c1                             0000
000002c2                             0000
000002c3                             0000
000002c4                             0000
000002c5 Cabovedot                   010a
000002c6 Ccircumflex                 0108
000002c7                             0000
000002c8                             0000
000002c9                             0000
000002ca                             0000
000002cb                             0000
000002cc                             0000
000002cd                             0000
000002ce                             0000
000002cf                             0000
000002d0                             0000
000002d1                             0000
000002d2                             0000
000002d3                             0000
000002d4                             0000
000002d5 Gabovedot                   0120
000002d6                             0000
000002d7                             0000
000002d8 Gcircumflex                 011c
000002d9                             0000
000002da                             0000
000002db                             0000
000002dc                             0000
000002dd Ubreve                      016c
000002de Scircumflex                 015c
000002df                             0000
000002e0                             0000
000002e1                             0000
000002e2                             0000
000002e3                             0000
000002e4                             0000
000002e5 cabovedot                   010b
000002e6 ccircumflex                 0109
000002e7                             0000
000002e8                             0000
000002e9                             0000
000002ea                             0000
000002eb                             0000
000002ec                             0000
000002ed                             0000
000002ee                             0000
000002ef                             0000
000002f0                             0000
000002f1                             0000
000002f2                             0000
000002f3                             0000
000002f4                             0000
000002f5 gabovedot                   0121
000002f6                             0000
000002f7                             0000
000002f8 gcircumflex                 011d
000002f9                             0000
000002fa                             0000
000002fb                             0000
000002fc                             0000
000002fd ubreve                      016d
000002fe scircumflex                 015d
`

const keysyms03 = `000003a2 kra                         0138
000003a3 Rcedilla                    0156
000003a4                             0000
000003a5 Itilde                      0128
000003a6 Lcedilla                    013b
000003a7                             0000
000003a8                             0000
000003a9                             0000
000003aa Emacron                     0112
000003ab Gcedilla                    0122
000003ac Tslash                      0166
000003ad                             0000
000003ae                             0000
000003af                             0000
000003b0                             0000
000003b1                             0000
000003b2                             0000
000003b3 rcedilla                    0157
000003b4                             0000
000003b5 itilde                      0129
000003b6 lcedilla                    013c
000003b7                             0000
000003b8                             0000
000003b9                             0000
000003ba emacron                     0113
000003bb gcedilla                    0123
000003bc tslash                      0167
000003bd ENG                         014a
000003be                             0000
000003bf eng                         014b
000003c0 Amacron                     0100
000003c1                             0000
000003c2                             0000
000003c3                             0000
000003c4                             0000
000003c5                             0000
000003c6                             0000
000003c7 Iogonek                     012e
000003c8                             0000
000003c9                             0000
000003ca                             0000
000003cb                             0000
000003cc Eabovedot                   0116
000003cd                             0000
000003ce                             0000
000003cf Imacron                     012a
000003d0                             0000
000003d1 Ncedilla                    0145
000003d2 Omacron                     014c
000003d3 Kcedilla                    0136
000003d4                             0000
000003d5                             0000
000003d6                             0000
000003d7                             0000
000003d8                             0000
000003d9 Uogonek                     0172
000003da                             0000
000003db                             0000
000003dc                             0000
000003dd Utilde                      0168
000003de Umacron                     016a
000003df                             0000
000003e0 amacron                     0101
000003e1                             0000
000003e2                             0000
000003e3                             0000
000003e4                             0000
000003e5                             0000
000003e6                             0000
000003e7 iogonek                     012f
000003e8                             0000
000003e9                             0000
000003ea                             0000
000003eb                             0000
000003ec eabovedot                   0117
000003ed                             0000
000003ee                             0000
000003ef imacron                     012b
000003f0                             0000
000003f1 ncedilla                    0146
000003f2 omacron                     014d
000003f3 kcedilla                    0137
000003f4                             0000
000003f5                             0000
000003f6                             0000
000003f7                             0000
000003f8                             0000
000003f9 uogonek                     0173
000003fa                             0000
000003fb                             0000
000003fc                             0000
000003fd utilde                      0169
000003fe umacron                     016b
`

const keysyms04 = `0000047e overline                    203e
0000047f                             0000
00000480                             0000
00000481                             0000
00000482                             0000
00000483                             0000
00000484                             0000
00000485                             0000
00000486                             0000
00000487                             0000
00000488                             0000
00000489                             0000
0000048a                             0000
0000048b                             0000
0000048c                             0000
0000048d                             0000
0000048e                             0000
0000048f                             0000
00000490                             0000
00000491                             0000
00000492                             0000
00000493                             0000
00000494                             0000
00000495                             0000
00000496                             0000
00000497                             0000
00000498                             0000
00000499                             0000
0000049a                             0000
0000049b                             0000
0000049c                             0000
0000049d                             0000
0000049e                             0000
0000049f                             0000
000004a0                             0000
000004a1 kana_fullstop               3002
000004a2 kana_openingbracket         300c
000004a3 kana_closingbracket         300d
000004a4 kana_comma                  3001
000004a5 kana_conjunctive            30fb
000004a6 kana_WO                     30f2
000004a7 kana_a                      30a1
000004a8 kana_i                      30a3
000004a9 kana_u                      30a5
000004aa kana_e                      30a7
000004ab kana_o                      30a9
000004ac kana_ya                     30e3
000004ad kana_yu                     30e5
000004ae kana_yo                     30e7
000004af kana_tsu                    30c3
000004b0 prolongedsound              30fc
000004b1 kana_A                      30a2
000004b2 kana_I                      30a4
000004b3 kana_U                      30a6
000004b4 kana_E                      30a8
000004b5 kana_O                      30aa
000004b6 kana_KA                     30ab
000004b7 kana_KI                     30ad
000004b8 kana_KU                     30af
000004b9 kana_KE                     30b1
000004ba kana_KO                     30b3
000004bb kana_SA                     30b5
000004bc kana_SHI                    30b7
000004bd kana_SU                     30b9
000004be kana_SE                     30bb
000004bf kana_SO                     30bd
000004c0 kana_TA                     30bf
000004c1 kana_CHI                    30c1
000004c2 kana_TSU                    30c4
000004c3 kana_TE                     30c6
000004c4 kana_TO                     30c8
000004c5 kana_NA                     30ca
000004c6 kana_NI                     30cb
000004c7 kana_NU                     30cc
000004c8 kana_NE                     30cd
000004c9 kana_NO                     30ce
000004ca kana_HA                     30cf
000004cb kana_HI                     30d2
000004cc kana_FU                     30d5
000004cd kana_HE                     30d8
000004ce kana_HO                     30db
000004cf kana_MA                     30de
000004d0 kana_MI                     30df
000004d1 kana_MU                     30e0
000004d2 kana_ME                     30e1
000004d3 kana_MO                     30e2
000004d4 kana_YA                     30e4
000004d5 kana_YU                     30e6
000004d6 kana_YO                     30e8
000004d7 kana_RA                     30e9
000004d8 kana_RI                     30ea
000004d9 kana_RU                     30eb
000004da kana_RE                     30ec
000004db kana_RO                     30ed
000004dc kana_WA                     30ef
000004dd kana_N                      30f3
000004de voicedsound                 309b
000004df semivoicedsound             309c
`

const keysyms05 = `000005ac                             060c
000005ad                             0000
000005ae                             0000
000005af                             0000
000005b0                             0000
000005b1                             0000
000005b2                             0000
000005b3                             0000
000005b4                             0000
000005b5                             0000
000005b6                             0000
000005b7                             0000
000005b8                             0000
000005b9                             0000
000005ba                             0000
000005bb                             061b
000005bc                             0000
000005bd                             0000
000005be                             0000
000005bf                             061f
000005c0                             0000
000005c1                             0621
000005c2                             0622
000005c3                             0623
000005c4                             0624
000005c5                             0625
000005c6                             0626
000005c7                             0627
000005c8                             0628
000005c9                             0629
000005ca                             062a
000005cb                             062b
000005cc                             062c
000005cd                             062d
000005ce                             062e
000005cf                             062f
000005d0                             0630
000005d1                             0631
000005d2                             0632
000005d3                             0633
000005d4                             0634
000005d5                             0635
000005d6                             0636
000005d7                             0637
000005d8                             0638
000005d9                             0639
000005da                             063a
000005db                             0000
000005dc                             0000
000005dd                             0000
000005de                             0000
000005df                             0000
000005e0                             0640
000005e1                             0641
000005e2                             0642
000005e3                             0643
000005e4                             0644
000005e5                             0645
000005e6                             0646
000005e7                             0647
000005e8                             0648
000005e9                             0649
000005ea                             064a
000005eb                             064b
000005ec                             064c
000005ed                             064d
000005ee                             064e
000005ef                             064f
000005f0                             0650
000005f1                             0651
000005f2                             0652
`

const keysyms06 = `000006a1 Serbian_dje                 0452
000006a2 Macedonia_gje               0453
000006a3 Cyrillic_io                 0451
000006a4 Ukrainian_ie                0454
000006a5 Macedonia_dse               0455
000006a6 Ukrainian_i                 0456
000006a7 Ukrainian_yi                0457
000006a8 Cyrillic_je                 0458
000006a9 Cyrillic_lje                0459
000006aa Cyrillic_nje                045a
000006ab Serbian_tshe                045b
000006ac Macedonia_kje               045c
000006ad Ukrainian_ghe_with_upturn   0491
000006ae Byelorussian_shortu         045e
000006af Cyrillic_dzhe               045f
000006b0 numerosign                  2116
000006b1 Serbian_DJE                 0402
000006b2 Macedonia_GJE               0403
000006b3 Cyrillic_IO                 0401
000006b4 Ukrainian_IE                0404
000006b5 Macedonia_DSE               0405
000006b6 Ukrainian_I                 0406
000006b7 Ukrainian_YI                0407
000006b8 Cyrillic_JE                 0408
000006b9 Cyrillic_LJE                0409
000006ba Cyrillic_NJE                040a
000006bb Serbian_TSHE                040b
000006bc Macedonia_KJE               040c
000006bd Ukrainian_GHE_WITH_UPTURN   0490
000006be Byelorussian_SHORTU         040e
000006bf Cyrillic_DZHE               040f
000006c0 Cyrillic_yu                 044e
000006c1 Cyrillic_a                  0430
000006c2 Cyrillic_be                 0431
000006c3 Cyrillic_tse                0446
000006c4 Cyrillic_de                 0434
000006c5 Cyrillic_ie                 0435
000006c6 Cyrillic_ef                 0444
000006c7 Cyrillic_ghe                0433
000006c8 Cyrillic_ha                 0445
000006c9 Cyrillic_i                  0438
000006ca Cyrillic_shorti             0439
000006cb Cyrillic_ka                 043a
000006cc Cyrillic_el                 043b
000006cd Cyrillic_em                 043c
000006ce Cyrillic_en                 043d
000006cf Cyrillic_o                  043e
000006d0 Cyrillic_pe                 043f
000006d1 Cyrillic_ya                 044f
000006d2 Cyrillic_er                 0440
000006d3 Cyrillic_es                 0441
000006d4 Cyrillic_te                 0442
000006d5 Cyrillic_u                  0443
000006d6 Cyrillic_zhe                0436
000006d7 Cyrillic_ve                 0432
000006d8 Cyrillic_softsign           044c
000006d9 Cyrillic_yeru               044b
000006da Cyrillic_ze                 0437
000006db Cyrillic_sha                0448
000006dc Cyrillic_e                  044d
000006dd Cyrillic_shcha              0449
000006de Cyrillic_che                0447
000006df Cyrillic_hardsign           044a
000006e0 Cyrillic_YU                 042e
000006e1 Cyrillic_A                  0410
000006e2 Cyrillic_BE                 0411
000006e3 Cyrillic_TSE                0426
000006e4 Cyrillic_DE                 0414
000006e5 Cyrillic_IE                 0415
000006e6 Cyrillic_EF                 0424
000006e7 Cyrillic_GHE                0413
000006e8 Cyrillic_HA                 0425
000006e9 Cyrillic_I                  0418
000006ea Cyrillic_SHORTI             0419
000006eb Cyrillic_KA                 041a
000006ec Cyrillic_EL                 041b
000006ed Cyrillic_EM                 041c
000006ee Cyrillic_EN                 041d
000006ef Cyrillic_O                  041e
000006f0 Cyrillic_PE                 041f
000006f1 Cyrillic_YA                 042f
000006f2 Cyrillic_ER                 0420
000006f3 Cyrillic_ES                 0421
000006f4 Cyrillic_TE                 0422
000006f5 Cyrillic_U                  0423
000006f6 Cyrillic_ZHE                0416
000006f7 Cyrillic_VE                 0412
000006f8 Cyrillic_SOFTSIGN           042c
000006f9 Cyrillic_YERU               042b
000006fa Cyrillic_ZE                 0417
000006fb Cyrillic_SHA                0428
000006fc Cyrillic_E                  042d
000006fd Cyrillic_SHCHA              0429
000006fe Cyrillic_CHE                0427
000006ff Cyrillic_HARDSIGN           042a
`

const keysyms07 = `000007a1 Greek_ALPHAaccent           0386
000007a2 Greek_EPSILONaccent         0388
000007a3 Greek_ETAaccent             0389
000007a4 Greek_IOTAaccent            038a
000007a5 Greek_IOTAdieresis          03aa
000007a6                             0000
000007a7 Greek_OMICRONaccent         038c
000007a8 Greek_UPSILONaccent         038e
000007a9 Greek_UPSILONdieresis       03ab
000007aa                             0000
000007ab Greek_OMEGAaccent           038f
000007ac                             0000
000007ad                             0000
000007ae Greek_accentdieresis        0385
000007af Greek_horizbar              2015
000007b0                             0000
000007b1 Greek_alphaaccent           03ac
000007b2 Greek_epsilonaccent         03ad
000007b3 Greek_etaaccent             03ae
000007b4 Greek_iotaaccent            03af
000007b5 Greek_iotadieresis          03ca
000007b6 Greek_iotaaccentdieresis    0390
000007b7 Greek_omicronaccent         03cc
000007b8 Greek_upsilonaccent         03cd
000007b9 Greek_upsilondieresis       03cb
000007ba Greek_upsilonaccentdieresis 03b0
000007bb Greek_omegaaccent           03ce
000007bc                             0000
000007bd                             0000
000007be                             0000
000007bf                             0000
000007c0                             0000
000007c1 Greek_ALPHA                 0391
000007c2 Greek_BETA                  0392
000007c3 Greek_GAMMA                 0393
000007c4 Greek_DELTA                 0394
000007c5 Greek_EPSILON               0395
000007c6 Greek_ZETA                  0396
000007c7 Greek_ETA                   0397
000007c8 Greek_THETA                 0398
000007c9 Greek_IOTA                  0399
000007ca Greek_KAPPA                 039a
000007cb Greek_LAMDA                 039b
000007cc Greek_MU                    039c
000007cd Greek_NU                    039d
000007ce Greek_XI                    039e
000007cf Greek_OMICRON               039f
000007d0 Greek_PI                    03a0
000007d1 Greek_RHO                   03a1
000007d2 Greek_SIGMA                 03a3
000007d3                             0000
000007d4 Greek_TAU                   03a4
000007d5 Greek_UPSILON               03a5
000007d6 Greek_PHI                   03a6
000007d7 Greek_CHI                   03a7
000007d8 Greek_PSI                   03a8
000007d9 Greek_OMEGA                 03a9
000007da                             0000
000007db                             0000
000007dc                             0000
000007dd                             0000
000007de                             0000
000007df                             0000
000007e0                             0000
000007e1 Greek_alpha                 03b1
000007e2 Greek_beta                  03b2
000007e3 Greek_gamma                 03b3
000007e4 Greek_delta                 03b4
000007e5 Greek_epsilon               03b5
000007e6 Greek_zeta                  03b6
000007e7 Greek_eta                   03b7
000007e8 Greek_theta                 03b8
000007e9 Greek_iota                  03b9
000007ea Greek_kappa                 03ba
000007eb Greek_lamda                 03bb
000007ec Greek_mu                    03bc
000007ed Greek_nu                    03bd
000007ee Greek_xi                    03be
000007ef Greek_omicron               03bf
000007f0 Greek_pi                    03c0
000007f1 Greek_rho                   03c1
000007f2 Greek_sigma                 03c3
000007f3 Greek_finalsmallsigma       03c2
000007f4 Greek_tau                   03c4
000007f5 Greek_upsilon               03c5
000007f6 Greek_phi                   03c6
000007f7 Greek_chi                   03c7
000007f8 Greek_psi                   03c8
000007f9 Greek_omega                 03c9
`

const keysyms08 = `000008a1 leftradical                 23b7
000008a2 topleftradical              250c
000008a3 horizconnector              2500
000008a4 topintegral                 2320
000008a5 botintegral                 2321
000008a6 vertconnector               2502
000008a7 topleftsqbracket            23a1
000008a8 botleftsqbracket            23a3
000008a9 toprightsqbracket           23a4
000008aa botrightsqbracket           23a6
000008ab topleftparens               239b
000008ac botleftparens               239d
000008ad toprightparens              239e
000008ae botrightparens              23a0
000008af leftmiddlecurlybrace        23a8
000008b0 rightmiddlecurlybrace       23ac
000008b1 topleftsummation            0000
000008b2 botleftsummation            0000
000008b3 topvertsummationconnector   0000
000008b4 botvertsummationconnector   0000
000008b5 toprightsummation           0000
000008b6 botrightsummation           0000
000008b7 rightmiddlesummation        0000
000008b8                             0000
000008b9                             0000
000008ba                             0000
000008bb                             0000
000008bc lessthanequal               2264
000008bd notequal                    2260
000008be greaterthanequal            2265
000008bf integral                    222b
000008c0 therefore                   2234
000008c1 variation                   221d
000008c2 infinity                    221e
000008c3                             0000
000008c4                             0000
000008c5 nabla                       2207
000008c6                             0000
000008c7                             0000
000008c8 approximate                 223c
000008c9 similarequal                2243
000008ca                             0000
000008cb                             0000
000008cc                             0000
000008cd ifonlyif                    21d4
000008ce implies                     21d2
000008cf identical                   2261
000008d0                             0000
000008d1                             0000
000008d2                             0000
000008d3                             0000
000008d4                             0000
000008d5                             0000
000008d6 radical                     221a
000008d7                             0000
000008d8                             0000
000008d9                             0000
000008da includedin                  2282
000008db includes                    2283
000008dc intersection                2229
000008dd union                       222a
000008de logicaland                  2227
000008df logicalor                   2228
000008e0                             0000
000008e1                             0000
000008e2                             0000
000008e3                             0000
000008e4                             0000
000008e5                             0000
000008e6                             0000
000008e7                             0000
000008e8                             0000
000008e9                             0000
000008ea                             0000
000008eb                             0000
000008ec                             0000
000008ed                             0000
000008ee                             0000
000008ef partialderivative           2202
000008f0                             0000
000008f1                             0000
000008f2                             0000
000008f3                             0000
000008f4                             0000
000008f5                             0000
000008f6 function                    0192
000008f7                             0000
000008f8                             0000
000008f9                             0000
000008fa                             0000
000008fb leftarrow                   2190
000008fc uparrow                     2191
000008fd rightarrow                  2192
000008fe downarrow                   2193
`

const keysyms09 = `000009df blank                       0000
000009e0 soliddiamond                25c6
000009e1 checkerboard                2592
000009e2 ht                          2409
000009e3 ff                          240c
000009e4 cr                          240d
000009e5 lf                          240a
000009e6                             0000
000009e7                             0000
000009e8 nl                          2424
000009e9 vt                          240b
000009ea lowrightcorner              2518
000009eb uprightcorner               2510
000009ec upleftcorner                250c
000009ed lowleftcorner               2514
000009ee crossinglines               253c
000009ef horizlinescan1              23ba
000009f0 horizlinescan3              23bb
000009f1 horizlinescan5              2500
000009f2 horizlinescan7              23bc
000009f3 horizlinescan9              23bd
000009f4 leftt                       251c
000009f5 rightt                      2524
000009f6 bott                        2534
000009f7 topt                        252c
000009f8 vertbar                     2502
`

const keysyms0A = `00000aa1 emspace                     2003
00000aa2 enspace                     2002
00000aa3 em3space                    2004
00000aa4 em4space                    2005
00000aa5 digitspace                  2007
00000aa6 punctspace                  2008
00000aa7 thinspace                   2009
00000aa8 hairspace                   200a
00000aa9 emdash                      2014
00000aaa endash                      2013
00000aab                             0000
00000aac signifblank                 2423
00000aad                             0000
00000aae ellipsis                    2026
00000aaf doubbaselinedot             2025
00000ab0 onethird                    2153
00000ab1 twothirds                   2154
00000ab2 onefifth                    2155
00000ab3 twofifths                   2156
00000ab4 threefifths                 2157
00000ab5 fourfifths                  2158
00000ab6 onesixth                    2159
00000ab7 fivesixths                  215a
00000ab8 careof                      2105
00000ab9                             0000
00000aba                             0000
00000abb figdash                     2012
00000abc leftanglebracket            2329
00000abd decimalpoint                002e
00000abe rightanglebracket           232a
00000abf marker                      0000
00000ac0                             0000
00000ac1                             0000
00000ac2                             0000
00000ac3 oneeighth                   215b
00000ac4 threeeighths                215c
00000ac5 fiveeighths                 215d
00000ac6 seveneighths                215e
00000ac7                             0000
00000ac8                             0000
00000ac9 trademark                   2122
00000aca signaturemark               2613
00000acb trademarkincircle           0000
00000acc leftopentriangle            25c1
00000acd rightopentriangle           25b7
00000ace emopencircle                25cb
00000acf emopenrectangle             25af
00000ad0 leftsinglequotemark         2018
00000ad1 rightsinglequotemark        2019
00000ad2 leftdoublequotemark         201c
00000ad3 rightdoublequotemark        201d
00000ad4 prescription                211e
00000ad5 permille                    2030
00000ad6 minutes                     2032
00000ad7 seconds                     2033
00000ad8                             0000
00000ad9 latincross                  271d
00000ada hexagram                    0000
00000adb filledrectbullet            25ac
00000adc filledlefttribullet         25c0
00000add filledrighttribullet        25b6
00000ade emfilledcircle              25cf
00000adf emfilledrect                25ae
00000ae0 enopencircbullet            25e6
00000ae1 enopensquarebullet          25ab
00000ae2 openrectbullet              25ad
00000ae3 opentribulletup             25b3
00000ae4 opentribulletdown           25bd
00000ae5 openstar                    2606
00000ae6 enfilledcircbullet          2022
00000ae7 enfilledsqbullet            25aa
00000ae8 filledtribulletup           25b2
00000ae9 filledtribulletdown         25bc
00000aea leftpointer                 261c
00000aeb rightpointer                261e
00000aec club                        2663
00000aed diamond                     2666
00000aee heart                       2665
00000aef                             0000
00000af0 maltesecross                2720
00000af1 dagger                      2020
00000af2 doubledagger                2021
00000af3 checkmark                   2713
00000af4 ballotcross                 2717
00000af5 musicalsharp                266f
00000af6 musicalflat                 266d
00000af7 malesymbol                  2642
00000af8 femalesymbol                2640
00000af9 telephone                   260e
00000afa telephonerecorder           2315
00000afb phonographcopyright         2117
00000afc caret                       2038
00000afd singlelowquotemark          201a
00000afe doublelowquotemark          201e
00000aff cursor                      0000
`

const keysyms0B = `00000ba3 leftcaret                   003c
00000ba4                             0000
00000ba5                             0000
00000ba6 rightcaret                  003e
00000ba7                             0000
00000ba8 downcaret                   2228
00000ba9 upcaret                     2227
00000baa                             0000
00000bab                             0000
00000bac                             0000
00000bad                             0000
00000bae                             0000
00000baf                             0000
00000bb0                             0000
00000bb1                             0000
00000bb2                             0000
00000bb3                             0000
00000bb4                             0000
00000bb5                             0000
00000bb6                             0000
00000bb7                             0000
00000bb8                             0000
00000bb9                             0000
00000bba                             0000
00000bbb                             0000
00000bbc                             0000
00000bbd                             0000
00000bbe                             0000
00000bbf                             0000
00000bc0 overbar                     00af
00000bc1                             0000
00000bc2 downtack                    22a4
00000bc3 upshoe                      2229
00000bc4 downstile                   230a
00000bc5                             0000
00000bc6 underbar                    005f
00000bc7                             0000
00000bc8                             0000
00000bc9                             0000
00000bca jot                         2218
00000bcb                             0000
00000bcc quad                        2395
00000bcd                             0000
00000bce uptack                      22a5
00000bcf circle                      25cb
00000bd0                             0000
00000bd1                             0000
00000bd2                             0000
00000bd3 upstile                     2308
00000bd4                             0000
00000bd5                             0000
00000bd6 downshoe                    222a
00000bd7                             0000
00000bd8 rightshoe                   2283
00000bd9                             0000
00000bda leftshoe                    2282
00000bdb                             0000
00000bdc lefttack                    22a3
00000bdd                             0000
00000bde                             0000
00000bdf                             0000
00000be0                             0000
00000be1                             0000
00000be2                             0000
00000be3                             0000
00000be4                             0000
00000be5                             0000
00000be6                             0000
00000be7                             0000
00000be8                             0000
00000be9                             0000
00000bea                             0000
00000beb                             0000
00000bec                             0000
00000bed                             0000
00000bee                             0000
00000bef                             0000
00000bf0                             0000
00000bf1                             0000
00000bf2                             0000
00000bf3                             0000
00000bf4                             0000
00000bf5                             0000
00000bf6                             0000
00000bf7                             0000
00000bf8                             0000
00000bf9                             0000
00000bfa                             0000
00000bfb                             0000
00000bfc righttack                   22a2
`

const keysyms0C = `00000cdf hebrew_doublelowline        2017
00000ce0 hebrew_aleph                05d0
00000ce1 hebrew_bet                  05d1
00000ce2 hebrew_gimel                05d2
00000ce3 hebrew_dalet                05d3
00000ce4 hebrew_he                   05d4
00000ce5 hebrew_waw                  05d5
00000ce6 hebrew_zain                 05d6
00000ce7 hebrew_chet                 05d7
00000ce8 hebrew_tet                  05d8
00000ce9 hebrew_yod                  05d9
00000cea hebrew_finalkaph            05da
00000ceb hebrew_kaph                 05db
00000cec hebrew_lamed                05dc
00000ced hebrew_finalmem             05dd
00000cee hebrew_mem                  05de
00000cef hebrew_finalnun             05df
00000cf0 hebrew_nun                  05e0
00000cf1 hebrew_samech               05e1
00000cf2 hebrew_ayin                 05e2
00000cf3 hebrew_finalpe              05e3
00000cf4 hebrew_pe                   05e4
00000cf5 hebrew_finalzade            05e5
00000cf6 hebrew_zade                 05e6
00000cf7 hebrew_qoph                 05e7
00000cf8 hebrew_resh                 05e8
00000cf9 hebrew_shin                 05e9
00000cfa hebrew_taw                  05ea
`

const keysyms0D = `00000da1 Thai_kokai                  0e01
00000da2 Thai_khokhai                0e02
00000da3 Thai_khokhuat               0e03
00000da4 Thai_khokhwai               0e04
00000da5 Thai_khokhon                0e05
00000da6 Thai_khorakhang             0e06
00000da7 Thai_ngongu                 0e07
00000da8 Thai_chochan                0e08
00000da9 Thai_choching               0e09
00000daa Thai_chochang               0e0a
00000dab Thai_soso                   0e0b
00000dac Thai_chochoe                0e0c
00000dad Thai_yoying                 0e0d
00000dae Thai_dochada                0e0e
00000daf Thai_topatak                0e0f
00000db0 Thai_thothan                0e10
00000db1 Thai_thonangmontho          0e11
00000db2 Thai_thophuthao             0e12
00000db3 Thai_nonen                  0e13
00000db4 Thai_dodek                  0e14
00000db5 Thai_totao                  0e15
00000db6 Thai_thothung               0e16
00000db7 Thai_thothahan              0e17
00000db8 Thai_thothong               0e18
00000db9 Thai_nonu                   0e19
00000dba Thai_bobaimai               0e1a
00000dbb Thai_popla                  0e1b
00000dbc Thai_phophung               0e1c
00000dbd Thai_fofa                   0e1d
00000dbe Thai_phophan                0e1e
00000dbf Thai_fofan                  0e1f
00000dc0 Thai_phosamphao             0e20
00000dc1 Thai_moma                   0e21
00000dc2 Thai_yoyak                  0e22
00000dc3 Thai_rorua                  0e23
00000dc4 Thai_ru                     0e24
00000dc5 Thai_loling                 0e25
00000dc6 Thai_lu                     0e26
00000dc7 Thai_wowaen                 0e27
00000dc8 Thai_sosala                 0e28
00000dc9 Thai_sorusi                 0e29
00000dca Thai_sosua                  0e2a
00000dcb Thai_hohip                  0e2b
00000dcc Thai_lochula                0e2c
00000dcd Thai_oang                   0e2d
00000dce Thai_honokhuk               0e2e
00000dcf Thai_paiyannoi              0e2f
00000dd0 Thai_saraa                  0e30
00000dd1 Thai_maihanakat             0e31
00000dd2 Thai_saraaa                 0e32
00000dd3 Thai_saraam                 0e33
00000dd4 Thai_sarai                  0e34
00000dd5 Thai_saraii                 0e35
00000dd6 Thai_saraue                 0e36
00000dd7 Thai_sarauee                0e37
00000dd8 Thai_sarau                  0e38
00000dd9 Thai_sarauu                 0e39
00000dda Thai_phinthu                0e3a
00000ddb                             0000
00000ddc                             0000
00000ddd                             0000
00000dde Thai_maihanakat_maitho      0e3e
00000ddf Thai_baht                   0e3f
00000de0 Thai_sarae                  0e40
00000de1 Thai_saraae                 0e41
00000de2 Thai_sarao                  0e42
00000de3 Thai_saraaimaimuan          0e43
00000de4 Thai_saraaimaimalai         0e44
00000de5 Thai_lakkhangyao            0e45
00000de6 Thai_maiyamok               0e46
00000de7 Thai_maitaikhu              0e47
00000de8 Thai_maiek                  0e48
00000de9 Thai_maitho                 0e49
00000dea Thai_maitri                 0e4a
00000deb Thai_maichattawa            0e4b
00000dec Thai_thanthakhat            0e4c
00000ded Thai_nikhahit               0e4d
00000dee                             0000
00000def                             0000
00000df0 Thai_leksun                 0e50
00000df1 Thai_leknung                0e51
00000df2 Thai_leksong                0e52
00000df3 Thai_leksam                 0e53
00000df4 Thai_leksi                  0e54
00000df5 Thai_lekha                  0e55
00000df6 Thai_lekhok                 0e56
00000df7 Thai_lekchet                0e57
00000df8 Thai_lekpaet                0e58
00000df9 Thai_lekkao                 0e59
`

const keysyms0E = `00000ea1 Hangul_Kiyeog               3131
00000ea2 Hangul_SsangKiyeog          3132
00000ea3 Hangul_KiyeogSios           3133
00000ea4 Hangul_Nieun                3134
00000ea5 Hangul_NieunJieuj           3135
00000ea6 Hangul_NieunHieuh           3136
00000ea7 Hangul_Dikeud               3137
00000ea8 Hangul_SsangDikeud          3138
00000ea9 Hangul_Rieul                3139
00000eaa Hangul_RieulKiyeog          313a
00000eab Hangul_RieulMieum           313b
00000eac Hangul_RieulPieub           313c
00000ead Hangul_RieulSios            313d
00000eae Hangul_RieulTieut           313e
00000eaf Hangul_RieulPhieuf          313f
00000eb0 Hangul_RieulHieuh           3140
00000eb1 Hangul_Mieum                3141
00000eb2 Hangul_Pieub                3142
00000eb3 Hangul_SsangPieub           3143
00000eb4 Hangul_PieubSios            3144
00000eb5 Hangul_Sios                 3145
00000eb6 Hangul_SsangSios            3146
00000eb7 Hangul_Ieung                3147
00000eb8 Hangul_Jieuj                3148
00000eb9 Hangul_SsangJieuj           3149
00000eba Hangul_Cieuc                314a
00000ebb Hangul_Khieuq               314b
00000ebc Hangul_Tieut                314c
00000ebd Hangul_Phieuf               314d
00000ebe Hangul_Hieuh                314e
00000ebf Hangul_A                    314f
00000ec0 Hangul_AE                   3150
00000ec1 Hangul_YA                   3151
00000ec2 Hangul_YAE                  3152
00000ec3 Hangul_EO                   3153
00000ec4 Hangul_E                    3154
00000ec5 Hangul_YEO                  3155
00000ec6 Hangul_YE                   3156
00000ec7 Hangul_O                    3157
00000ec8 Hangul_WA                   3158
00000ec9 Hangul_WAE                  3159
00000eca Hangul_OE                   315a
00000ecb Hangul_YO                   315b
00000ecc Hangul_U                    315c
00000ecd Hangul_WEO                  315d
00000ece Hangul_WE                   315e
00000ecf Hangul_WI                   315f
00000ed0 Hangul_YU                   3160
00000ed1 Hangul_EU                   3161
00000ed2 Hangul_YI                   3162
00000ed3 Hangul_I                    3163
00000ed4 Hangul_J_Kiyeog             11a8
00000ed5 Hangul_J_SsangKiyeog        11a9
00000ed6 Hangul_J_KiyeogSios         11aa
00000ed7 Hangul_J_Nieun              11ab
00000ed8 Hangul_J_NieunJieuj         11ac
00000ed9 Hangul_J_NieunHieuh         11ad
00000eda Hangul_J_Dikeud             11ae
00000edb Hangul_J_Rieul              11af
00000edc Hangul_J_RieulKiyeog        11b0
00000edd Hangul_J_RieulMieum         11b1
00000ede Hangul_J_RieulPieub         11b2
00000edf Hangul_J_RieulSios          11b3
00000ee0 Hangul_J_RieulTieut         11b4
00000ee1 Hangul_J_RieulPhieuf        11b5
00000ee2 Hangul_J_RieulHieuh         11b6
00000ee3 Hangul_J_Mieum              11b7
00000ee4 Hangul_J_Pieub              11b8
00000ee5 Hangul_J_PieubSios          11b9
00000ee6 Hangul_J_Sios               11ba
00000ee7 Hangul_J_SsangSios          11bb
00000ee8 Hangul_J_Ieung              11bc
00000ee9 Hangul_J_Jieuj              11bd
00000eea Hangul_J_Cieuc              11be
00000eeb Hangul_J_Khieuq             11bf
00000eec Hangul_J_Tieut              11c0
00000eed Hangul_J_Phieuf             11c1
00000eee Hangul_J_Hieuh              11c2
00000eef Hangul_RieulYeorinHieuh     316d
00000ef0 Hangul_SunkyeongeumMieum    3171
00000ef1 Hangul_SunkyeongeumPieub    3178
00000ef2 Hangul_PanSios              317f
00000ef3 Hangul_KkogjiDalrinIeung    3181
00000ef4 Hangul_SunkyeongeumPhieuf   3184
00000ef5 Hangul_YeorinHieuh          3186
00000ef6 Hangul_AraeA                318d
00000ef7 Hangul_AraeAE               318e
00000ef8 Hangul_J_PanSios            11eb
00000ef9 Hangul_J_KkogjiDalrinIeung  11f0
00000efa Hangul_J_YeorinHieuh        11f9
00000efb                             0000
00000efc                             0000
00000efd                             0000
00000efe                             0000
00000eff Korean_Won                  20a9
`

const keysyms13 = `000013bc OE                          0152
000013bd oe                          0153
000013be Ydiaeresis                  0178
`

const keysyms20 = `000020ac EuroSign                    20ac
`

const keysymsFD = `0000fd01 3270_Duplicate              0000
0000fd02 3270_FieldMark              0000
0000fd03 3270_Right2                 0000
0000fd04 3270_Left2                  0000
0000fd05 3270_BackTab                0000
0000fd06 3270_EraseEOF               0000
0000fd07 3270_EraseInput             0000
0000fd08 3270_Reset                  0000
0000fd09 3270_Quit                   0000
0000fd0a 3270_PA1                    0000
0000fd0b 3270_PA2                    0000
0000fd0c 3270_PA3                    0000
0000fd0d 3270_Test                   0000
0000fd0e 3270_Attn                   0000
0000fd0f 3270_CursorBlink            0000
0000fd10 3270_AltCursor              0000
0000fd11 3270_KeyClick               0000
0000fd12 3270_Jump                   0000
0000fd13 3270_Ident                  0000
0000fd14 3270_Rule                   0000
0000fd15 3270_Copy                   0000
0000fd16 3270_Play                   0000
0000fd17 3270_Setup                  0000
0000fd18 3270_Record                 0000
0000fd19 3270_ChangeScreen           0000
0000fd1a 3270_DeleteWord             0000
0000fd1b 3270_ExSelect               0000
0000fd1c 3270_CursorSelect           0000
0000fd1d 3270_PrintScreen            0000
0000fd1e 3270_Enter                  0000
`

const keysymsFE = `0000fe01 ISO_Lock                    0000
0000fe02 ISO_Level2_Latch            0000
0000fe03 ISO_Level3_Shift            0000
0000fe04 ISO_Level3_Latch            0000
0000fe05 ISO_Level3_Lock             0000
0000fe06 ISO_Group_Latch             0000
0000fe07 ISO_Group_Lock              0000
0000fe08 ISO_Next_Group              0000
0000fe09 ISO_Next_Group_Lock         0000
0000fe0a ISO_Prev_Group              0000
0000fe0b ISO_Prev_Group_Lock         0000
0000fe0c ISO_First_Group             0000
0000fe0d ISO_First_Group_Lock        0000
0000fe0e ISO_Last_Group              0000
0000fe0f ISO_Last_Group_Lock         0000
0000fe10                             0000
0000fe11 ISO_Level5_Shift            0000
0000fe12 ISO_Level5_Latch            0000
0000fe13 ISO_Level5_Lock             0000
0000fe14                             0000
0000fe15                             0000
0000fe16                             0000
0000fe17                             0000
0000fe18                             0000
0000fe19                             0000
0000fe1a                             0000
0000fe1b                             0000
0000fe1c                             0000
0000fe1d                             0000
0000fe1e                             0000
0000fe1f                             0000
0000fe20 ISO_Left_Tab                0000
0000fe21 ISO_Move_Line_Up            0000
0000fe22 ISO_Move_Line_Down          0000
0000fe23 ISO_Partial_Line_Up         0000
0000fe24 ISO_Partial_Line_Down       0000
0000fe25 ISO_Partial_Space_Left      0000
0000fe26 ISO_Partial_Space_Right     0000
0000fe27 ISO_Set_Margin_Left         0000
0000fe28 ISO_Set_Margin_Right        0000
0000fe29 ISO_Release_Margin_Left     0000
0000fe2a ISO_Release_Margin_Right    0000
0000fe2b ISO_Release_Both_Margins    0000
0000fe2c ISO_Fast_Cursor_Left        0000
0000fe2d ISO_Fast_Cursor_Right       0000
0000fe2e ISO_Fast_Cursor_Up          0000
0000fe2f ISO_Fast_Cursor_Down        0000
0000fe30 ISO_Continuous_Underline    0000
0000fe31 ISO_Discontinuous_Underline 0000
0000fe32 ISO_Emphasize               0000
0000fe33 ISO_Center_Object           0000
0000fe34 ISO_Enter                   0000
0000fe35                             0000
0000fe36                             0000
0000fe37                             0000
0000fe38                             0000
0000fe39                             0000
0000fe3a                             0000
0000fe3b                             0000
0000fe3c                             0000
0000fe3d                             0000
0000fe3e                             0000
0000fe3f                             0000
0000fe40                             0000
0000fe41                             0000
0000fe42                             0000
0000fe43                             0000
0000fe44                             0000
0000fe45                             0000
0000fe46                             0000
0000fe47                             0000
0000fe48                             0000
0000fe49                             0000
0000fe4a                             0000
0000fe4b                             0000
0000fe4c                             0000
0000fe4d                             0000
0000fe4e                             0000
0000fe4f                             0000
0000fe50 dead_grave                  0000
0000fe51 dead_acute                  0000
0000fe52 dead_circumflex             0000
0000fe53 dead_tilde                  0000
0000fe54 dead_macron                 0000
0000fe55 dead_breve                  0000
0000fe56 dead_abovedot               0000
0000fe57 dead_diaeresis              0000
0000fe58 dead_abovering              0000
0000fe59 dead_doubleacute            0000
0000fe5a dead_caron                  0000
0000fe5b dead_cedilla                0000
0000fe5c dead_ogonek                 0000
0000fe5d dead_iota                   0000
0000fe5e dead_voiced_sound           0000
0000fe5f dead_semivoiced_sound       0000
0000fe60 dead_belowdot               0000
0000fe61 dead_hook                   0000
0000fe62 dead_horn                   0000
0000fe63 dead_stroke                 0000
0000fe64 dead_abovecomma             0000
0000fe65 dead_abovereversedcomma     0000
0000fe66 dead_doublegrave            0000
0000fe67 dead_belowring              0000
0000fe68 dead_belowmacron            0000
0000fe69 dead_belowcircumflex        0000
0000fe6a dead_belowtilde             0000
0000fe6b dead_belowbreve             0000
0000fe6c dead_belowdiaeresis         0000
0000fe6d dead_invertedbreve          0000
0000fe6e dead_belowcomma             0000
0000fe6f dead_currency               0000
0000fe70 AccessX_Enable              0000
0000fe71 AccessX_Feedback_Enable     0000
0000fe72 RepeatKeys_Enable           0000
0000fe73 SlowKeys_Enable             0000
0000fe74 BounceKeys_Enable           0000
0000fe75 StickyKeys_Enable           0000
0000fe76 MouseKeys_Enable            0000
0000fe77 MouseKeys_Accel_Enable      0000
0000fe78 Overlay1_Enable             0000
0000fe79 Overlay2_Enable             0000
0000fe7a AudibleBell_Enable          0000
0000fe7b                             0000
0000fe7c                             0000
0000fe7d                             0000
0000fe7e                             0000
0000fe7f                             0000
0000fe80 dead_a                      0000
0000fe81 dead_A                      0000
0000fe82 dead_e                      0000
0000fe83 dead_E                      0000
0000fe84 dead_i                      0000
0000fe85 dead_I                      0000
0000fe86 dead_o                      0000
0000fe87 dead_O                      0000
0000fe88 dead_u                      0000
0000fe89 dead_U                      0000
0000fe8a dead_small_schwa            0000
0000fe8b dead_capital_schwa          0000
0000fe8c dead_greek                  0000
0000fe8d dead_hamza                  0000
0000fe8e dead_apostrophe             0000
0000fe8f                             0000
0000fe90 dead_lowline                0000
0000fe91 dead_aboveverticalline      0000
0000fe92 dead_belowverticalline      0000
0000fe93 dead_longsolidusoverlay     0000
0000fe94                             0000
0000fe95                             0000
0000fe96                             0000
0000fe97                             0000
0000fe98                             0000
0000fe99                             0000
0000fe9a                             0000
0000fe9b                             0000
0000fe9c                             0000
0000fe9d                             0000
0000fe9e                             0000
0000fe9f                             0000
0000fea0 ch                          0000
0000fea1 Ch                          0000
0000fea2 CH                          0000
0000fea3 c_h                         0000
0000fea4 C_h                         0000
0000fea5 C_H                         0000
0000fea6                             0000
0000fea7                             0000
0000fea8                             0000
0000fea9                             0000
0000feaa                             0000
0000feab                             0000
0000feac                             0000
0000fead                             0000
0000feae                             0000
0000feaf                             0000
0000feb0                             0000
0000feb1                             0000
0000feb2                             0000
0000feb3                             0000
0000feb4                             0000
0000feb5                             0000
0000feb6                             0000
0000feb7                             0000
0000feb8                             0000
0000feb9                             0000
0000feba                             0000
0000febb                             0000
0000febc                             0000
0000febd                             0000
0000febe                             0000
0000febf                             0000
0000fec0                             0000
0000fec1                             0000
0000fec2                             0000
0000fec3                             0000
0000fec4                             0000
0000fec5                             0000
0000fec6                             0000
0000fec7                             0000
0000fec8                             0000
0000fec9                             0000
0000feca                             0000
0000fecb                             0000
0000fecc                             0000
0000fecd                             0000
0000fece                             0000
0000fecf                             0000
0000fed0 First_Virtual_Screen        0000
0000fed1 Prev_Virtual_Screen         0000
0000fed2 Next_Virtual_Screen         0000
0000fed3                             0000
0000fed4 Last_Virtual_Screen         0000
0000fed5 Terminate_Server            0000
0000fed6                             0000
0000fed7                             0000
0000fed8                             0000
0000fed9                             0000
0000feda                             0000
0000fedb                             0000
0000fedc                             0000
0000fedd                             0000
0000fede                             0000
0000fedf                             0000
0000fee0 Pointer_Left                0000
0000fee1 Pointer_Right               0000
0000fee2 Pointer_Up                  0000
0000fee3 Pointer_Down                0000
0000fee4 Pointer_UpLeft              0000
0000fee5 Pointer_UpRight             0000
0000fee6 Pointer_DownLeft            0000
0000fee7 Pointer_DownRight           0000
0000fee8 Pointer_Button_Dflt         0000
0000fee9 Pointer_Button1             0000
0000feea Pointer_Button2             0000
0000feeb Pointer_Button3             0000
0000feec Pointer_Button4             0000
0000feed Pointer_Button5             0000
0000feee Pointer_DblClick_Dflt       0000
0000feef Pointer_DblClick1           0000
0000fef0 Pointer_DblClick2           0000
0000fef1 Pointer_DblClick3           0000
0000fef2 Pointer_DblClick4           0000
0000fef3 Pointer_DblClick5           0000
0000fef4 Pointer_Drag_Dflt           0000
0000fef5 Pointer_Drag1               0000
0000fef6 Pointer_Drag2               0000
0000fef7 Pointer_Drag3               0000
0000fef8 Pointer_Drag4               0000
0000fef9 Pointer_EnableKeys          0000
0000fefa Pointer_Accelerate          0000
0000fefb Pointer_DfltBtnNext         0000
0000fefc Pointer_DfltBtnPrev         0000
0000fefd Pointer_Drag5               0000
`

const keysymsFF = `0000ff08 BackSpace                   0008
0000ff09 Tab                         0009
0000ff0a Linefeed                    000a
0000ff0b Clear                       000b
0000ff0c                             0000
0000ff0d Return                      000d
0000ff0e                             0000
0000ff0f                             0000
0000ff10                             0000
0000ff11                             0000
0000ff12                             0000
0000ff13 Pause                       0000
0000ff14 Scroll_Lock                 0000
0000ff15 Sys_Req                     0000
0000ff16                             0000
0000ff17                             0000
0000ff18                             0000
0000ff19                             0000
0000ff1a                             0000
0000ff1b Escape                      001b
0000ff1c                             0000
0000ff1d                             0000
0000ff1e                             0000
0000ff1f                             0000
0000ff20 Multi_key                   0000
0000ff21 Kanji                       0000
0000ff22 Muhenkan                    0000
0000ff23 Henkan_Mode                 0000
0000ff24 Romaji                      0000
0000ff25 Hiragana                    0000
0000ff26 Katakana                    0000
0000ff27 Hiragana_Katakana           0000
0000ff28 Zenkaku                     0000
0000ff29 Hankaku                     0000
0000ff2a Zenkaku_Hankaku             0000
0000ff2b Touroku                     0000
0000ff2c Massyo                      0000
0000ff2d Kana_Lock                   0000
0000ff2e Kana_Shift                  0000
0000ff2f Eisu_Shift                  0000
0000ff30 Eisu_toggle                 0000
0000ff31 Hangul                      0000
0000ff32 Hangul_Start                0000
0000ff33 Hangul_End                  0000
0000ff34 Hangul_Hanja                0000
0000ff35 Hangul_Jamo                 0000
0000ff36 Hangul_Romaja               0000
0000ff37 Codeinput                   0000
0000ff38 Hangul_Jeonja               0000
0000ff39 Hangul_Banja                0000
0000ff3a Hangul_PreHanja             0000
0000ff3b Hangul_PostHanja            0000
0000ff3c SingleCandidate             0000
0000ff3d MultipleCandidate           0000
0000ff3e PreviousCandidate           0000
0000ff3f Hangul_Special              0000
0000ff40                             0000
0000ff41                             0000
0000ff42                             0000
0000ff43                             0000
0000ff44                             0000
0000ff45                             0000
0000ff46                             0000
0000ff47                             0000
0000ff48                             0000
0000ff49                             0000
0000ff4a                             0000
0000ff4b                             0000
0000ff4c                             0000
0000ff4d                             0000
0000ff4e                             0000
0000ff4f                             0000
0000ff50 Home                        0000
0000ff51 Left                        0000
0000ff52 Up                          0000
0000ff53 Right                       0000
0000ff54 Down                        0000
0000ff55 Prior                       0000
0000ff56 Next                        0000
0000ff57 End                         0000
0000ff58 Begin                       0000
0000ff59                             0000
0000ff5a                             0000
0000ff5b                             0000
0000ff5c                             0000
0000ff5d                             0000
0000ff5e                             0000
0000ff5f                             0000
0000ff60 Select                      0000
0000ff61 Print                       0000
0000ff62 Execute                     0000
0000ff63 Insert                      0000
0000ff64                             0000
0000ff65 Undo                        0000
0000ff66 Redo                        0000
0000ff67 Menu                        0000
0000ff68 Find                        0000
0000ff69 Cancel                      0000
0000ff6a Help                        0000
0000ff6b Break                       0000
0000ff6c                             0000
0000ff6d                             0000
0000ff6e                             0000
0000ff6f                             0000
0000ff70                             0000
0000ff71                             0000
0000ff72                             0000
0000ff73                             0000
0000ff74                             0000
0000ff75                             0000
0000ff76                             0000
0000ff77                             0000
0000ff78                             0000
0000ff79                             0000
0000ff7a                             0000
0000ff7b                             0000
0000ff7c                             0000
0000ff7d                             0000
0000ff7e ISO_Group_Shift             0000
0000ff7f Num_Lock                    0000
0000ff80 KP_Space                    0020
0000ff81                             0000
0000ff82                             0000
0000ff83                             0000
0000ff84                             0000
0000ff85                             0000
0000ff86                             0000
0000ff87                             0000
0000ff88                             0000
0000ff89 KP_Tab                      0009
0000ff8a                             0000
0000ff8b                             0000
0000ff8c                             0000
0000ff8d KP_Enter                    000d
0000ff8e                             0000
0000ff8f                             0000
0000ff90                             0000
0000ff91 KP_F1                       0000
0000ff92 KP_F2                       0000
0000ff93 KP_F3                       0000
0000ff94 KP_F4                       0000
0000ff95 KP_Home                     0000
0000ff96 KP_Left                     0000
0000ff97 KP_Up                       0000
0000ff98 KP_Right                    0000
0000ff99 KP_Down                     0000
0000ff9a KP_Prior                    0000
0000ff9b KP_Next                     0000
0000ff9c KP_End                      0000
0000ff9d KP_Begin                    0000
0000ff9e KP_Insert                   0000
0000ff9f KP_Delete                   0000
0000ffa0                             0000
0000ffa1                             0000
0000ffa2                             0000
0000ffa3                             0000
0000ffa4                             0000
0000ffa5                             0000
0000ffa6                             0000
0000ffa7                             0000
0000ffa8                             0000
0000ffa9                             0000
0000ffaa KP_Multiply                 002a
0000ffab KP_Add                      002b
0000ffac KP_Separator                002c
0000ffad KP_Subtract                 002d
0000ffae KP_Decimal                  002e
0000ffaf KP_Divide                   002f
0000ffb0 KP_0                        0030
0000ffb1 KP_1                        0031
0000ffb2 KP_2                        0032
0000ffb3 KP_3                        0033
0000ffb4 KP_4                        0034
0000ffb5 KP_5                        0035
0000ffb6 KP_6                        0036
0000ffb7 KP_7                        0037
0000ffb8 KP_8                        0038
0000ffb9 KP_9                        0039
0000ffba                             0000
0000ffbb                             0000
0000ffbc                             0000
0000ffbd KP_Equal                    003d
0000ffbe F1                          0000
0000ffbf F2                          0000
0000ffc0 F3                          0000
0000ffc1 F4                          0000
0000ffc2 F5                          0000
0000ffc3 F6                          0000
0000ffc4 F7                          0000
0000ffc5 F8                          0000
0000ffc6 F9                          0000
0000ffc7 F10                         0000
0000ffc8 F11                         0000
0000ffc9 F12                         0000
0000ffca F13                         0000
0000ffcb F14                         0000
0000ffcc F15                         0000
0000ffcd F16                         0000
0000ffce F17                         0000
0000ffcf F18                         0000
0000ffd0 F19                         0000
0000ffd1 F20                         0000
0000ffd2 F21                         0000
0000ffd3 F22                         0000
0000ffd4 F23                         0000
0000ffd5 F24                         0000
0000ffd6 F25                         0000
0000ffd7 F26                         0000
0000ffd8 F27                         0000
0000ffd9 F28                         0000
0000ffda F29                         0000
0000ffdb F30                         0000
0000ffdc F31                         0000
0000ffdd F32                         0000
0000ffde F33                         0000
0000ffdf F34                         0000
0000ffe0 F35                         0000
0000ffe1 Shift_L                     0000
0000ffe2 Shift_R                     0000
0000ffe3 Control_L                   0000
0000ffe4 Control_R                   0000
0000ffe5 Caps_Lock                   0000
0000ffe6 Shift_Lock                  0000
0000ffe7 Meta_L                      0000
0000ffe8 Meta_R                      0000
0000ffe9 Alt_L                       0000
0000ffea Alt_R                       0000
0000ffeb Super_L                     0000
0000ffec Super_R                     0000
0000ffed Hyper_L                     0000
0000ffee Hyper_R                     0000
0000ffef                             0000
0000fff0                             0000
0000fff1 braille_dot_1               0000
0000fff2 braille_dot_2               0000
0000fff3 braille_dot_3               0000
0000fff4 braille_dot_4               0000
0000fff5 braille_dot_5               0000
0000fff6 braille_dot_6               0000
0000fff7 braille_dot_7               0000
0000fff8 braille_dot_8               0000
0000fff9 braille_dot_9               0000
0000fffa braille_dot_10              0000
0000fffb                             0000
0000fffc                             0000
0000fffd                             0000
0000fffe                             0000
0000ffff Delete                      007f
`

const keysymsFFFF = `00ffffff VoidSymbol                  0000
`

const keysyms10001 = `0100012c Ibreve                      012c
0100012d ibreve                      012d
0100012e                             0000
0100012f                             0000
01000130                             0000
01000131                             0000
01000132                             0000
01000133                             0000
01000134                             0000
01000135                             0000
01000136                             0000
01000137                             0000
01000138                             0000
01000139                             0000
0100013a                             0000
0100013b                             0000
0100013c                             0000
0100013d                             0000
0100013e                             0000
0100013f                             0000
01000140                             0000
01000141                             0000
01000142                             0000
01000143                             0000
01000144                             0000
01000145                             0000
01000146                             0000
01000147                             0000
01000148                             0000
01000149                             0000
0100014a                             0000
0100014b                             0000
0100014c                             0000
0100014d                             0000
0100014e                             0000
0100014f                             0000
01000150                             0000
01000151                             0000
01000152                             0000
01000153                             0000
01000154                             0000
01000155                             0000
01000156                             0000
01000157                             0000
01000158                             0000
01000159                             0000
0100015a                             0000
0100015b                             0000
0100015c                             0000
0100015d                             0000
0100015e                             0000
0100015f                             0000
01000160                             0000
01000161                             0000
01000162                             0000
01000163                             0000
01000164                             0000
01000165                             0000
01000166                             0000
01000167                             0000
01000168                             0000
01000169                             0000
0100016a                             0000
0100016b                             0000
0100016c                             0000
0100016d                             0000
0100016e                             0000
0100016f                             0000
01000170                             0000
01000171                             0000
01000172                             0000
01000173                             0000
01000174 Wcircumflex                 0174
01000175 wcircumflex                 0175
01000176 Ycircumflex                 0176
01000177 ycircumflex                 0177
01000178                             0000
01000179                             0000
0100017a                             0000
0100017b                             0000
0100017c                             0000
0100017d                             0000
0100017e                             0000
0100017f                             0000
01000180                             0000
01000181                             0000
01000182                             0000
01000183                             0000
01000184                             0000
01000185                             0000
01000186                             0000
01000187                             0000
01000188                             0000
01000189                             0000
0100018a                             0000
0100018b                             0000
0100018c                             0000
0100018d                             0000
0100018e                             0000
0100018f SCHWA                       018f
01000190                             0000
01000191                             0000
01000192                             0000
01000193                             0000
01000194                             0000
01000195                             0000
01000196                             0000
01000197                             0000
01000198                             0000
01000199                             0000
0100019a                             0000
0100019b                             0000
0100019c                             0000
0100019d                             0000
0100019e                             0000
0100019f Obarred                     019f
010001a0 Ohorn                       01a0
010001a1 ohorn                       01a1
010001a2                             0000
010001a3                             0000
010001a4                             0000
010001a5                             0000
010001a6                             0000
010001a7                             0000
010001a8                             0000
010001a9                             0000
010001aa                             0000
010001ab                             0000
010001ac                             0000
010001ad                             0000
010001ae                             0000
010001af Uhorn                       01af
010001b0 uhorn                       01b0
010001b1                             0000
010001b2                             0000
010001b3                             0000
010001b4                             0000
010001b5 Zstroke                     01b5
010001b6 zstroke                     01b6
010001b7 EZH                         01b7
010001b8                             0000
010001b9                             0000
010001ba                             0000
010001bb                             0000
010001bc                             0000
010001bd                             0000
010001be                             0000
010001bf                             0000
010001c0                             0000
010001c1                             0000
010001c2                             0000
010001c3                             0000
010001c4                             0000
010001c5                             0000
010001c6                             0000
010001c7                             0000
010001c8                             0000
010001c9                             0000
010001ca                             0000
010001cb                             0000
010001cc                             0000
010001cd                             0000
010001ce                             0000
010001cf                             0000
010001d0                             0000
010001d1 Ocaron                      01d1
010001d2 ocaron                      01d2
010001d3                             0000
010001d4                             0000
010001d5                             0000
010001d6                             0000
010001d7                             0000
010001d8                             0000
010001d9                             0000
010001da                             0000
010001db                             0000
010001dc                             0000
010001dd                             0000
010001de                             0000
010001df                             0000
010001e0                             0000
010001e1                             0000
010001e2                             0000
010001e3                             0000
010001e4                             0000
010001e5                             0000
010001e6 Gcaron                      01e6
010001e7 gcaron                      01e7
`

const keysyms10002 = `01000259 schwa                       0259
0100025a                             0000
0100025b                             0000
0100025c                             0000
0100025d                             0000
0100025e                             0000
0100025f                             0000
01000260                             0000
01000261                             0000
01000262                             0000
01000263                             0000
01000264                             0000
01000265                             0000
01000266                             0000
01000267                             0000
01000268                             0000
01000269                             0000
0100026a                             0000
0100026b                             0000
0100026c                             0000
0100026d                             0000
0100026e                             0000
0100026f                             0000
01000270                             0000
01000271                             0000
01000272                             0000
01000273                             0000
01000274                             0000
01000275 obarred                     0275
01000276                             0000
01000277                             0000
01000278                             0000
01000279                             0000
0100027a                             0000
0100027b                             0000
0100027c                             0000
0100027d                             0000
0100027e                             0000
0100027f                             0000
01000280                             0000
01000281                             0000
01000282                             0000
01000283                             0000
01000284                             0000
01000285                             0000
01000286                             0000
01000287                             0000
01000288                             0000
01000289                             0000
0100028a                             0000
0100028b                             0000
0100028c                             0000
0100028d                             0000
0100028e                             0000
0100028f                             0000
01000290                             0000
01000291                             0000
01000292 ezh                         0292
`

const keysyms10003 = `01000300 combining_grave             0300
01000301 combining_acute             0301
01000302                             0000
01000303 combining_tilde             0303
01000304                             0000
01000305                             0000
01000306                             0000
01000307                             0000
01000308                             0000
01000309 combining_hook              0309
0100030a                             0000
0100030b                             0000
0100030c                             0000
0100030d                             0000
0100030e                             0000
0100030f                             0000
01000310                             0000
01000311                             0000
01000312                             0000
01000313                             0000
01000314                             0000
01000315                             0000
01000316                             0000
01000317                             0000
01000318                             0000
01000319                             0000
0100031a                             0000
0100031b                             0000
0100031c                             0000
0100031d                             0000
0100031e                             0000
0100031f                             0000
01000320                             0000
01000321                             0000
01000322                             0000
01000323 combining_belowdot          0323
`

const keysyms10004 = `01000492 Cyrillic_GHE_bar            0492
01000493 Cyrillic_ghe_bar            0493
01000494                             0000
01000495                             0000
01000496 Cyrillic_ZHE_descender      0496
01000497 Cyrillic_zhe_descender      0497
01000498                             0000
01000499                             0000
0100049a Cyrillic_KA_descender       049a
0100049b Cyrillic_ka_descender       049b
0100049c Cyrillic_KA_vertstroke      049c
0100049d Cyrillic_ka_vertstroke      049d
0100049e                             0000
0100049f                             0000
010004a0                             0000
010004a1                             0000
010004a2 Cyrillic_EN_descender       04a2
010004a3 Cyrillic_en_descender       04a3
010004a4                             0000
010004a5                             0000
010004a6                             0000
010004a7                             0000
010004a8                             0000
010004a9                             0000
010004aa                             0000
010004ab                             0000
010004ac                             0000
010004ad                             0000
010004ae Cyrillic_U_straight         04ae
010004af Cyrillic_u_straight         04af
010004b0 Cyrillic_U_straight_bar     04b0
010004b1 Cyrillic_u_straight_bar     04b1
010004b2 Cyrillic_HA_descender       04b2
010004b3 Cyrillic_ha_descender       04b3
010004b4                             0000
010004b5                             0000
010004b6 Cyrillic_CHE_descender      04b6
010004b7 Cyrillic_che_descender      04b7
010004b8 Cyrillic_CHE_vertstroke     04b8
010004b9 Cyrillic_che_vertstroke     04b9
010004ba Cyrillic_SHHA               04ba
010004bb Cyrillic_shha               04bb
010004bc                             0000
010004bd                             0000
010004be                             0000
010004bf                             0000
010004c0                             0000
010004c1                             0000
010004c2                             0000
010004c3                             0000
010004c4                             0000
010004c5                             0000
010004c6                             0000
010004c7                             0000
010004c8                             0000
010004c9                             0000
010004ca                             0000
010004cb                             0000
010004cc                             0000
010004cd                             0000
010004ce                             0000
010004cf                             0000
010004d0                             0000
010004d1                             0000
010004d2                             0000
010004d3                             0000
010004d4                             0000
010004d5                             0000
010004d6                             0000
010004d7                             0000
010004d8 Cyrillic_SCHWA              04d8
010004d9 Cyrillic_schwa              04d9
010004da                             0000
010004db                             0000
010004dc                             0000
010004dd                             0000
010004de                             0000
010004df                             0000
010004e0                             0000
010004e1                             0000
010004e2 Cyrillic_I_macron           04e2
010004e3 Cyrillic_i_macron           04e3
010004e4                             0000
010004e5                             0000
010004e6                             0000
010004e7                             0000
010004e8 Cyrillic_O_bar              04e8
010004e9 Cyrillic_o_bar              04e9
010004ea                             0000
010004eb                             0000
010004ec                             0000
010004ed                             0000
010004ee Cyrillic_U_macron           04ee
010004ef Cyrillic_u_macron           04ef
`

const keysyms10005 = `01000531 Armenian_AYB                0531
01000532 Armenian_BEN                0532
01000533 Armenian_GIM                0533
01000534 Armenian_DA                 0534
01000535 Armenian_YECH               0535
01000536 Armenian_ZA                 0536
01000537 Armenian_E                  0537
01000538 Armenian_AT                 0538
01000539 Armenian_TO                 0539
0100053a Armenian_ZHE                053a
0100053b Armenian_INI                053b
0100053c Armenian_LYUN               053c
0100053d Armenian_KHE                053d
0100053e Armenian_TSA                053e
0100053f Armenian_KEN                053f
01000540 Armenian_HO                 0540
01000541 Armenian_DZA                0541
01000542 Armenian_GHAT               0542
01000543 Armenian_TCHE               0543
01000544 Armenian_MEN                0544
01000545 Armenian_HI                 0545
01000546 Armenian_NU                 0546
01000547 Armenian_SHA                0547
01000548 Armenian_VO                 0548
01000549 Armenian_CHA                0549
0100054a Armenian_PE                 054a
0100054b Armenian_JE                 054b
0100054c Armenian_RA                 054c
0100054d Armenian_SE                 054d
0100054e Armenian_VEV                054e
0100054f Armenian_TYUN               054f
01000550 Armenian_RE                 0550
01000551 Armenian_TSO                0551
01000552 Armenian_VYUN               0552
01000553 Armenian_PYUR               0553
01000554 Armenian_KE                 0554
01000555 Armenian_O                  0555
01000556 Armenian_FE                 0556
01000557                             0000
01000558                             0000
01000559                             0000
0100055a Armenian_apostrophe         055a
0100055b Armenian_accent             055b
0100055c Armenian_exclam             055c
0100055d Armenian_separation_mark    055d
0100055e Armenian_question           055e
0100055f                             0000
01000560                             0000
01000561 Armenian_ayb                0561
01000562 Armenian_ben                0562
01000563 Armenian_gim                0563
01000564 Armenian_da                 0564
01000565 Armenian_yech               0565
01000566 Armenian_za                 0566
01000567 Armenian_e                  0567
01000568 Armenian_at                 0568
01000569 Armenian_to                 0569
0100056a Armenian_zhe                056a
0100056b Armenian_ini                056b
0100056c Armenian_lyun               056c
0100056d Armenian_khe                056d
0100056e Armenian_tsa                056e
0100056f Armenian_ken                056f
01000570 Armenian_ho                 0570
01000571 Armenian_dza                0571
01000572 Armenian_ghat               0572
01000573 Armenian_tche               0573
01000574 Armenian_men                0574
01000575 Armenian_hi                 0575
01000576 Armenian_nu                 0576
01000577 Armenian_sha                0577
01000578 Armenian_vo                 0578
01000579 Armenian_cha                0579
0100057a Armenian_pe                 057a
0100057b Armenian_je                 057b
0100057c Armenian_ra                 057c
0100057d Armenian_se                 057d
0100057e Armenian_vev                057e
0100057f Armenian_tyun               057f
01000580 Armenian_re                 0580
01000581 Armenian_tso                0581
01000582 Armenian_vyun               0582
01000583 Armenian_pyur               0583
01000584 Armenian_ke                 0584
01000585 Armenian_o                  0585
01000586 Armenian_fe                 0586
01000587 Armenian_ligature_ew        0587
01000588                             0000
01000589 Armenian_full_stop          0589
0100058a Armenian_hyphen             058a
`

const keysyms10006 = `01000653 Arabic_madda_above          0653
01000654 Arabic_hamza_above          0654
01000655 Arabic_hamza_below          0655
01000656                             0000
01000657                             0000
01000658                             0000
01000659                             0000
0100065a                             0000
0100065b                             0000
0100065c                             0000
0100065d                             0000
0100065e                             0000
0100065f                             0000
01000660 Arabic_0                    0660
01000661 Arabic_1                    0661
01000662 Arabic_2                    0662
01000663 Arabic_3                    0663
01000664 Arabic_4                    0664
01000665 Arabic_5                    0665
01000666 Arabic_6                    0666
01000667 Arabic_7                    0667
01000668 Arabic_8                    0668
01000669 Arabic_9                    0669
0100066a Arabic_percent              066a
0100066b                             0000
0100066c                             0000
0100066d                             0000
0100066e                             0000
0100066f                             0000
01000670 Arabic_superscript_alef     0670
01000671                             0000
01000672                             0000
01000673                             0000
01000674                             0000
01000675                             0000
01000676                             0000
01000677                             0000
01000678                             0000
01000679 Arabic_tteh                 0679
0100067a                             0000
0100067b                             0000
0100067c                             0000
0100067d                             0000
0100067e Arabic_peh                  067e
0100067f                             0000
01000680                             0000
01000681                             0000
01000682                             0000
01000683                             0000
01000684                             0000
01000685                             0000
01000686 Arabic_tcheh                0686
01000687                             0000
01000688 Arabic_ddal                 0688
01000689                             0000
0100068a                             0000
0100068b                             0000
0100068c                             0000
0100068d                             0000
0100068e                             0000
0100068f                             0000
01000690                             0000
01000691 Arabic_rreh                 0691
01000692                             0000
01000693                             0000
01000694                             0000
01000695                             0000
01000696                             0000
01000697                             0000
01000698 Arabic_jeh                  0698
01000699                             0000
0100069a                             0000
0100069b                             0000
0100069c                             0000
0100069d                             0000
0100069e                             0000
0100069f                             0000
010006a0                             0000
010006a1                             0000
010006a2                             0000
010006a3                             0000
010006a4 Arabic_veh                  06a4
010006a5                             0000
010006a6                             0000
010006a7                             0000
010006a8                             0000
010006a9 Arabic_keheh                06a9
010006aa                             0000
010006ab                             0000
010006ac                             0000
010006ad                             0000
010006ae                             0000
010006af Arabic_gaf                  06af
010006b0                             0000
010006b1                             0000
010006b2                             0000
010006b3                             0000
010006b4                             0000
010006b5                             0000
010006b6                             0000
010006b7                             0000
010006b8                             0000
010006b9                             0000
010006ba Arabic_noon_ghunna          06ba
010006bb                             0000
010006bc                             0000
010006bd                             0000
010006be Arabic_heh_doachashmee      06be
010006bf                             0000
010006c0                             0000
010006c1 Arabic_heh_goal             06c1
010006c2                             0000
010006c3                             0000
010006c4                             0000
010006c5                             0000
010006c6                             0000
010006c7                             0000
010006c8                             0000
010006c9                             0000
010006ca                             0000
010006cb                             0000
010006cc Farsi_yeh                   06cc
010006cd                             0000
010006ce                             0000
010006cf                             0000
010006d0                             0000
010006d1                             0000
010006d2 Arabic_yeh_baree            06d2
010006d3                             0000
010006d4 Arabic_fullstop             06d4
010006d5                             0000
010006d6                             0000
010006d7                             0000
010006d8                             0000
010006d9                             0000
010006da                             0000
010006db                             0000
010006dc                             0000
010006dd                             0000
010006de                             0000
010006df                             0000
010006e0                             0000
010006e1                             0000
010006e2                             0000
010006e3                             0000
010006e4                             0000
010006e5                             0000
010006e6                             0000
010006e7                             0000
010006e8                             0000
010006e9                             0000
010006ea                             0000
010006eb                             0000
010006ec                             0000
010006ed                             0000
010006ee                             0000
010006ef                             0000
010006f0 Farsi_0                     06f0
010006f1 Farsi_1                     06f1
010006f2 Farsi_2                     06f2
010006f3 Farsi_3                     06f3
010006f4 Farsi_4                     06f4
010006f5 Farsi_5                     06f5
010006f6 Farsi_6                     06f6
010006f7 Farsi_7                     06f7
010006f8 Farsi_8                     06f8
010006f9 Farsi_9                     06f9
`

const keysyms1000D = `01000d82 Sinh_ng                     0d82
01000d83 Sinh_h2                     0d83
01000d84                             0000
01000d85 Sinh_a                      0d85
01000d86 Sinh_aa                     0d86
01000d87 Sinh_ae                     0d87
01000d88 Sinh_aee                    0d88
01000d89 Sinh_i                      0d89
01000d8a Sinh_ii                     0d8a
01000d8b Sinh_u                      0d8b
01000d8c Sinh_uu                     0d8c
01000d8d Sinh_ri                     0d8d
01000d8e Sinh_rii                    0d8e
01000d8f Sinh_lu                     0d8f
01000d90 Sinh_luu                    0d90
01000d91 Sinh_e                      0d91
01000d92 Sinh_ee                     0d92
01000d93 Sinh_ai                     0d93
01000d94 Sinh_o                      0d94
01000d95 Sinh_oo                     0d95
01000d96 Sinh_au                     0d96
01000d97                             0000
01000d98                             0000
01000d99                             0000
01000d9a Sinh_ka                     0d9a
01000d9b Sinh_kha                    0d9b
01000d9c Sinh_ga                     0d9c
01000d9d Sinh_gha                    0d9d
01000d9e Sinh_ng2                    0d9e
01000d9f Sinh_nga                    0d9f
01000da0 Sinh_ca                     0da0
01000da1 Sinh_cha                    0da1
01000da2 Sinh_ja                     0da2
01000da3 Sinh_jha                    0da3
01000da4 Sinh_nya                    0da4
01000da5 Sinh_jnya                   0da5
01000da6 Sinh_nja                    0da6
01000da7 Sinh_tta                    0da7
01000da8 Sinh_ttha                   0da8
01000da9 Sinh_dda                    0da9
01000daa Sinh_ddha                   0daa
01000dab Sinh_nna                    0dab
01000dac Sinh_ndda                   0dac
01000dad Sinh_tha                    0dad
01000dae Sinh_thha                   0dae
01000daf Sinh_dha                    0daf
01000db0 Sinh_dhha                   0db0
01000db1 Sinh_na                     0db1
01000db2                             0000
01000db3 Sinh_ndha                   0db3
01000db4 Sinh_pa                     0db4
01000db5 Sinh_pha                    0db5
01000db6 Sinh_ba                     0db6
01000db7 Sinh_bha                    0db7
01000db8 Sinh_ma                     0db8
01000db9 Sinh_mba                    0db9
01000dba Sinh_ya                     0dba
01000dbb Sinh_ra                     0dbb
01000dbc                             0000
01000dbd Sinh_la                     0dbd
01000dbe                             0000
01000dbf                             0000
01000dc0 Sinh_va                     0dc0
01000dc1 Sinh_sha                    0dc1
01000dc2 Sinh_ssha                   0dc2
01000dc3 Sinh_sa                     0dc3
01000dc4 Sinh_ha                     0dc4
01000dc5 Sinh_lla                    0dc5
01000dc6 Sinh_fa                     0dc6
01000dc7                             0000
01000dc8                             0000
01000dc9                             0000
01000dca Sinh_al                     0dca
01000dcb                             0000
01000dcc                             0000
01000dcd                             0000
01000dce                             0000
01000dcf Sinh_aa2                    0dcf
01000dd0 Sinh_ae2                    0dd0
01000dd1 Sinh_aee2                   0dd1
01000dd2 Sinh_i2                     0dd2
01000dd3 Sinh_ii2                    0dd3
01000dd4 Sinh_u2                     0dd4
01000dd5                             0000
01000dd6 Sinh_uu2                    0dd6
01000dd7                             0000
01000dd8 Sinh_ru2                    0dd8
01000dd9 Sinh_e2                     0dd9
01000dda Sinh_ee2                    0dda
01000ddb Sinh_ai2                    0ddb
01000ddc Sinh_o2                     0ddc
01000ddd Sinh_oo2                    0ddd
01000dde Sinh_au2                    0dde
01000ddf Sinh_lu2                    0ddf
01000de0                             0000
01000de1                             0000
01000de2                             0000
01000de3                             0000
01000de4                             0000
01000de5                             0000
01000de6                             0000
01000de7                             0000
01000de8                             0000
01000de9                             0000
01000dea                             0000
01000deb                             0000
01000dec                             0000
01000ded                             0000
01000dee                             0000
01000def                             0000
01000df0                             0000
01000df1                             0000
01000df2 Sinh_ruu2                   0df2
01000df3 Sinh_luu2                   0df3
01000df4 Sinh_kunddaliya             0df4
`

const keysyms10010 = `010010d0 Georgian_an                 10d0
010010d1 Georgian_ban                10d1
010010d2 Georgian_gan                10d2
010010d3 Georgian_don                10d3
010010d4 Georgian_en                 10d4
010010d5 Georgian_vin                10d5
010010d6 Georgian_zen                10d6
010010d7 Georgian_tan                10d7
010010d8 Georgian_in                 10d8
010010d9 Georgian_kan                10d9
010010da Georgian_las                10da
010010db Georgian_man                10db
010010dc Georgian_nar                10dc
010010dd Georgian_on                 10dd
010010de Georgian_par                10de
010010df Georgian_zhar               10df
010010e0 Georgian_rae                10e0
010010e1 Georgian_san                10e1
010010e2 Georgian_tar                10e2
010010e3 Georgian_un                 10e3
010010e4 Georgian_phar               10e4
010010e5 Georgian_khar               10e5
010010e6 Georgian_ghan               10e6
010010e7 Georgian_qar                10e7
010010e8 Georgian_shin               10e8
010010e9 Georgian_chin               10e9
010010ea Georgian_can                10ea
010010eb Georgian_jil                10eb
010010ec Georgian_cil                10ec
010010ed Georgian_char               10ed
010010ee Georgian_xan                10ee
010010ef Georgian_jhan               10ef
010010f0 Georgian_hae                10f0
010010f1 Georgian_he                 10f1
010010f2 Georgian_hie                10f2
010010f3 Georgian_we                 10f3
010010f4 Georgian_har                10f4
010010f5 Georgian_hoe                10f5
010010f6 Georgian_fi                 10f6
`

const keysyms1001E = `01001e02 Babovedot                   1e02
01001e03 babovedot                   1e03
01001e04                             0000
01001e05                             0000
01001e06                             0000
01001e07                             0000
01001e08                             0000
01001e09                             0000
01001e0a Dabovedot                   1e0a
01001e0b dabovedot                   1e0b
01001e0c                             0000
01001e0d                             0000
01001e0e                             0000
01001e0f                             0000
01001e10                             0000
01001e11                             0000
01001e12                             0000
01001e13                             0000
01001e14                             0000
01001e15                             0000
01001e16                             0000
01001e17                             0000
01001e18                             0000
01001e19                             0000
01001e1a                             0000
01001e1b                             0000
01001e1c                             0000
01001e1d                             0000
01001e1e Fabovedot                   1e1e
01001e1f fabovedot                   1e1f
01001e20                             0000
01001e21                             0000
01001e22                             0000
01001e23                             0000
01001e24                             0000
01001e25                             0000
01001e26                             0000
01001e27                             0000
01001e28                             0000
01001e29                             0000
01001e2a                             0000
01001e2b                             0000
01001e2c                             0000
01001e2d                             0000
01001e2e                             0000
01001e2f                             0000
01001e30                             0000
01001e31                             0000
01001e32                             0000
01001e33                             0000
01001e34                             0000
01001e35                             0000
01001e36 Lbelowdot                   1e36
01001e37 lbelowdot                   1e37
01001e38                             0000
01001e39                             0000
01001e3a                             0000
01001e3b                             0000
01001e3c                             0000
01001e3d                             0000
01001e3e                             0000
01001e3f                             0000
01001e40 Mabovedot                   1e40
01001e41 mabovedot                   1e41
01001e42                             0000
01001e43                             0000
01001e44                             0000
01001e45                             0000
01001e46                             0000
01001e47                             0000
01001e48                             0000
01001e49                             0000
01001e4a                             0000
01001e4b                             0000
01001e4c                             0000
01001e4d                             0000
01001e4e                             0000
01001e4f                             0000
01001e50                             0000
01001e51                             0000
01001e52                             0000
01001e53                             0000
01001e54                             0000
01001e55                             0000
01001e56 Pabovedot                   1e56
01001e57 pabovedot                   1e57
01001e58                             0000
01001e59                             0000
01001e5a                             0000
01001e5b                             0000
01001e5c                             0000
01001e5d                             0000
01001e5e                             0000
01001e5f                             0000
01001e60 Sabovedot                   1e60
01001e61 sabovedot                   1e61
01001e62                             0000
01001e63                             0000
01001e64                             0000
01001e65                             0000
01001e66                             0000
01001e67                             0000
01001e68                             0000
01001e69                             0000
01001e6a Tabovedot                   1e6a
01001e6b tabovedot                   1e6b
01001e6c                             0000
01001e6d                             0000
01001e6e                             0000
01001e6f                             0000
01001e70                             0000
01001e71                             0000
01001e72                             0000
01001e73                             0000
01001e74                             0000
01001e75                             0000
01001e76                             0000
01001e77                             0000
01001e78                             0000
01001e79                             0000
01001e7a                             0000
01001e7b                             0000
01001e7c                             0000
01001e7d                             0000
01001e7e                             0000
01001e7f                             0000
01001e80 Wgrave                      1e80
01001e81 wgrave                      1e81
01001e82 Wacute                      1e82
01001e83 wacute                      1e83
01001e84 Wdiaeresis                  1e84
01001e85 wdiaeresis                  1e85
01001e86                             0000
01001e87                             0000
01001e88                             0000
01001e89                             0000
01001e8a Xabovedot                   1e8a
01001e8b xabovedot                   1e8b
01001e8c                             0000
01001e8d                             0000
01001e8e                             0000
01001e8f                             0000
01001e90                             0000
01001e91                             0000
01001e92                             0000
01001e93                             0000
01001e94                             0000
01001e95                             0000
01001e96                             0000
01001e97                             0000
01001e98                             0000
01001e99                             0000
01001e9a                             0000
01001e9b                             0000
01001e9c                             0000
01001e9d                             0000
01001e9e SSHARP                      1e9e
01001e9f                             0000
01001ea0 Abelowdot                   1ea0
01001ea1 abelowdot                   1ea1
01001ea2 Ahook                       1ea2
01001ea3 ahook                       1ea3
01001ea4 Acircumflexacute            1ea4
01001ea5 acircumflexacute            1ea5
01001ea6 Acircumflexgrave            1ea6
01001ea7 acircumflexgrave            1ea7
01001ea8 Acircumflexhook             1ea8
01001ea9 acircumflexhook             1ea9
01001eaa Acircumflextilde            1eaa
01001eab acircumflextilde            1eab
01001eac Acircumflexbelowdot         1eac
01001ead acircumflexbelowdot         1ead
01001eae Abreveacute                 1eae
01001eaf abreveacute                 1eaf
01001eb0 Abrevegrave                 1eb0
01001eb1 abrevegrave                 1eb1
01001eb2 Abrevehook                  1eb2
01001eb3 abrevehook                  1eb3
01001eb4 Abrevetilde                 1eb4
01001eb5 abrevetilde                 1eb5
01001eb6 Abrevebelowdot              1eb6
01001eb7 abrevebelowdot              1eb7
01001eb8 Ebelowdot                   1eb8
01001eb9 ebelowdot                   1eb9
01001eba Ehook                       1eba
01001ebb ehook                       1ebb
01001ebc Etilde                      1ebc
01001ebd etilde                      1ebd
01001ebe Ecircumflexacute            1ebe
01001ebf ecircumflexacute            1ebf
01001ec0 Ecircumflexgrave            1ec0
01001ec1 ecircumflexgrave            1ec1
01001ec2 Ecircumflexhook             1ec2
01001ec3 ecircumflexhook             1ec3
01001ec4 Ecircumflextilde            1ec4
01001ec5 ecircumflextilde            1ec5
01001ec6 Ecircumflexbelowdot         1ec6
01001ec7 ecircumflexbelowdot         1ec7
01001ec8 Ihook                       1ec8
01001ec9 ihook                       1ec9
01001eca Ibelowdot                   1eca
01001ecb ibelowdot                   1ecb
01001ecc Obelowdot                   1ecc
01001ecd obelowdot                   1ecd
01001ece Ohook                       1ece
01001ecf ohook                       1ecf
01001ed0 Ocircumflexacute            1ed0
01001ed1 ocircumflexacute            1ed1
01001ed2 Ocircumflexgrave            1ed2
01001ed3 ocircumflexgrave            1ed3
01001ed4 Ocircumflexhook             1ed4
01001ed5 ocircumflexhook             1ed5
01001ed6 Ocircumflextilde            1ed6
01001ed7 ocircumflextilde            1ed7
01001ed8 Ocircumflexbelowdot         1ed8
01001ed9 ocircumflexbelowdot         1ed9
01001eda Ohornacute                  1eda
01001edb ohornacute                  1edb
01001edc Ohorngrave                  1edc
01001edd ohorngrave                  1edd
01001ede Ohornhook                   1ede
01001edf ohornhook                   1edf
01001ee0 Ohorntilde                  1ee0
01001ee1 ohorntilde                  1ee1
01001ee2 Ohornbelowdot               1ee2
01001ee3 ohornbelowdot               1ee3
01001ee4 Ubelowdot                   1ee4
01001ee5 ubelowdot                   1ee5
01001ee6 Uhook                       1ee6
01001ee7 uhook                       1ee7
01001ee8 Uhornacute                  1ee8
01001ee9 uhornacute                  1ee9
01001eea Uhorngrave                  1eea
01001eeb uhorngrave                  1eeb
01001eec Uhornhook                   1eec
01001eed uhornhook                   1eed
01001eee Uhorntilde                  1eee
01001eef uhorntilde                  1eef
01001ef0 Uhornbelowdot               1ef0
01001ef1 uhornbelowdot               1ef1
01001ef2 Ygrave                      1ef2
01001ef3 ygrave                      1ef3
01001ef4 Ybelowdot                   1ef4
01001ef5 ybelowdot                   1ef5
01001ef6 Yhook                       1ef6
01001ef7 yhook                       1ef7
01001ef8 Ytilde                      1ef8
01001ef9 ytilde                      1ef9
`

const keysyms10020 = `01002039 leftsingleanglequotemark    2039
0100203a rightsingleanglequotemark   203a
0100203b                             0000
0100203c                             0000
0100203d                             0000
0100203e                             0000
0100203f                             0000
01002040                             0000
01002041                             0000
01002042                             0000
01002043                             0000
01002044                             0000
01002045                             0000
01002046                             0000
01002047                             0000
01002048                             0000
01002049                             0000
0100204a                             0000
0100204b                             0000
0100204c                             0000
0100204d                             0000
0100204e                             0000
0100204f                             0000
01002050                             0000
01002051                             0000
01002052                             0000
01002053                             0000
01002054                             0000
01002055                             0000
01002056                             0000
01002057                             0000
01002058                             0000
01002059                             0000
0100205a                             0000
0100205b                             0000
0100205c                             0000
0100205d                             0000
0100205e                             0000
0100205f                             0000
01002060                             0000
01002061                             0000
01002062                             0000
01002063                             0000
01002064                             0000
01002065                             0000
01002066                             0000
01002067                             0000
01002068                             0000
01002069                             0000
0100206a                             0000
0100206b                             0000
0100206c                             0000
0100206d                             0000
0100206e                             0000
0100206f                             0000
01002070 zerosuperior                2070
01002071                             0000
01002072                             0000
01002073                             0000
01002074 foursuperior                2074
01002075 fivesuperior                2075
01002076 sixsuperior                 2076
01002077 sevensuperior               2077
01002078 eightsuperior               2078
01002079 ninesuperior                2079
0100207a                             0000
0100207b                             0000
0100207c                             0000
0100207d                             0000
0100207e                             0000
0100207f                             0000
01002080 zerosubscript               2080
01002081 onesubscript                2081
01002082 twosubscript                2082
01002083 threesubscript              2083
01002084 foursubscript               2084
01002085 fivesubscript               2085
01002086 sixsubscript                2086
01002087 sevensubscript              2087
01002088 eightsubscript              2088
01002089 ninesubscript               2089
0100208a                             0000
0100208b                             0000
0100208c                             0000
0100208d                             0000
0100208e                             0000
0100208f                             0000
01002090                             0000
01002091                             0000
01002092                             0000
01002093                             0000
01002094                             0000
01002095                             0000
01002096                             0000
01002097                             0000
01002098                             0000
01002099                             0000
0100209a                             0000
0100209b                             0000
0100209c                             0000
0100209d                             0000
0100209e                             0000
0100209f                             0000
010020a0 EcuSign                     20a0
010020a1 ColonSign                   20a1
010020a2 CruzeiroSign                20a2
010020a3 FFrancSign                  20a3
010020a4 LiraSign                    20a4
010020a5 MillSign                    20a5
010020a6 NairaSign                   20a6
010020a7 PesetaSign                  20a7
010020a8 RupeeSign                   20a8
010020a9 WonSign                     20a9
010020aa NewSheqelSign               20aa
010020ab DongSign                    20ab
`

const keysyms10022 = `01002202 partdifferential            2202
01002203                             0000
01002204                             0000
01002205 emptyset                    2205
01002206                             0000
01002207                             0000
01002208 elementof                   2208
01002209 notelementof                2209
0100220a                             0000
0100220b containsas                  220b
0100220c                             0000
0100220d                             0000
0100220e                             0000
0100220f                             0000
01002210                             0000
01002211                             0000
01002212                             0000
01002213                             0000
01002214                             0000
01002215                             0000
01002216                             0000
01002217                             0000
01002218                             0000
01002219                             0000
0100221a squareroot                  221a
0100221b cuberoot                    221b
0100221c fourthroot                  221c
0100221d                             0000
0100221e                             0000
0100221f                             0000
01002220                             0000
01002221                             0000
01002222                             0000
01002223                             0000
01002224                             0000
01002225                             0000
01002226                             0000
01002227                             0000
01002228                             0000
01002229                             0000
0100222a                             0000
0100222b                             0000
0100222c dintegral                   222c
0100222d tintegral                   222d
0100222e                             0000
0100222f                             0000
01002230                             0000
01002231                             0000
01002232                             0000
01002233                             0000
01002234                             0000
01002235 because                     2235
01002236                             0000
01002237                             0000
01002238                             0000
01002239                             0000
0100223a                             0000
0100223b                             0000
0100223c                             0000
0100223d                             0000
0100223e                             0000
0100223f                             0000
01002240                             0000
01002241                             0000
01002242                             0000
01002243                             0000
01002244                             0000
01002245                             0000
01002246                             0000
01002247 notapproxeq                 2247
01002248 approxeq                    2248
01002249                             0000
0100224a                             0000
0100224b                             0000
0100224c                             0000
0100224d                             0000
0100224e                             0000
0100224f                             0000
01002250                             0000
01002251                             0000
01002252                             0000
01002253                             0000
01002254                             0000
01002255                             0000
01002256                             0000
01002257                             0000
01002258                             0000
01002259                             0000
0100225a                             0000
0100225b                             0000
0100225c                             0000
0100225d                             0000
0100225e                             0000
0100225f                             0000
01002260                             0000
01002261                             0000
01002262 notidentical                2262
01002263 stricteq                    2263
`

const keysyms10028 = `01002800 braille_blank               2800
01002801 braille_dots_1              2801
01002802 braille_dots_2              2802
01002803 braille_dots_12             2803
01002804 braille_dots_3              2804
01002805 braille_dots_13             2805
01002806 braille_dots_23             2806
01002807 braille_dots_123            2807
01002808 braille_dots_4              2808
01002809 braille_dots_14             2809
0100280a braille_dots_24             280a
0100280b braille_dots_124            280b
0100280c braille_dots_34             280c
0100280d braille_dots_134            280d
0100280e braille_dots_234            280e
0100280f braille_dots_1234           280f
01002810 braille_dots_5              2810
01002811 braille_dots_15             2811
01002812 braille_dots_25             2812
01002813 braille_dots_125            2813
01002814 braille_dots_35             2814
01002815 braille_dots_135            2815
01002816 braille_dots_235            2816
01002817 braille_dots_1235           2817
01002818 braille_dots_45             2818
01002819 braille_dots_145            2819
0100281a braille_dots_245            281a
0100281b braille_dots_1245           281b
0100281c braille_dots_345            281c
0100281d braille_dots_1345           281d
0100281e braille_dots_2345           281e
0100281f braille_dots_12345          281f
01002820 braille_dots_6              2820
01002821 braille_dots_16             2821
01002822 braille_dots_26             2822
01002823 braille_dots_126            2823
01002824 braille_dots_36             2824
01002825 braille_dots_136            2825
01002826 braille_dots_236            2826
01002827 braille_dots_1236           2827
01002828 braille_dots_46             2828
01002829 braille_dots_146            2829
0100282a braille_dots_246            282a
0100282b braille_dots_1246           282b
0100282c braille_dots_346            282c
0100282d braille_dots_1346           282d
0100282e braille_dots_2346           282e
0100282f braille_dots_12346          282f
01002830 braille_dots_56             2830
01002831 braille_dots_156            2831
01002832 braille_dots_256            2832
01002833 braille_dots_1256           2833
01002834 braille_dots_356            2834
01002835 braille_dots_1356           2835
01002836 braille_dots_2356           2836
01002837 braille_dots_12356          2837
01002838 braille_dots_456            2838
01002839 braille_dots_1456           2839
0100283a braille_dots_2456           283a
0100283b braille_dots_12456          283b
0100283c braille_dots_3456           283c
0100283d braille_dots_13456          283d
0100283e braille_dots_23456          283e
0100283f braille_dots_123456         283f
01002840 braille_dots_7              2840
01002841 braille_dots_17             2841
01002842 braille_dots_27             2842
01002843 braille_dots_127            2843
01002844 braille_dots_37             2844
01002845 braille_dots_137            2845
01002846 braille_dots_237            2846
01002847 braille_dots_1237           2847
01002848 braille_dots_47             2848
01002849 braille_dots_147            2849
0100284a braille_dots_247            284a
0100284b braille_dots_1247           284b
0100284c braille_dots_347            284c
0100284d braille_dots_1347           284d
0100284e braille_dots_2347           284e
0100284f braille_dots_12347          284f
01002850 braille_dots_57             2850
01002851 braille_dots_157            2851
01002852 braille_dots_257            2852
01002853 braille_dots_1257           2853
01002854 braille_dots_357            2854
01002855 braille_dots_1357           2855
01002856 braille_dots_2357           2856
01002857 braille_dots_12357          2857
01002858 braille_dots_457            2858
01002859 braille_dots_1457           2859
0100285a braille_dots_2457           285a
0100285b braille_dots_12457          285b
0100285c braille_dots_3457           285c
0100285d braille_dots_13457          285d
0100285e braille_dots_23457          285e
0100285f braille_dots_123457         285f
01002860 braille_dots_67             2860
01002861 braille_dots_167            2861
01002862 braille_dots_267            2862
01002863 braille_dots_1267           2863
01002864 braille_dots_367            2864
01002865 braille_dots_1367           2865
01002866 braille_dots_2367           2866
01002867 braille_dots_12367          2867
01002868 braille_dots_467            2868
01002869 braille_dots_1467           2869
0100286a braille_dots_2467           286a
0100286b braille_dots_12467          286b
0100286c braille_dots_3467           286c
0100286d braille_dots_13467          286d
0100286e braille_dots_23467          286e
0100286f braille_dots_123467         286f
01002870 braille_dots_567            2870
01002871 braille_dots_1567           2871
01002872 braille_dots_2567           2872
01002873 braille_dots_12567          2873
01002874 braille_dots_3567           2874
01002875 braille_dots_13567          2875
01002876 braille_dots_23567          2876
01002877 braille_dots_123567         2877
01002878 braille_dots_4567           2878
01002879 braille_dots_14567          2879
0100287a braille_dots_24567          287a
0100287b braille_dots_124567         287b
0100287c braille_dots_34567          287c
0100287d braille_dots_134567         287d
0100287e braille_dots_234567         287e
0100287f braille_dots_1234567        287f
01002880 braille_dots_8              2880
01002881 braille_dots_18             2881
01002882 braille_dots_28             2882
01002883 braille_dots_128            2883
01002884 braille_dots_38             2884
01002885 braille_dots_138            2885
01002886 braille_dots_238            2886
01002887 braille_dots_1238           2887
01002888 braille_dots_48             2888
01002889 braille_dots_148            2889
0100288a braille_dots_248            288a
0100288b braille_dots_1248           288b
0100288c braille_dots_348            288c
0100288d braille_dots_1348           288d
0100288e braille_dots_2348           288e
0100288f braille_dots_12348          288f
01002890 braille_dots_58             2890
01002891 braille_dots_158            2891
01002892 braille_dots_258            2892
01002893 braille_dots_1258           2893
01002894 braille_dots_358            2894
01002895 braille_dots_1358           2895
01002896 braille_dots_2358           2896
01002897 braille_dots_12358          2897
01002898 braille_dots_458            2898
01002899 braille_dots_1458           2899
0100289a braille_dots_2458           289a
0100289b braille_dots_12458          289b
0100289c braille_dots_3458           289c
0100289d braille_dots_13458          289d
0100289e braille_dots_23458          289e
0100289f braille_dots_123458         289f
010028a0 braille_dots_68             28a0
010028a1 braille_dots_168            28a1
010028a2 braille_dots_268            28a2
010028a3 braille_dots_1268           28a3
010028a4 braille_dots_368            28a4
010028a5 braille_dots_1368           28a5
010028a6 braille_dots_2368           28a6
010028a7 braille_dots_12368          28a7
010028a8 braille_dots_468            28a8
010028a9 braille_dots_1468           28a9
010028aa braille_dots_2468           28aa
010028ab braille_dots_12468          28ab
010028ac braille_dots_3468           28ac
010028ad braille_dots_13468          28ad
010028ae braille_dots_23468          28ae
010028af braille_dots_123468         28af
010028b0 braille_dots_568            28b0
010028b1 braille_dots_1568           28b1
010028b2 braille_dots_2568           28b2
010028b3 braille_dots_12568          28b3
010028b4 braille_dots_3568           28b4
010028b5 braille_dots_13568          28b5
010028b6 braille_dots_23568          28b6
010028b7 braille_dots_123568         28b7
010028b8 braille_dots_4568           28b8
010028b9 braille_dots_14568          28b9
010028ba braille_dots_24568          28ba
010028bb braille_dots_124568         28bb
010028bc braille_dots_34568          28bc
010028bd braille_dots_134568         28bd
010028be braille_dots_234568         28be
010028bf braille_dots_1234568        28bf
010028c0 braille_dots_78             28c0
010028c1 braille_dots_178            28c1
010028c2 braille_dots_278            28c2
010028c3 braille_dots_1278           28c3
010028c4 braille_dots_378            28c4
010028c5 braille_dots_1378           28c5
010028c6 braille_dots_2378           28c6
010028c7 braille_dots_12378          28c7
010028c8 braille_dots_478            28c8
010028c9 braille_dots_1478           28c9
010028ca braille_dots_2478           28ca
010028cb braille_dots_12478          28cb
010028cc braille_dots_3478           28cc
010028cd braille_dots_13478          28cd
010028ce braille_dots_23478          28ce
010028cf braille_dots_123478         28cf
010028d0 braille_dots_578            28d0
010028d1 braille_dots_1578           28d1
010028d2 braille_dots_2578           28d2
010028d3 braille_dots_12578          28d3
010028d4 braille_dots_3578           28d4
010028d5 braille_dots_13578          28d5
010028d6 braille_dots_23578          28d6
010028d7 braille_dots_123578         28d7
010028d8 braille_dots_4578           28d8
010028d9 braille_dots_14578          28d9
010028da braille_dots_24578          28da
010028db braille_dots_124578         28db
010028dc braille_dots_34578          28dc
010028dd braille_dots_134578         28dd
010028de braille_dots_234578         28de
010028df braille_dots_1234578        28df
010028e0 braille_dots_678            28e0
010028e1 braille_dots_1678           28e1
010028e2 braille_dots_2678           28e2
010028e3 braille_dots_12678          28e3
010028e4 braille_dots_3678           28e4
010028e5 braille_dots_13678          28e5
010028e6 braille_dots_23678          28e6
010028e7 braille_dots_123678         28e7
010028e8 braille_dots_4678           28e8
010028e9 braille_dots_14678          28e9
010028ea braille_dots_24678          28ea
010028eb braille_dots_124678         28eb
010028ec braille_dots_34678          28ec
010028ed braille_dots_134678         28ed
010028ee braille_dots_234678         28ee
010028ef braille_dots_1234678        28ef
010028f0 braille_dots_5678           28f0
010028f1 braille_dots_15678          28f1
010028f2 braille_dots_25678          28f2
010028f3 braille_dots_125678         28f3
010028f4 braille_dots_35678          28f4
010028f5 braille_dots_135678         28f5
010028f6 braille_dots_235678         28f6
010028f7 braille_dots_1235678        28f7
010028f8 braille_dots_45678          28f8
010028f9 braille_dots_145678         28f9
010028fa braille_dots_245678         28fa
010028fb braille_dots_1245678        28fb
010028fc braille_dots_345678         28fc
010028fd braille_dots_1345678        28fd
010028fe braille_dots_2345678        28fe
010028ff braille_dots_12345678       28ff
`

const keysyms1008FF = `1008ff02 XF86MonBrightnessUp         0000
1008ff03 XF86MonBrightnessDown       0000
1008ff04                             0000
1008ff05                             0000
1008ff06                             0000
1008ff07                             0000
1008ff08                             0000
1008ff09                             0000
1008ff0a                             0000
1008ff0b                             0000
1008ff0c                             0000
1008ff0d                             0000
1008ff0e                             0000
1008ff0f                             0000
1008ff10                             0000
1008ff11 XF86AudioLowerVolume        0000
1008ff12 XF86AudioMute               0000
1008ff13 XF86AudioRaiseVolume        0000
1008ff14 XF86AudioPlay               0000
1008ff15 XF86AudioStop               0000
1008ff16 XF86AudioPrev               0000
1008ff17 XF86AudioNext               0000
1008ff18                             0000
1008ff19 XF86Mail                    0000
1008ff1a                             0000
1008ff1b XF86Search                  0000
1008ff1c                             0000
1008ff1d XF86Calculator              0000
1008ff1e                             0000
1008ff1f                             0000
1008ff20                             0000
1008ff21                             0000
1008ff22                             0000
1008ff23                             0000
1008ff24                             0000
1008ff25                             0000
1008ff26 XF86Back                    0000
1008ff27 XF86Forward                 0000
1008ff28                             0000
1008ff29 XF86Refresh                 0000
1008ff2a XF86PowerOff                0000
1008ff2b XF86WakeUp                  0000
1008ff2c                             0000
1008ff2d                             0000
1008ff2e XF86WWW                     0000
1008ff2f XF86Sleep                   0000
1008ff30                             0000
1008ff31 XF86AudioPause              0000
1008ff32 XF86AudioMedia              0000
1008ff33                             0000
1008ff34                             0000
1008ff35                             0000
1008ff36                             0000
1008ff37                             0000
1008ff38                             0000
1008ff39                             0000
1008ff3a                             0000
1008ff3b                             0000
1008ff3c                             0000
1008ff3d                             0000
1008ff3e                             0000
1008ff3f                             0000
1008ff40                             0000
1008ff41                             0000
1008ff42                             0000
1008ff43                             0000
1008ff44                             0000
1008ff45                             0000
1008ff46                             0000
1008ff47                             0000
1008ff48                             0000
1008ff49                             0000
1008ff4a                             0000
1008ff4b                             0000
1008ff4c                             0000
1008ff4d                             0000
1008ff4e                             0000
1008ff4f                             0000
1008ff50                             0000
1008ff51                             0000
1008ff52                             0000
1008ff53                             0000
1008ff54                             0000
1008ff55                             0000
1008ff56 XF86Close                   0000
1008ff57 XF86Copy                    0000
1008ff58 XF86Cut                     0000
1008ff59                             0000
1008ff5a                             0000
1008ff5b                             0000
1008ff5c                             0000
1008ff5d                             0000
1008ff5e                             0000
1008ff5f                             0000
1008ff60                             0000
1008ff61                             0000
1008ff62                             0000
1008ff63                             0000
1008ff64                             0000
1008ff65                             0000
1008ff66                             0000
1008ff67                             0000
1008ff68                             0000
1008ff69                             0000
1008ff6a                             0000
1008ff6b XF86Open                    0000
1008ff6c                             0000
1008ff6d XF86Paste                   0000
1008ff6e                             0000
1008ff6f                             0000
1008ff70                             0000
1008ff71                             0000
1008ff72 XF86Reply                   0000
1008ff73 XF86Reload                  0000
1008ff74                             0000
1008ff75                             0000
1008ff76                             0000
1008ff77 XF86Save                    0000
1008ff78                             0000
1008ff79                             0000
1008ff7a                             0000
1008ff7b XF86Send                    0000
`
