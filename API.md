# ofam.dev/o-tui — API Reference

Generated stripped-down Go API summary for agents (`apidoc`).

## `ofam.dev/o-tui/presenter` (`package presenter`)

Package presenter answers what a view asks about records and about the session, so that views never compute and never see a record.

### Types
#### `type Badge`
Badge is a property that stands out by its tone.
```go
type Badge struct {
	Property, Text, Tone string
}
```

#### `type CollectionPresenter`
CollectionPresenter answers for many. No method reads, writes or waits.
```go
type CollectionPresenter interface {
	LoadState() value.LoadState
	Count() int							// after filter and folds
	Window(height int) (value.ScrollWindow, []ItemPresenter)	// decorates only these rows
	Focused() (ItemPresenter, bool)
	Selected() []value.Ref
	Facts() value.Facts	// atTop, atBottom, empty, filtering, problem
	Capabilities() []value.ActionID
	State() value.RegionState	// what the host saves
	Transition(m value.UIMotion) (CollectionPresenter, []value.Op, []value.Effect)
}
```
- `func NewList(rows value.Loaded[Dataset], st value.RegionState, shape Shape) CollectionPresenter` — NewList presents rows in the order of the source.
- `func NewOutline(rows value.Loaded[Dataset], st value.RegionState, shape Shape) CollectionPresenter` — NewOutline presents rows with their parents, as far as those are open.
- `func NewSplit(left, right CollectionPresenter, st value.RegionState) CollectionPresenter` — NewSplit presents two sides. Focused stays the row of the left one, which the right one is about.
- `func NewTable(rows value.Loaded[Dataset], st value.RegionState, shape Shape) CollectionPresenter` — NewTable presents rows that State.Sort may reorder.
- `func NewTabs(st value.RegionState, parts ...Named) CollectionPresenter` — NewTabs presents one of several collections. It needs at least one.

#### `type CompositePresenter`
CompositePresenter is the second face of Split and Tabs.
```go
type CompositePresenter interface {
	Parts() []PartView
	Part(name string) (CollectionPresenter, bool)
}
```

#### `type Dataset`
Dataset is what a source answers: a record list, or a model of its own. The parent of a row stands somewhere above it.
```go
type Dataset interface {
	Len() int
	Ref(i int) value.Ref
	Parent(i int) (int, bool)			// for outlines; false at a root
	Value(i int, property string) value.FieldValue	// for sort, filter and shape; formats nothing
	Item(i int) ItemPresenter			// decorates one row
}
```

#### `type FormField`
FormField is one property in a form.
```go
type FormField struct {
	View			PropertyView
	Problem			string
	Focused, Touched	bool
}
```

#### `type FormPresenter`
FormPresenter answers for a record that is being edited.
```go
type FormPresenter interface {
	Fields() []FormField
	Field(name string) (FormField, bool)
	Focused() (FormField, bool)
	Changes() []value.Field		// only what was touched; Null means cleared on purpose
	Missing() []value.Property	// required and still without a value
	Facts() value.Facts		// dirty, complete, invalid
	Capabilities() []value.ActionID
	State() value.RegionState
	Transition(m value.UIMotion) (FormPresenter, []value.Op, []value.Effect)
}
```
- `func NewForm(ref value.Ref, specs []value.Property, values []value.Field, labels map[value.Ref]string, st value.RegionState) FormPresenter` — NewForm presents the properties of a record with what State.Draft has for them.

#### `type ItemPresenter`
ItemPresenter answers everything that a view may ask about one record.
```go
type ItemPresenter interface {
	Ref() value.Ref
	Title() string
	Prop(name string) (PropertyView, bool)
	AllProperties() []PropertyView	// every one, id and dates included
	Badges() []Badge
	Facts() value.Facts	// in a collection also: focused, active, selected, begins, first, partial, depth, folded, hasChildren, lines, space
	Capabilities() []value.ActionID
}
```
- `func NewItem(rec value.Record, noun value.NounDef, labels map[value.Ref]string, can []value.ActionID) ItemPresenter` — NewItem presents one record.

