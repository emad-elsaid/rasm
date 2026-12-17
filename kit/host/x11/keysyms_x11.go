//go:build linux

// Keysym names, legacy keysyms and keysym to text.
// SPDX-License-Identifier: GPL-3.0-or-later

package x11

import (
	"fmt"
	"strconv"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/jezek/xgb/xproto"
)

type legacyKeysym struct {
	name string
	r    rune
}

// legacyKeysyms covers the classic non-Latin keysyms and named media/dead keys.
var legacyKeysyms = map[xproto.Keysym]legacyKeysym{
	0x05c1:     {"Arabic_hamza", 0x0621},
	0x05c2:     {"Arabic_maddaonalef", 0x0622},
	0x05c3:     {"Arabic_hamzaonalef", 0x0623},
	0x05c4:     {"Arabic_hamzaonwaw", 0x0624},
	0x05c5:     {"Arabic_hamzaunderalef", 0x0625},
	0x05c6:     {"Arabic_hamzaonyeh", 0x0626},
	0x05c7:     {"Arabic_alef", 0x0627},
	0x05c8:     {"Arabic_beh", 0x0628},
	0x05c9:     {"Arabic_tehmarbuta", 0x0629},
	0x05ca:     {"Arabic_teh", 0x062a},
	0x05cb:     {"Arabic_theh", 0x062b},
	0x05cc:     {"Arabic_jeem", 0x062c},
	0x05cd:     {"Arabic_hah", 0x062d},
	0x05ce:     {"Arabic_khah", 0x062e},
	0x05cf:     {"Arabic_dal", 0x062f},
	0x05d0:     {"Arabic_thal", 0x0630},
	0x05d1:     {"Arabic_ra", 0x0631},
	0x05d2:     {"Arabic_zain", 0x0632},
	0x05d3:     {"Arabic_seen", 0x0633},
	0x05d4:     {"Arabic_sheen", 0x0634},
	0x05d5:     {"Arabic_sad", 0x0635},
	0x05d6:     {"Arabic_dad", 0x0636},
	0x05d7:     {"Arabic_tah", 0x0637},
	0x05d8:     {"Arabic_zah", 0x0638},
	0x05d9:     {"Arabic_ain", 0x0639},
	0x05da:     {"Arabic_ghain", 0x063a},
	0x05e0:     {"Arabic_tatweel", 0x0640},
	0x05e1:     {"Arabic_feh", 0x0641},
	0x05e2:     {"Arabic_qaf", 0x0642},
	0x05e3:     {"Arabic_kaf", 0x0643},
	0x05e4:     {"Arabic_lam", 0x0644},
	0x05e5:     {"Arabic_meem", 0x0645},
	0x05e6:     {"Arabic_noon", 0x0646},
	0x05e7:     {"Arabic_ha", 0x0647},
	0x05e8:     {"Arabic_waw", 0x0648},
	0x05e9:     {"Arabic_alefmaksura", 0x0649},
	0x05ea:     {"Arabic_yeh", 0x064a},
	0x05eb:     {"Arabic_fathatan", 0x064b},
	0x05ec:     {"Arabic_dammatan", 0x064c},
	0x05ed:     {"Arabic_kasratan", 0x064d},
	0x05ee:     {"Arabic_fatha", 0x064e},
	0x05ef:     {"Arabic_damma", 0x064f},
	0x05f0:     {"Arabic_kasra", 0x0650},
	0x05f1:     {"Arabic_shadda", 0x0651},
	0x05f2:     {"Arabic_sukun", 0x0652},
	0x06a3:     {"Cyrillic_io", 0x0451},
	0x06a8:     {"Cyrillic_je", 0x0458},
	0x06a9:     {"Cyrillic_lje", 0x0459},
	0x06aa:     {"Cyrillic_nje", 0x045a},
	0x06af:     {"Cyrillic_dzhe", 0x045f},
	0x06b3:     {"Cyrillic_IO", 0x0401},
	0x06b8:     {"Cyrillic_JE", 0x0408},
	0x06b9:     {"Cyrillic_LJE", 0x0409},
	0x06ba:     {"Cyrillic_NJE", 0x040a},
	0x06bf:     {"Cyrillic_DZHE", 0x040f},
	0x06c0:     {"Cyrillic_yu", 0x044e},
	0x06c1:     {"Cyrillic_a", 0x0430},
	0x06c2:     {"Cyrillic_be", 0x0431},
	0x06c3:     {"Cyrillic_tse", 0x0446},
	0x06c4:     {"Cyrillic_de", 0x0434},
	0x06c5:     {"Cyrillic_ie", 0x0435},
	0x06c6:     {"Cyrillic_ef", 0x0444},
	0x06c7:     {"Cyrillic_ghe", 0x0433},
	0x06c8:     {"Cyrillic_ha", 0x0445},
	0x06c9:     {"Cyrillic_i", 0x0438},
	0x06ca:     {"Cyrillic_shorti", 0x0439},
	0x06cb:     {"Cyrillic_ka", 0x043a},
	0x06cc:     {"Cyrillic_el", 0x043b},
	0x06cd:     {"Cyrillic_em", 0x043c},
	0x06ce:     {"Cyrillic_en", 0x043d},
	0x06cf:     {"Cyrillic_o", 0x043e},
	0x06d0:     {"Cyrillic_pe", 0x043f},
	0x06d1:     {"Cyrillic_ya", 0x044f},
	0x06d2:     {"Cyrillic_er", 0x0440},
	0x06d3:     {"Cyrillic_es", 0x0441},
	0x06d4:     {"Cyrillic_te", 0x0442},
	0x06d5:     {"Cyrillic_u", 0x0443},
	0x06d6:     {"Cyrillic_zhe", 0x0436},
	0x06d7:     {"Cyrillic_ve", 0x0432},
	0x06d8:     {"Cyrillic_softsign", 0x044c},
	0x06d9:     {"Cyrillic_yeru", 0x044b},
	0x06da:     {"Cyrillic_ze", 0x0437},
	0x06db:     {"Cyrillic_sha", 0x0448},
	0x06dc:     {"Cyrillic_e", 0x044d},
	0x06dd:     {"Cyrillic_shcha", 0x0449},
	0x06de:     {"Cyrillic_che", 0x0447},
	0x06df:     {"Cyrillic_hardsign", 0x044a},
	0x06e0:     {"Cyrillic_YU", 0x042e},
	0x06e1:     {"Cyrillic_A", 0x0410},
	0x06e2:     {"Cyrillic_BE", 0x0411},
	0x06e3:     {"Cyrillic_TSE", 0x0426},
	0x06e4:     {"Cyrillic_DE", 0x0414},
	0x06e5:     {"Cyrillic_IE", 0x0415},
	0x06e6:     {"Cyrillic_EF", 0x0424},
	0x06e7:     {"Cyrillic_GHE", 0x0413},
	0x06e8:     {"Cyrillic_HA", 0x0425},
	0x06e9:     {"Cyrillic_I", 0x0418},
	0x06ea:     {"Cyrillic_SHORTI", 0x0419},
	0x06eb:     {"Cyrillic_KA", 0x041a},
	0x06ec:     {"Cyrillic_EL", 0x041b},
	0x06ed:     {"Cyrillic_EM", 0x041c},
	0x06ee:     {"Cyrillic_EN", 0x041d},
	0x06ef:     {"Cyrillic_O", 0x041e},
	0x06f0:     {"Cyrillic_PE", 0x041f},
	0x06f1:     {"Cyrillic_YA", 0x042f},
	0x06f2:     {"Cyrillic_ER", 0x0420},
	0x06f3:     {"Cyrillic_ES", 0x0421},
	0x06f4:     {"Cyrillic_TE", 0x0422},
	0x06f5:     {"Cyrillic_U", 0x0423},
	0x06f6:     {"Cyrillic_ZHE", 0x0416},
	0x06f7:     {"Cyrillic_VE", 0x0412},
	0x06f8:     {"Cyrillic_SOFTSIGN", 0x042c},
	0x06f9:     {"Cyrillic_YERU", 0x042b},
	0x06fa:     {"Cyrillic_ZE", 0x0417},
	0x06fb:     {"Cyrillic_SHA", 0x0428},
	0x06fc:     {"Cyrillic_E", 0x042d},
	0x06fd:     {"Cyrillic_SHCHA", 0x0429},
	0x06fe:     {"Cyrillic_CHE", 0x0427},
	0x06ff:     {"Cyrillic_HARDSIGN", 0x042a},
	0x07c1:     {"Greek_ALPHA", 0x0391},
	0x07c2:     {"Greek_BETA", 0x0392},
	0x07c3:     {"Greek_GAMMA", 0x0393},
	0x07c4:     {"Greek_DELTA", 0x0394},
	0x07c5:     {"Greek_EPSILON", 0x0395},
	0x07c6:     {"Greek_ZETA", 0x0396},
	0x07c7:     {"Greek_ETA", 0x0397},
	0x07c8:     {"Greek_THETA", 0x0398},
	0x07c9:     {"Greek_IOTA", 0x0399},
	0x07ca:     {"Greek_KAPPA", 0x039a},
	0x07cb:     {"Greek_LAMDA", 0x039b},
	0x07cc:     {"Greek_MU", 0x039c},
	0x07cd:     {"Greek_NU", 0x039d},
	0x07ce:     {"Greek_XI", 0x039e},
	0x07cf:     {"Greek_OMICRON", 0x039f},
	0x07d0:     {"Greek_PI", 0x03a0},
	0x07d1:     {"Greek_RHO", 0x03a1},
	0x07d2:     {"Greek_SIGMA", 0x03a3},
	0x07d4:     {"Greek_TAU", 0x03a4},
	0x07d5:     {"Greek_UPSILON", 0x03a5},
	0x07d6:     {"Greek_PHI", 0x03a6},
	0x07d7:     {"Greek_CHI", 0x03a7},
	0x07d8:     {"Greek_PSI", 0x03a8},
	0x07d9:     {"Greek_OMEGA", 0x03a9},
	0x07e1:     {"Greek_alpha", 0x03b1},
	0x07e2:     {"Greek_beta", 0x03b2},
	0x07e3:     {"Greek_gamma", 0x03b3},
	0x07e4:     {"Greek_delta", 0x03b4},
	0x07e5:     {"Greek_epsilon", 0x03b5},
	0x07e6:     {"Greek_zeta", 0x03b6},
	0x07e7:     {"Greek_eta", 0x03b7},
	0x07e8:     {"Greek_theta", 0x03b8},
	0x07e9:     {"Greek_iota", 0x03b9},
	0x07ea:     {"Greek_kappa", 0x03ba},
	0x07eb:     {"Greek_lamda", 0x03bb},
	0x07ec:     {"Greek_mu", 0x03bc},
	0x07ed:     {"Greek_nu", 0x03bd},
	0x07ee:     {"Greek_xi", 0x03be},
	0x07ef:     {"Greek_omicron", 0x03bf},
	0x07f0:     {"Greek_pi", 0x03c0},
	0x07f1:     {"Greek_rho", 0x03c1},
	0x07f2:     {"Greek_sigma", 0x03c3},
	0x07f3:     {"Greek_finalsmallsigma", 0x03c2},
	0x07f4:     {"Greek_tau", 0x03c4},
	0x07f5:     {"Greek_upsilon", 0x03c5},
	0x07f6:     {"Greek_phi", 0x03c6},
	0x07f7:     {"Greek_chi", 0x03c7},
	0x07f8:     {"Greek_psi", 0x03c8},
	0x07f9:     {"Greek_omega", 0x03c9},
	0x0ce0:     {"hebrew_aleph", 0x05d0},
	0x0ce1:     {"hebrew_bet", 0x05d1},
	0x0ce2:     {"hebrew_gimel", 0x05d2},
	0x0ce3:     {"hebrew_dalet", 0x05d3},
	0x0ce4:     {"hebrew_he", 0x05d4},
	0x0ce5:     {"hebrew_waw", 0x05d5},
	0x0ce6:     {"hebrew_zain", 0x05d6},
	0x0ce7:     {"hebrew_chet", 0x05d7},
	0x0ce8:     {"hebrew_tet", 0x05d8},
	0x0ce9:     {"hebrew_yod", 0x05d9},
	0x0cea:     {"hebrew_finalkaph", 0x05da},
	0x0ceb:     {"hebrew_kaph", 0x05db},
	0x0cec:     {"hebrew_lamed", 0x05dc},
	0x0ced:     {"hebrew_finalmem", 0x05dd},
	0x0cee:     {"hebrew_mem", 0x05de},
	0x0cef:     {"hebrew_finalnun", 0x05df},
	0x0cf0:     {"hebrew_nun", 0x05e0},
	0x0cf1:     {"hebrew_samech", 0x05e1},
	0x0cf2:     {"hebrew_ayin", 0x05e2},
	0x0cf3:     {"hebrew_finalpe", 0x05e3},
	0x0cf4:     {"hebrew_pe", 0x05e4},
	0x0cf5:     {"hebrew_finalzade", 0x05e5},
	0x0cf6:     {"hebrew_zade", 0x05e6},
	0x0cf7:     {"hebrew_qoph", 0x05e7},
	0x0cf8:     {"hebrew_resh", 0x05e8},
	0x0cf9:     {"hebrew_shin", 0x05e9},
	0x0cfa:     {"hebrew_taw", 0x05ea},
	0xfe50:     {"dead_grave", 0},
	0xfe51:     {"dead_acute", 0},
	0xfe52:     {"dead_circumflex", 0},
	0xfe53:     {"dead_tilde", 0},
	0xfe54:     {"dead_macron", 0},
	0xfe55:     {"dead_breve", 0},
	0xfe56:     {"dead_abovedot", 0},
	0xfe57:     {"dead_diaeresis", 0},
	0xfe58:     {"dead_abovering", 0},
	0xfe59:     {"dead_doubleacute", 0},
	0xfe5a:     {"dead_caron", 0},
	0xfe5b:     {"dead_cedilla", 0},
	0xfe5c:     {"dead_ogonek", 0},
	0xfe5d:     {"dead_iota", 0},
	0xfe5e:     {"dead_voiced_sound", 0},
	0xfe5f:     {"dead_semivoiced_sound", 0},
	0xfe60:     {"dead_belowdot", 0},
	0xfe61:     {"dead_hook", 0},
	0xfe62:     {"dead_horn", 0},
	0xfe63:     {"dead_stroke", 0},
	0xfe64:     {"dead_abovecomma", 0},
	0xfe65:     {"dead_abovereversedcomma", 0},
	0xfe66:     {"dead_doublegrave", 0},
	0xfe67:     {"dead_belowring", 0},
	0xfe68:     {"dead_belowmacron", 0},
	0xfe69:     {"dead_belowcircumflex", 0},
	0xfe6a:     {"dead_belowtilde", 0},
	0xfe6b:     {"dead_belowbreve", 0},
	0xfe6c:     {"dead_belowdiaeresis", 0},
	0xfe6d:     {"dead_invertedbreve", 0},
	0xfe6e:     {"dead_belowcomma", 0},
	0xfe6f:     {"dead_currency", 0},
	0xfe03:     {"ISO_Level3_Shift", 0},
	0xfe20:     {"ISO_Left_Tab", 0},
	0xff7e:     {"ISO_Group_Shift", 0},
	0x1008ff02: {"XF86MonBrightnessUp", 0},
	0x1008ff03: {"XF86MonBrightnessDown", 0},
	0x1008ff11: {"XF86AudioLowerVolume", 0},
	0x1008ff12: {"XF86AudioMute", 0},
	0x1008ff13: {"XF86AudioRaiseVolume", 0},
	0x1008ff14: {"XF86AudioPlay", 0},
	0x1008ff15: {"XF86AudioStop", 0},
	0x1008ff16: {"XF86AudioPrev", 0},
	0x1008ff17: {"XF86AudioNext", 0},
	0x1008ff19: {"XF86Mail", 0},
	0x1008ff1b: {"XF86Search", 0},
	0x1008ff1d: {"XF86Calculator", 0},
	0x1008ff26: {"XF86Back", 0},
	0x1008ff27: {"XF86Forward", 0},
	0x1008ff29: {"XF86Refresh", 0},
	0x1008ff2a: {"XF86PowerOff", 0},
	0x1008ff2b: {"XF86WakeUp", 0},
	0x1008ff2e: {"XF86WWW", 0},
	0x1008ff2f: {"XF86Sleep", 0},
	0x1008ff31: {"XF86AudioPause", 0},
	0x1008ff32: {"XF86AudioMedia", 0},
	0x1008ff56: {"XF86Close", 0},
	0x1008ff57: {"XF86Copy", 0},
	0x1008ff58: {"XF86Cut", 0},
	0x1008ff6b: {"XF86Open", 0},
	0x1008ff6d: {"XF86Paste", 0},
	0x1008ff72: {"XF86Reply", 0},
	0x1008ff73: {"XF86Reload", 0},
	0x1008ff77: {"XF86Save", 0},
	0x1008ff7b: {"XF86Send", 0},
}

