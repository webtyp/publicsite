package ui

import (
	"webtyp.com/dom"
	"webtyp.com/html"
	"webtyp.com/lang"
	"webtyp.com/widget"
)

// NameSectionNote is the widget identity of the note above the form of a section.
const NameSectionNote = widget.Name("publicsite-note")

// PartNoteText is what the note says.
const PartNoteText = widget.Part("text")

var clsNoteText = NameSectionNote.Class(PartNoteText)

// sectionNote says how to start while no section is open, and where to edit the items of a section that takes them
// from another module.
type sectionNote struct {
	dom.Element
	text *dom.SignalNodes
}

// WidgetName identifies the note for widgetstyle.
func (n *sectionNote) WidgetName() widget.Name { return NameSectionNote }

// WidgetKind classifies the note as a region.
func (n *sectionNote) WidgetKind() widget.Kind { return widget.Region }

// SectionNoteStyle names the note for the build's stylesheet.
func SectionNoteStyle() widget.Widget { return &sectionNote{} }

func newSectionNote() *sectionNote {
	n := &sectionNote{text: dom.NewNodes()}
	n.Element = *html.Div().Set(NameSectionNote.Root().AsAttr()).BindChildren(n.text)
	n.askForSection()
	return n
}

// explain follows the open section, by its kind.
func (n *sectionNote) explain(kind string) {
	if !isExternalDataSection(kind) {
		n.text.Set(nil)
		return
	}
	n.say(textManagedExternally)
}

// askForSection says how to start.
func (n *sectionNote) askForSection() { n.say(textPickSection) }

func (n *sectionNote) say(text lang.Text) {
	n.text.Set([]*dom.Element{html.P().Key(string(text)).Set(clsNoteText.AsAttr()).Text(lang.Translate(text).String())})
}