#### `type Named`
Named is a collection as one side or one tab.
```go
type Named struct {
	Name, Title, Tone	string
	Of			CollectionPresenter
}
```

#### `type OutlineRules`
OutlineRules say how an outline folds.
```go
type OutlineRules struct {
	Closed	bool
	Pinned	string
}
```

#### `type PartView`
PartView is one side or one tab.
```go
type PartView struct {
	Name, Title, Tone	string
	Count			int
	Active			bool
}
```

#### `type PinnedPresenter`
PinnedPresenter is the second face of a collection of tall rows: the rows that lie over its first lines, and their numbers.
```go
type PinnedPresenter interface {
	Pinned(height int) ([]int, []ItemPresenter)
}
```

#### `type PropertyView`
PropertyView is one property, ready to draw.
```go
type PropertyView struct {
	Spec	value.Property
	Value	value.FieldValue
	Display	string
	Tone	string
	Control	string
}
```

#### `type Shape`
Shape names the properties that a collection arranges its rows by. The zero value is a plain list with one line for each row.
```go
type Shape struct {
	Find		string
	Lines		string
	Group		string
	Heading		string
	HeadingLines	int
	Gap		int
	Sticky		bool
	Scrolloff	int
	Outline		OutlineRules
	Tall		TallRows
}
```

#### `type TallRows`
TallRows makes a collection scroll by lines and not by rows, for rows that may be higher than the view. Above, Below, Active and Caret name properties.
```go
type TallRows struct {
	On		bool
	Above, Below	string
	Active		string
	Caret		string
	Away		bool
	Pins		int
}
```


## `ofam.dev/o-tui/renderer` (`package renderer`)

Package renderer turns a tree of nodes into boxes and boxes into cells, in two passes. It keeps nothing between two calls, and it does not know what a node is about.

### Functions
- `func Reuse(r Renderer)` — Reuse says that nobody looks at the last tree and the last grid of r any more, so that the next ones are made in their memory. Without it, each of them has memory of its own.

### Types
#### `type ExportFormat`
ExportFormat is what Export writes.
```go
type ExportFormat uint8
```

#### `type Hit`
Hit is what lies under a cell.
```go
type Hit struct {
	Node	value.NodeID
	Scope	value.ScopeRef
	X, Y	int
}
```

#### `type LayoutTree`
LayoutTree is every node with its place, each one behind what it lies on.
```go
type LayoutTree struct {
	// contains filtered or unexported fields
}
```
- `func (t LayoutTree) Boxes() iter.Seq[Placed]` — Boxes are all nodes that have a place, from the back to the front.
- `func (t LayoutTree) Layers() int` — Layers is how many layers there are, the page itself included.
- `func (t LayoutTree) Texts() iter.Seq[PlacedText]` — Texts are the texts that Paint draws, piece by piece.
- `func (t LayoutTree) Tones() []string` — Tones are the names of the colors that the tree needs from a theme, each once.
- `func (t LayoutTree) Viewport() value.Rect` — Viewport is the area that the tree was made for.

#### `type Placed`
Placed is a node as others see it: where it is and what it stands for.
```go
type Placed struct {
	Kind	views.NodeKind
	Rect	value.Rect
	Clip	value.Rect
	Layer	int
	Scope	value.ScopeRef
	Style	value.Style
	Canvas	string
	// contains filtered or unexported fields
}
```
- `func (p Placed) Has(trait value.TraitID) bool`
- `func (p Placed) Name() value.NodeID`

#### `type PlacedText`
PlacedText is one piece of text as it stands on the screen.
```go
type PlacedText struct {
	Rect	value.Rect
	Text	string
}
```