var keysymNames = map[xproto.Keysym]string{
	0xff08: "BackSpace",
	0xff09: "Tab",
	0xff0a: "Linefeed",
	0xff0b: "Clear",
	0xff0d: "Return",
	0xff13: "Pause",
	0xff14: "Scroll_Lock",
	0xff15: "Sys_Req",
	0xff1b: "Escape",
	0xff50: "Home",
	0xff51: "Left",
	0xff52: "Up",
	0xff53: "Right",
	0xff54: "Down",
	0xff55: "Prior",
	0xff56: "Next",
	0xff57: "End",
	0xff58: "Begin",
	0xff60: "Select",
	0xff61: "Print",
	0xff62: "Execute",
	0xff63: "Insert",
	0xff65: "Undo",
	0xff66: "Redo",
	0xff67: "Menu",
	0xff68: "Find",
	0xff69: "Cancel",
	0xff6a: "Help",
	0xff6b: "Break",
	0xfe03: "ISO_Level3_Shift",
	0xfe20: "ISO_Left_Tab",
	0xff7e: "ISO_Group_Shift",
	0xff7f: "Num_Lock",
	0xff80: "KP_Space",
	0xff89: "KP_Tab",
	0xff8d: "KP_Enter",
	0xffaa: "KP_Multiply",
	0xffab: "KP_Add",
	0xffac: "KP_Separator",
	0xffad: "KP_Subtract",
	0xffae: "KP_Decimal",
	0xffaf: "KP_Divide",
	0xff95: "KP_Home",
	0xff96: "KP_Left",
	0xff97: "KP_Up",
	0xff98: "KP_Right",
	0xff99: "KP_Down",
	0xff9a: "KP_Prior",
	0xff9b: "KP_Next",
	0xff9c: "KP_End",
	0xff9d: "KP_Begin",
	0xff9e: "KP_Insert",
	0xff9f: "KP_Delete",
	0xffb0: "KP_0",
	0xffb1: "KP_1",
	0xffb2: "KP_2",
	0xffb3: "KP_3",
	0xffb4: "KP_4",
	0xffb5: "KP_5",
	0xffb6: "KP_6",
	0xffb7: "KP_7",
	0xffb8: "KP_8",
	0xffb9: "KP_9",
	0xffbd: "KP_Equal",
	0xffff: "Delete",
	0xffe1: "Shift_L",
	0xffe2: "Shift_R",
	0xffe3: "Control_L",
	0xffe4: "Control_R",
	0xffe5: "Caps_Lock",
	0xffe6: "Shift_Lock",
	0xffe7: "Meta_L",
	0xffe8: "Meta_R",
	0xffe9: "Alt_L",
	0xffea: "Alt_R",
	0xffeb: "Super_L",
	0xffec: "Super_R",
	0xffed: "Hyper_L",
	0xffee: "Hyper_R",
}

