package uci

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_Option_Unit(t *testing.T) {
	// Arrange
	o := Option{name: "dns", list: []string{"8.8.8.8", "1.1.1.1"}}

	// Assert
	require.Equal(t, "dns", o.Name())
	require.Equal(t, "8.8.8.8", o.Value())
	require.Equal(t, []string{"8.8.8.8", "1.1.1.1"}, o.List())

	// Act: change the returned list.
	list := o.List()
	list[0] = "changed"

	// Assert: the option is unchanged.
	require.Equal(t, []string{"8.8.8.8", "1.1.1.1"}, o.List())
}

func Test_Option_Empty_Unit(t *testing.T) {
	// Arrange
	o := Option{name: "empty"}

	// Assert
	require.Equal(t, "empty", o.Name())
	require.Equal(t, "", o.Value())
	require.Nil(t, o.List())
}

func Test_Section_Unit(t *testing.T) {
	// Arrange
	s := Section{
		id: "lan",
		tt: "interface",
		options: []Option{
			{name: "proto", list: []string{"static"}},
			{name: "dns", list: []string{"8.8.8.8", "1.1.1.1"}},
		},
	}

	// Assert
	require.Equal(t, "lan", s.ID())
	require.Equal(t, "interface", s.Type())
	require.Equal(t, s.options, s.All())

	// Act: change the returned options.
	all := s.All()
	all[0] = Option{name: "changed"}

	// Assert: the section is unchanged.
	require.Equal(t, "proto", s.All()[0].Name())

	// Act & Assert: lookups.
	proto, ok := s.Option("proto")
	require.True(t, ok)
	require.Equal(t, "static", proto.Value())

	_, ok = s.Option("missing")
	require.False(t, ok)

	_, ok = s.Option(" ")
	require.False(t, ok)
}

func Test_Section_Empty_Unit(t *testing.T) {
	// Arrange
	s := Section{}

	// Assert
	require.Equal(t, "", s.ID())
	require.Equal(t, "", s.Type())
	require.Nil(t, s.All())

	_, ok := s.Option("proto")
	require.False(t, ok)
}

func Test_Config_Unit(t *testing.T) {
	// Arrange
	lan := Section{id: "lan", tt: "interface", options: []Option{{name: "proto", list: []string{"static"}}}}
	wan := Section{id: "wan", tt: "interface", options: []Option{{name: "proto", list: []string{"dhcp"}}}}
	br := Section{id: "br", tt: "device", options: []Option{{name: "name", list: []string{"br-lan"}}}}

	c := Config{
		sections: []Section{lan, wan, br},
		types: map[string][]string{
			"interface": {"wan", "lan"},
			"device":    {"br"},
			"ghost":     {"ghost"},
		},
	}

	// Assert: All.
	require.Equal(t, c.sections, c.All())

	// Act: change the returned sections.
	all := c.All()
	all[0] = Section{id: "changed"}

	// Assert: the config is unchanged.
	require.Equal(t, "lan", c.All()[0].ID())

	// Act & Assert: Section.
	got, ok := c.Section("wan")
	require.True(t, ok)
	require.Equal(t, "wan", got.ID())

	_, ok = c.Section("missing")
	require.False(t, ok)

	_, ok = c.Section(" ")
	require.False(t, ok)

	// Act & Assert: FilterByType.
	interfaces, ok := c.FilterByType("interface")
	require.True(t, ok)
	require.Equal(t, []Section{lan, wan}, interfaces)

	devices, ok := c.FilterByType("device")
	require.True(t, ok)
	require.Equal(t, []Section{br}, devices)

	_, ok = c.FilterByType("missing")
	require.False(t, ok)

	_, ok = c.FilterByType("ghost")
	require.False(t, ok)

	_, ok = c.FilterByType("")
	require.False(t, ok)
}

func Test_Config_Zero_Unit(t *testing.T) {
	// Arrange
	c := Config{}

	// Assert
	require.Nil(t, c.All())

	_, ok := c.Section("lan")
	require.False(t, ok)

	_, ok = c.FilterByType("interface")
	require.False(t, ok)
}