#### `type Renderer`
```go
type Renderer interface {
	Measure(node views.ViewNode, avail value.Size, theme value.Theme) value.Size
	Layout(root views.ViewNode, viewport value.Rect, theme value.Theme, focus value.NodeID) LayoutTree
	Paint(tree LayoutTree, region value.Rect, theme value.Theme, focus value.NodeID) value.CellGrid
	PaintLayer(tree LayoutTree, layer int, theme value.Theme, focus value.NodeID) (value.Rect, value.CellGrid)
	HitTest(tree LayoutTree, x, y int) (Hit, bool)
	Cursor(tree LayoutTree, focus value.NodeID) (value.CursorSpec, bool)
	Export(tree LayoutTree, theme value.Theme, format ExportFormat) ([]byte, error)
}
```
- `func New() Renderer` — New is a renderer. All of them are the same.


## `ofam.dev/o-tui/value` (`package value`)

Package value holds the closed types that the parts of the TUI engine hand to each other.

### Constants
```go
const (
	Bold	uint16	= 1 << iota
	Dim
	Italic
	Underline
	Reverse
	Strike
)
```

### Functions
- `func Compare(a, b FieldValue) int` — Compare sorts values: numbers and times by size, texts without regard to case, and what is missing first.
- `func FormatColor(c Color) string` — FormatColor is the opposite of ParseColor.

### Types
#### `type ActionID`
```go
type ActionID string
```

#### `type Binding`
Binding is a key as a view or a trait declares it.
```go
type Binding struct {
	Keys	[]string
	When	string
	Action	ActionID
}
```

#### `type Call`
Call is an action with its arguments.
```go
type Call struct {
	Action	ActionID
	Args	[]Field
}
```

#### `type Cell`
Cell is one cell. The rune is 0 in the second cell of a wide rune.
```go
type Cell struct {
	Rune	rune
	Fg, Bg	Color
	Attrs	uint16
}
```

#### `type CellGrid`
CellGrid is a rectangle of cells, line by line.
```go
type CellGrid struct {
	W, H	int
	Cells	[]Cell
}
```
- `func (g CellGrid) At(x, y int) Cell` — At is one cell, or an empty one outside.

#### `type Color`
Color is the packed color of a cell. The zero value is the default of the terminal.
```go
type Color = uint32
```
- `func ParseColor(s string) Color` — ParseColor reads the color of a Token.

#### `type CursorSpec`
CursorSpec is where the terminal shows its cursor.
```go
type CursorSpec struct {
	X, Y	int
	Shape	string
}
```

#### `type Effect`
Effect asks for an action. The presenter never runs it.
```go
type Effect struct {
	Call Call
}
```

#### `type Facts`
```go
type Facts []Field
```

#### `type Field`
Field is a value with its name.
```go
type Field struct {
	Name	string
	Value	FieldValue
}
```

#### `type FieldValue`
FieldValue is closed: private state, one constructor for each kind, and typed readers that answer false when the value is of another kind.
```go
type FieldValue struct {
	// contains filtered or unexported fields
}
```
- `func BoolOf(v bool) FieldValue`
- `func EmptyValue() FieldValue`
- `func Find(fields []Field, name string) FieldValue` — Find is the value with a name, or one that is Absent.
- `func FloatOf(v float64) FieldValue`
- `func IntOf(v int) FieldValue`
- `func ListOf(v ...FieldValue) FieldValue`
- `func NullValue() FieldValue`
- `func ObjectOf(v ...Field) FieldValue`
- `func RefOf(v Ref) FieldValue`
- `func TextOf(v string) FieldValue`
- `func TimeOf(v time.Time) FieldValue`
- `func Toned(text, tone string) FieldValue` — Toned is a text that a source has put into words already, with the name of its theme token. It reads as an Object with a text and a tone.
- `func (v FieldValue) AsToned() (text, tone string)` — AsToned reads back what Toned made. The tone is empty for any other value.
- `func (v FieldValue) Bool() (bool, bool)`
- `func (v FieldValue) Fields() ([]Field, bool)`
- `func (v FieldValue) Float() (float64, bool)`
- `func (v FieldValue) From(origin Origin) FieldValue` — From is the value with where it comes from.
- `func (v FieldValue) Holds() bool` — Holds is how a guard reads a value: false for what is missing, no, zero or an empty text.
- `func (v FieldValue) Int() (int64, bool)`
- `func (v FieldValue) Kind() ValueKind`
- `func (v FieldValue) List() ([]FieldValue, bool)`
- `func (v FieldValue) MarshalJSON() ([]byte, error)`
- `func (v FieldValue) Missing() bool` — Missing is true when there is nothing to show: absent, cleared or empty.
- `func (v FieldValue) Origin() Origin`
- `func (v FieldValue) Ref() (Ref, bool)`
- `func (v FieldValue) String() string` — String is the value as people read it. A list is joined with commas; a reference has no words of its own, since only a source knows its label.
- `func (v FieldValue) Text() (string, bool)`
- `func (v FieldValue) Time() (time.Time, bool)`
- `func (v *FieldValue) UnmarshalJSON(raw []byte) error` — UnmarshalJSON reads any JSON. A number without a fraction is an Int.

