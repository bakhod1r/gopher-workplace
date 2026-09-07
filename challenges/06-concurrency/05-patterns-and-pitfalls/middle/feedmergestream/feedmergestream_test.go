package feedmergestream

import (
	"reflect"
	"sort"
	"strconv"
	"testing"
)

func render(source, post string) string { return source + "/" + post }

func closedDone() chan struct{} {
	done := make(chan struct{})
	close(done)
	return done
}

func TestMergeFeeds(t *testing.T) {
	open := make(chan struct{})
	defer close(open)

	cases := []struct {
		name  string
		done  <-chan struct{}
		feeds map[string][]string
		want  []string
	}{
		{"two_sources", open, map[string][]string{"tw": {"a"}, "fb": {"b"}},
			[]string{"fb/b", "tw/a"}},
		{"uneven_sources", open, map[string][]string{"tw": {"a", "b", "c"}, "fb": {"z"}},
			[]string{"fb/z", "tw/a", "tw/b", "tw/c"}},
		{"single_source", open, map[string][]string{"rss": {"p1", "p2"}},
			[]string{"rss/p1", "rss/p2"}},
		{"empty_source_contributes_nothing", open, map[string][]string{"tw": {}, "fb": {"b"}},
			[]string{"fb/b"}},
		{"no_sources", open, nil, []string{}},
		{"timeline_closed", closedDone(), map[string][]string{"tw": {"a"}, "fb": {"b"}}, []string{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := MergeFeeds(tc.done, tc.feeds, render)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("MergeFeeds() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestMergeFeedsLosesNothing(t *testing.T) {
	const sources, perSource = 12, 60

	feeds := map[string][]string{}
	var want []string
	for s := 0; s < sources; s++ {
		source := "src-" + strconv.Itoa(s)
		posts := make([]string, perSource)
		for i := range posts {
			posts[i] = "post-" + strconv.Itoa(i)
			want = append(want, render(source, posts[i]))
		}
		feeds[source] = posts
	}
	sort.Strings(want)

	open := make(chan struct{})
	defer close(open)

	got := MergeFeeds(open, feeds, render)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("MergeFeeds() merged %d posts, want %d with none lost or duplicated", len(got), len(want))
	}
}
