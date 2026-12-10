package uci

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_Option_Unit(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		option    Option
		wantName  string
		wantValue string
		wantList  []string
	}{
		// populated option
		{
			name:      "populated",
			option:    Option{name: "dns", list: []string{"8.8.8.8", "1.1.1.1"}},
			wantName:  "dns",
			wantValue: "8.8.8.8",
			wantList:  []string{"8.8.8.8", "1.1.1.1"},
		},

		// option without values
		{
			name:      "empty",
			option:    Option{name: "empty"},
			wantName:  "empty",
			wantValue: "",
			wantList:  nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			require.Equal(t, tt.wantName, tt.option.Name())
			require.Equal(t, tt.wantValue, tt.option.Value())
			require.Equal(t, tt.wantList, tt.option.List())
		})
	}

	t.Run("List returns a copy", func(t *testing.T) {
		t.Parallel()

		// Arrange
		o := Option{name: "dns", list: []string{"8.8.8.8", "1.1.1.1"}}

		// Act: change the returned list.
		list := o.List()
		list[0] = "changed"

		// Assert: the option is unchanged.
		require.Equal(t, []string{"8.8.8.8", "1.1.1.1"}, o.List())
	})
}

func Test_Section_Unit(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		section Section
		wantID  string
		wantTT  string
		wantAll []Option
	}{
		// populated section
		{
			name: "populated",
			section: Section{
				id: "lan",
				tt: "interface",
				options: []Option{
					{name: "proto", list: []string{"static"}},
					{name: "dns", list: []string{"8.8.8.8", "1.1.1.1"}},
				},
			},
			wantID: "lan",
			wantTT: "interface",
			wantAll: []Option{
				{name: "proto", list: []string{"static"}},
				{name: "dns", list: []string{"8.8.8.8", "1.1.1.1"}},
			},
		},

		// section without options
		{
			name:    "empty",
			section: Section{},
			wantID:  "",
			wantTT:  "",
			wantAll: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			require.Equal(t, tt.wantID, tt.section.ID())
			require.Equal(t, tt.wantTT, tt.section.Type())
			require.Equal(t, tt.wantAll, tt.section.All())
		})
	}

	t.Run("All returns a copy", func(t *testing.T) {
		t.Parallel()

		// Arrange
		s := Section{
			id:      "lan",
			tt:      "interface",
			options: []Option{{name: "proto", list: []string{"static"}}},
		}

		// Act: change the returned options.
		all := s.All()
		all[0] = Option{name: "changed"}

		// Assert: the section is unchanged.
		require.Equal(t, "proto", s.All()[0].Name())
	})

	t.Run("Option lookups", func(t *testing.T) {
		t.Parallel()

		s := Section{
			id: "lan",
			tt: "interface",
			options: []Option{
				{name: "proto", list: []string{"static"}},
			},
		}

		tests := []struct {
			name   string
			option string
			want   string
			ok     bool
		}{
			// existing option
			{name: "present", option: "proto", want: "static", ok: true},

			// missing or blank names
			{name: "missing", option: "missing", want: "", ok: false},
			{name: "blank", option: " ", want: "", ok: false},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				got, ok := s.Option(tt.option)

				require.Equal(t, tt.ok, ok)
				require.Equal(t, tt.want, got.Value())
			})
		}
	})
}

func Test_Config_Unit(t *testing.T) {
	t.Parallel()

	lan := Section{id: "lan", tt: "interface", options: []Option{{name: "proto", list: []string{"static"}}}}
	wan := Section{id: "wan", tt: "interface", options: []Option{{name: "proto", list: []string{"dhcp"}}}}
	br := Section{id: "br", tt: "device", options: []Option{{name: "name", list: []string{"br-lan"}}}}

	config := Config{
		sections: []Section{lan, wan, br},
		types: map[string][]string{
			"interface": {"wan", "lan"},
			"device":    {"br"},
			"ghost":     {"ghost"},
		},
	}

	t.Run("All", func(t *testing.T) {
		t.Parallel()

		require.Equal(t, config.sections, config.All())
	})

	t.Run("All returns a copy", func(t *testing.T) {
		t.Parallel()

		// Act: change the returned sections.
		all := config.All()
		all[0] = Section{id: "changed"}

		// Assert: the config is unchanged.
		require.Equal(t, "lan", config.All()[0].ID())
	})

	t.Run("Section", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name string
			id   string
			want string
			ok   bool
		}{
			// existing section
			{name: "present", id: "wan", want: "wan", ok: true},

			// missing or blank identifiers
			{name: "missing", id: "missing", want: "", ok: false},
			{name: "blank", id: " ", want: "", ok: false},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				got, ok := config.Section(tt.id)

				require.Equal(t, tt.ok, ok)
				require.Equal(t, tt.want, got.ID())
			})
		}
	})

	t.Run("FilterByType", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name string
			tt   string
			want []Section
			ok   bool
		}{
			// types with sections
			{name: "interface", tt: "interface", want: []Section{lan, wan}, ok: true},
			{name: "device", tt: "device", want: []Section{br}, ok: true},

			// missing, indexed but absent, and blank types
			{name: "missing", tt: "missing", want: nil, ok: false},
			{name: "indexed but absent", tt: "ghost", want: nil, ok: false},
			{name: "blank", tt: "", want: nil, ok: false},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				got, ok := config.FilterByType(tt.tt)

				require.Equal(t, tt.ok, ok)
				require.Equal(t, tt.want, got)
			})
		}
	})

	t.Run("zero config", func(t *testing.T) {
		t.Parallel()

		var zero Config

		require.Nil(t, zero.All())

		_, ok := zero.Section("lan")
		require.False(t, ok)

		_, ok = zero.FilterByType("interface")
		require.False(t, ok)
	})
}
