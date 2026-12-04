package account

import (
	"maps"
	"slices"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/yellowdogai/yellowdog-sdk-go/model"
	"github.com/yellowdogai/yellowdog-sdk-go/optional"
)

func TestFilterUsers(t *testing.T) {
	users := []userModel{
		testUser("alice-internal", "alice@example.com", userTypeInternal),
		testUser("alice-external", "Alice@Example.com", userTypeExternal),
		testUser("bob", "bob@example.com", userTypeInternal),
		testUser("kate", "kate@example.com", userTypeInternal),
		{Id: types.StringValue("no-email"), Email: types.StringNull(), Type: types.StringValue(userTypeInternal)},
	}
	tests := map[string]struct {
		emails      types.Set
		userType    types.String
		want        []string
		wantMatches map[string]int
	}{
		"no filters": {
			emails:   types.SetNull(types.StringType),
			userType: types.StringNull(),
			want:     []string{"alice-internal", "alice-external", "bob", "kate", "no-email"},
		},
		"emails ignore case": {
			emails:   stringSet("ALICE@example.com"),
			userType: types.StringNull(),
			want:     []string{"alice-internal", "alice-external"},
		},
		"emails ignore only ASCII case": {
			// Unicode case mapping lowercases the Kelvin sign to k
			emails:   stringSet("\u212aate@example.com"),
			userType: types.StringNull(),
			want:     []string{},
		},
		"emails ignore surrounding whitespace": {
			emails:   stringSet(" bob@example.com\r\n"),
			userType: types.StringNull(),
			want:     []string{"bob"},
		},
		"emails match whole emails": {
			emails:   stringSet("ob@example.com"),
			userType: types.StringNull(),
			want:     []string{},
		},
		"emails differing only by case list each user once": {
			emails:      stringSet("alice@example.com", "ALICE@EXAMPLE.COM"),
			userType:    types.StringNull(),
			want:        []string{"alice-internal", "alice-external"},
			wantMatches: map[string]int{"alice@example.com": 2},
		},
		"matches count every distinct email": {
			emails:      stringSet("alice@example.com", "bob@example.com", "carol@example.com"),
			userType:    types.StringNull(),
			want:        []string{"alice-internal", "alice-external", "bob"},
			wantMatches: map[string]int{"alice@example.com": 2, "bob@example.com": 1, "carol@example.com": 0},
		},
		"empty emails list no users": {
			emails:   stringSet(),
			userType: types.StringNull(),
			want:     []string{},
		},
		"blank emails match no users": {
			emails:   stringSet("", " "),
			userType: types.StringNull(),
			want:     []string{},
		},
		"type": {
			emails:   types.SetNull(types.StringType),
			userType: types.StringValue(userTypeExternal),
			want:     []string{"alice-external"},
		},
		"emails and type": {
			emails:      stringSet("alice@example.com"),
			userType:    types.StringValue(userTypeInternal),
			want:        []string{"alice-internal"},
			wantMatches: map[string]int{"alice@example.com": 1},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			filtered, matches := filterUsers(users, tt.emails, tt.userType)
			var got []string
			for _, user := range filtered {
				got = append(got, user.Id.ValueString())
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("filterUsers() users = %v, want %v", got, tt.want)
			}
			if tt.wantMatches != nil && !maps.Equal(matches, tt.wantMatches) {
				t.Errorf("filterUsers() matches = %v, want %v", matches, tt.wantMatches)
			}
		})
	}
}

func TestDuplicateMatches(t *testing.T) {
	tests := map[string]struct {
		matchesByEmail map[string]int
		want           string
	}{
		"no duplicates": {
			matchesByEmail: map[string]int{"alice@example.com": 1, "bob@example.com": 0},
			want:           "",
		},
		"duplicates": {
			matchesByEmail: map[string]int{"bob@example.com": 3, "alice@example.com": 2, "carol@example.com": 1},
			want: "2 of 3 emails matched more than one user:\n" +
				"- alice@example.com: 2 users\n" +
				"- bob@example.com: 3 users\n\n" +
				"Set type to narrow the matches, or set allow_duplicate_matches to true to list every matching user.",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if got := duplicateMatches(tt.matchesByEmail); got != tt.want {
				t.Errorf("duplicateMatches() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestUserFromSDK(t *testing.T) {
	tests := map[string]struct {
		user model.User
		want userModel
	}{
		"internal": {
			user: &model.InternalUser{Id: optional.Of("1"), Name: "name", Email: optional.Of("alice@example.com")},
			want: testUser("1", "alice@example.com", userTypeInternal),
		},
		"external": {
			user: &model.ExternalUser{Id: optional.Of("1"), Name: "name", Email: optional.Of("alice@example.com")},
			want: testUser("1", "alice@example.com", userTypeExternal),
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := userFromSDK(tt.user)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("userFromSDK() = %v, want %v", got, tt.want)
			}
		})
	}
}

func testUser(id, email, userType string) userModel {
	return userModel{
		Id:    types.StringValue(id),
		Name:  types.StringValue("name"),
		Email: types.StringValue(email),
		Type:  types.StringValue(userType),
	}
}

func stringSet(values ...string) types.Set {
	elements := []attr.Value{}
	for _, value := range values {
		elements = append(elements, types.StringValue(value))
	}
	return types.SetValueMust(types.StringType, elements)
}