var asciiKeysymNames = map[xproto.Keysym]string{
	' ': "space", '!': "exclam", '"': "quotedbl", '#': "numbersign",
	'$': "dollar", '%': "percent", '&': "ampersand", '\'': "apostrophe",
	'(': "parenleft", ')': "parenright", '*': "asterisk", '+': "plus",
	',': "comma", '-': "minus", '.': "period", '/': "slash",
	':': "colon", ';': "semicolon", '<': "less", '=': "equal",
	'>': "greater", '?': "question", '@': "at", '[': "bracketleft",
	'\\': "backslash", ']': "bracketright", '^': "asciicircum",
	'_': "underscore", '`': "grave", '{': "braceleft", '|': "bar",
	'}': "braceright", '~': "asciitilde",
}

// keysymName is XKeysymToString for the core keysyms the kit uses.
func keysymName(ks xproto.Keysym) string {
	if name, ok := keysymNames[ks]; ok {
		return name
	}
	if key, ok := legacyKeysyms[ks]; ok {
		return key.name
	}
	if ks >= 0xffbe && ks <= 0xffe0 {
		return "F" + strconv.Itoa(int(ks-0xffbe)+1)
	}
	if name, ok := asciiKeysymNames[ks]; ok {
		return name
	}
	if name, ok := xKeysymNames[ks]; ok { // XKeysymToString's database
		return name
	}
	letter := ks >= 'a' && ks <= 'z' || ks >= 'A' && ks <= 'Z'
	if (ks >= '0' && ks <= '9') || letter {
		return string(rune(ks))
	}
	if ks >= 0x20 && ks <= 0x7e {
		return string(rune(ks))
	}
	if ks >= 0xa0 && ks <= 0xff {
		return string(rune(ks))
	}
	if ks&0xff000000 == 0x01000000 { // X's unnamed Unicode keysyms
		return fmt.Sprintf("U%04X", ks&0x00ffffff)
	}

	return ""
}