#### `type Fields`
Fields are named values that JSON writes as one object. Their order is kept, since a view asks the guards of a choice from the first to the last.
```go
type Fields []Field
```
- `func (f Fields) MarshalJSON() ([]byte, error)`
- `func (f *Fields) UnmarshalJSON(raw []byte) error`

#### `type LoadState`
LoadState is how far a read is.
```go
type LoadState uint8
```

#### `type Loaded`
Loaded says how fresh an answer is, so that no page guesses.
```go
type Loaded[T any] struct {
	Value	T
	State	LoadState
	Err	error
}
```

#### `type MotionKind`
MotionKind is what a UIMotion does.
```go
type MotionKind uint8
```

#### `type NodeID`
```go
type NodeID string
```

#### `type NounDef`
NounDef describes the records of one kind.
```go
type NounDef struct {
	Kind, Title, Icon, Tone	string
	Properties		[]Property
}
```

#### `type Op`
Op is sealed: a change of a record that a presenter proposes. The host hands it to whoever may write.
```go
type Op interface {
	// contains filtered or unexported methods
}
```

#### `type OpPatch`
OpPatch sets properties of one record.
```go
type OpPatch struct {
	Ref	Ref
	Set	[]Field
}
```

#### `type Option`
Option is one choice of a property.
```go
type Option struct {
	ID, Title, Tone string
}
```

#### `type Order`
Order is one column to sort by.
```go
type Order struct {
	Property	string
	Descending	bool
}
```

#### `type Origin`
Origin says who made a value or a definition: builtin, owner, extension or inherited.
```go
type Origin string
```

#### `type Property`
Property describes one value of a noun or one parameter.
```go
type Property struct {
	Name, Title, Help	string
	Type			string
	Many, Required		bool
	Options			[]Option
	RefKinds		[]string
	Default			FieldValue
}
```

#### `type Record`
Record is what a source reads. It ends there: no presenter answers with one.
```go
type Record struct {
	Ref	Ref
	Fields	[]Field
}
```

#### `type Rect`
```go
type Rect struct {
	X, Y, W, H int
}
```
- `func (r Rect) Clip(o Rect) Rect` — Clip is the part of r inside o.
- `func (r Rect) Contains(x, y int) bool`
- `func (r Rect) Empty() bool`
- `func (r Rect) Size() Size`

#### `type Ref`
Ref names one record.
```go
type Ref struct {
	Kind, ID string
}
```

#### `type RegionID`
```go
type RegionID string
```

#### `type RegionState`
RegionState is where the owner is in one region. The host saves it once for all pages.
```go
type RegionState struct {
	Cursor		NodeID
	At		int
	Column		string
	Top		int
	TopLine		int
	Settled		NodeID
	SettledAt	int
	Tab		string
	Folded		[]NodeID
	Selected	[]Ref
	Filter		string
	Sort		[]Order
	Draft		[]Field
}
```
- `func (s RegionState) Clone() RegionState` — Clone is a copy that shares nothing.

#### `type RegionVersion`
RegionVersion says whether a presenter is still good: compare with ==.
```go
type RegionVersion struct {
	Session		uint64
	Persisted	uint64
	Runtime		uint64
}
```

