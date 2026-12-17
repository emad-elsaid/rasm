// SPDX-License-Identifier: GPL-3.0-or-later

package controls

import "github.com/emad-elsaid/bui-go/kit"

// ButtonOpts configures Button.
type ButtonOpts struct {
	kit.Opts
	Icon    string
	Flat    bool // no emboss
	OnClick func()
}

// NewButton runs OnClick when released over the button.
func NewButton(text string, options ...ButtonOpts) *Button {
	o := kit.OneOption(options)
	n := &Button{}
	kit.InitBase(n, &n.ImageData, &n.LabelText, &n.Caption, &n.LeadingIcon, &n.Relief)
	o.Apply(n)
	n.SetText(text)
	if o.Icon != "" {
		n.SetIconName(o.Icon)
	}
	if o.Flat {
		n.SetEmboss(false)
	}
	if o.OnClick != nil {
		kit.On(n, kit.Handlers{Click: o.OnClick})
	}

	return n
}

// IconButtonOpts configures IconButton.
type IconButtonOpts struct {
	kit.Opts
	Emboss  bool // the upstream default is flat
	OnClick func()
}

// NewIconButton creates an icon-only button, flat unless Emboss.
func NewIconButton(icon string, options ...IconButtonOpts) *Button {
	o := kit.OneOption(options)
	n := &Button{}
	kit.InitBase(n, &n.ImageData, &n.LabelText, &n.Caption, &n.LeadingIcon, &n.Relief)
	o.Apply(n)
	if icon != "" {
		n.SetIconName(icon)
	}
	if !o.Emboss {
		n.SetEmboss(false)
	}
	if o.OnClick != nil {
		kit.On(n, kit.Handlers{Click: o.OnClick})
	}

	return n
}

// CheckOpts configures Checkbox, Toggle and Decorator.
type CheckOpts struct {
	kit.Opts
	Icon     string // Toggle
	IconOn   string // Toggle's icon while on
	Flat     bool   // Toggle without emboss
	Default  *bool  // reset value; nil uses value
	OnChange func(value bool)
}

// NewCheckbox creates an option box.
func NewCheckbox(label string, value bool, options ...CheckOpts) *Checkbox {
	o := kit.OneOption(options)

	n := &Checkbox{}
	kit.InitBase(n, &n.Scalar, &n.LabelText)
	n.configure(value, o)
	if label != "" {
		n.SetLabel(label)
	}

	return n
}

// NewToggle creates a button that stays pressed.
func NewToggle(label string, value bool, options ...CheckOpts) *Toggle {
	o := kit.OneOption(options)

	n := &Toggle{}
	kit.InitBase(n, &n.Scalar, &n.LabelText, &n.LeadingIcon, &n.Relief)
	n.configure(value, o)
	if label != "" {
		n.SetLabel(label)
	}
	if o.Icon != "" {
		n.SetIconName(o.Icon)
	}
	if o.IconOn != "" {
		n.SetIconOnName(o.IconOn)
	}
	if o.Flat {
		n.SetEmboss(false)
	}

	return n
}

// NewDecorator creates a keyframe dot.
func NewDecorator(value bool, options ...CheckOpts) *Decorator {
	o := kit.OneOption(options)

	n := &Decorator{}
	kit.InitBase(n, &n.Scalar)
	n.configure(value, o)

	return n
}

func (n *boolWidget) configure(value bool, o CheckOpts) {
	o.Apply(n)
	n.SetValueInitial(kit.OnOff(value))
	if o.Default != nil {
		n.SetDefault(kit.OnOff(*o.Default))
	}
	if o.OnChange != nil {
		cb := o.OnChange
		kit.On(n, kit.Handlers{Change: func(kit.Widget) { cb(n.Value != 0) }})
	}
}