func keysymRune(ks xproto.Keysym) rune {
	if key, ok := legacyKeysyms[ks]; ok && key.r != 0 {
		return key.r
	}
	if r, ok := keysymUnicode[ks]; ok {
		return r
	}

	switch ks {
	case 0xff08: // BackSpace
		return '\b'
	case 0xff09:
		return '\t'
	case 0xff0d, 0xff8d: // Return, KP_Enter
		return '\r'
	case 0xff80:
		return ' '
	case 0xffaa:
		return '*'
	case 0xffab:
		return '+'
	case 0xffac:
		return ','
	case 0xffad:
		return '-'
	case 0xffae:
		return '.'
	case 0xffaf:
		return '/'
	case 0xffbd:
		return '='
	}

	switch {
	case ks >= 0x20 && ks <= 0x7e, ks >= 0xa0 && ks <= 0xff:
		return rune(ks)
	case ks >= 0xffb0 && ks <= 0xffb9: // keypad digits
		return rune('0' + (ks - 0xffb0))
	case ks&0xff000000 == 0x01000000:
		return rune(ks & 0x00ffffff)
	}

	return -1
}

// keysymText is XLookupString's text: printable characters only, no Ctrl.
func keysymText(ks xproto.Keysym, mods int) string {
	if mods&kit.Ctrl != 0 {
		return ""
	}
	r := keysymRune(ks)
	if r < 0x20 || r == 0x7f {
		return ""
	}

	return string(r)
}