#### `type ScopeRef`
ScopeRef is what keys, clicks and actions see at a place of the screen.
```go
type ScopeRef struct {
	Ref		Ref
	Property	string
	Trait		TraitID
}
```

#### `type ScrollWindow`
ScrollWindow lets a list of 50,000 rows cost what one screen costs.
```go
type ScrollWindow struct {
	First, Total	int
	Before, After	int
	Top		int
}
```

#### `type Size`
```go
type Size struct {
	W, H int
}
```

#### `type StateSnapshot`
StateSnapshot is the session, frozen for one frame.
```go
type StateSnapshot struct {
	Now		time.Time
	Viewport	Size
	Page		string
	Focus		[]NodeID
	Scope		ScopeRef
}
```

#### `type Style`
Style names theme tokens, never colors.
```go
type Style struct {
	Tone	string
	Border	string
	Weight	string
	Fill	string
}
```
- `func (s Style) Attrs() (out uint16)` — Attrs reads Style.Weight.

#### `type Theme`
Theme maps the names of tokens to colors.
```go
type Theme struct {
	ID	string
	Tokens	[]Token
}
```
- `func (t Theme) Color(name string) Color` — Color finds a token. A name that the theme does not know has the token "dim".

#### `type Token`
Token is a color as "#rrggbb", as "@n" for number n of the terminal, or empty for its default.
```go
type Token struct {
	Name, Color string
}
```

#### `type TraitID`
```go
type TraitID string
```

#### `type UIMotion`
UIMotion is one step inside a presenter.
```go
type UIMotion struct {
	Kind	MotionKind
	By	int
	To	Ref
	Name	string
	Value	FieldValue
	Height	int
}
```

#### `type ValueKind`
ValueKind is what a FieldValue holds.
```go
type ValueKind uint8
```


## `ofam.dev/o-tui/views` (`package views`)

Package views turns view records and presenters into trees of nodes.

### Functions
- `func Reuse(v Views)` — Reuse says that nobody looks at the trees of v any more, so that the next one is made in their memory.

### Types
#### `type BindInput`
BindInput holds presenters only.
```go
type BindInput struct {
	Scope		value.ScopeRef
	State		value.StateSnapshot
	Item		presenter.ItemPresenter
	Collections	map[string]presenter.CollectionPresenter
	Forms		map[string]presenter.FormPresenter
	Heights		map[string]int
}
```

#### `type Breakpoint`
Breakpoint holds the tracks of a Grid that is at least From long.
```go
type Breakpoint struct {
	From	int
	Tracks	[]Track
}
```

#### `type CanvasFunc`
CanvasFunc draws rows into a size. The height is that of the last frame.
```go
type CanvasFunc func(rows presenter.CollectionPresenter, size value.Size) CanvasOps
```

#### `type CanvasLine`
```go
type CanvasLine struct {
	X1, Y1, X2, Y2	int
	Style		value.Style
}
```

#### `type CanvasMark`
```go
type CanvasMark struct {
	X, Y	int
	Run	TextRun
	Target	value.ScopeRef
}
```

#### `type CanvasOps`
CanvasOps is what a CanvasFunc drew. When nothing is registered under Name, the host draws there itself.
```go
type CanvasOps struct {
	Name	string
	Lines	[]CanvasLine
	Marks	[]CanvasMark
}
```

#### `type Explanation`
Explanation says which part of which view made a node, and from which collection.
```go
type Explanation struct {
	View, Part, Source	string
	Bindings		[]value.Binding
}
```

#### `type InputModel`
```go
type InputModel struct {
	Text		string
	Cursor		int
	Placeholder	string
	Secret		bool
}
```

#### `type Insets`
```go
type Insets struct {
	Top, Right, Bottom, Left int
}
```

#### `type Layout`
```go
type Layout struct {
	Horizontal		bool
	Gap			int
	Span			int
	Padding			Insets
	Tracks			[]Track
	Breaks			[]Breakpoint
	MinW, MaxW, MinH, MaxH	int
}
```

