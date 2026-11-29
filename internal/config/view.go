package config

// Grouping is how the service list is split into sections.
type Grouping string

const (
	GroupFolder Grouping = "folder"
	GroupKind   Grouping = "kind"
	GroupStatus Grouping = "status"
	GroupNone   Grouping = "none"
)

var nextGroup = map[Grouping]Grouping{GroupFolder: GroupKind, GroupKind: GroupStatus, GroupStatus: GroupNone, GroupNone: GroupFolder}

// Next is the grouping the view menu cycles to.
func (g Grouping) Next() Grouping { return nextGroup[g] }

// Sorting is the order of services within a section.
type Sorting string

const (
	SortRecent Sorting = "recent"
	SortUsed   Sorting = "used"
	SortName   Sorting = "name"
	SortStatus Sorting = "status"
)

var (
	nextSort  = map[Sorting]Sorting{SortRecent: SortUsed, SortUsed: SortName, SortName: SortStatus, SortStatus: SortRecent}
	sortNames = map[Sorting]string{SortRecent: "recently used", SortUsed: "most used", SortName: "name", SortStatus: "status"}
)

// Next is the sort order the view menu cycles to.
func (s Sorting) Next() Sorting { return nextSort[s] }

// Label is how the sort order is named on screen.
func (s Sorting) Label() string { return sortNames[s] }

// View is how the service list looked when last changed, so upkeep opens the same way.
type View struct {
	Group       Grouping `json:"group"`
	Sort        Sorting  `json:"sort"`
	RunningOnly bool     `json:"runningOnly"`
	Sidebar     bool     `json:"sidebar"`
	// SidebarWidth is the columns the service list takes, borders included; [ and ] change it.
	SidebarWidth int  `json:"sidebarWidth"`
	Wrap         bool `json:"wrap"`
	// Timestamps shows the time each log line arrived.
	Timestamps bool `json:"timestamps"`
	Notify     bool `json:"notify"`
}

// DefaultView is how the list looks the first time.
func DefaultView() View {
	return View{Group: GroupFolder, Sort: SortRecent, Sidebar: true, SidebarWidth: 44, Notify: true}
}