#### `type NodeKind`
NodeKind is closed: whatever a feature needs is put together from these ten.
```go
type NodeKind uint8
```

#### `type Payload`
Payload is sealed: a leaf or a Scroll has exactly one, the others have none.
```go
type Payload interface {
	// contains filtered or unexported methods
}
```

#### `type Problem`
Problem is a mistake in a view record. The view works without the part that has it.
```go
type Problem struct {
	View, Path, Message string
}
```
- `func (p Problem) String() string`

#### `type SourceFunc`
SourceFunc runs in the host, before Bind. Records stop there.
```go
type SourceFunc func(SourceInput) value.Loaded[presenter.Dataset]
```

#### `type SourceInput`
```go
type SourceInput struct {
	Args	[]value.Field
	State	value.StateSnapshot
}
```

#### `type SourceSpec`
SourceSpec describes one computed answer. Reads are the kinds of records that make it old.
```go
type SourceSpec struct {
	Name		string
	Params, Fields	[]value.Property
	Reads		[]string
}
```

#### `type SourceUse`
```go
type SourceUse struct {
	Name, From	string
	Args		value.Fields
}
```

#### `type Template`
Template is a view that is ready to be bound.
```go
type Template struct {
	// contains filtered or unexported fields
}
```

#### `type TemplateInfo`
TemplateInfo describes a template that a part may Use.
```go
type TemplateInfo struct {
	ID	string
	Origin	value.Origin
	Params	[]value.Property
	Uses	[]string
}
```

#### `type TerminalCells`
```go
type TerminalCells struct {
	Grid value.CellGrid
}
```

#### `type TextRun`
TextRun is a piece of one line, or of more when Wrap is set. One that is too long ends with "…", or is just cut. One that repeats fills the line.
```go
type TextRun struct {
	Text			string
	Style			value.Style
	Target			value.ScopeRef
	Cut, Wrap, Repeat	bool
}
```
- `func RunsOf(p Payload) ([]TextRun, bool)` — RunsOf is the text of a leaf, and false for a node of another kind.

#### `type TextRuns`
```go
type TextRuns struct {
	Runs []TextRun
}
```

#### `type Track`
```go
type Track struct {
	Kind		TrackKind
	Size, Min, Max	int
}
```

#### `type TrackKind`
```go
type TrackKind uint8
```

#### `type ViewNode`
ViewNode is one node of a tree that is ready to be laid out.
```go
type ViewNode struct {
	ID		value.NodeID
	Key		string
	Kind		NodeKind
	Layout		Layout
	Style		value.Style
	Traits		[]value.TraitID
	Scope		value.ScopeRef
	ThemeScope	string
	Content		Payload
	Children	[]ViewNode
}
```
- `func (n *ViewNode) Is(name value.NodeID) bool` — Is compares the name without making it.
- `func (n *ViewNode) Name() value.NodeID` — Name tells a node from all others: its place, and the key of its row.

#### `type ViewPart`
ViewPart is one part of a view. Use is a primitive or a template, Each repeats the part for the rows of a collection, and When leaves it out unless a guard holds.
```go
type ViewPart struct {
	Use, ID, Each, When	string
	Args			value.Fields
	Children		[]ViewPart
}
```

#### `type ViewRecord`
ViewRecord is a view as data.
```go
type ViewRecord struct {
	ID	string
	Shape	string
	Sources	[]SourceUse
	Root	ViewPart
}
```

#### `type Views`
```go
type Views interface {
	Compile(rec ViewRecord) (Template, []Problem)
	Bind(t Template, in BindInput) ViewNode	// no I/O; same input, same tree
	RegisterSource(spec SourceSpec, fn SourceFunc) error
	RegisterCanvas(name string, fn CanvasFunc) error
	Sources() []SourceSpec
	Templates() []TemplateInfo
	Explain(t Template, node value.NodeID) Explanation	// where a node comes from
}
```
- `func New() Views` — New knows the built-in templates, and no source or canvas.

#### `type Window`
Window is the payload of a Scroll: which items its children are.
```go
type Window struct {
	value.ScrollWindow
}
```

