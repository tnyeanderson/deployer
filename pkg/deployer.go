package deployer

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"
	"syscall"
)

// Config is a list of items to deploy and any global configurations.
type Config struct {
	Items []Item
}

// Deploy applies each item's contents, ownership, and permissions.
func (c *Config) Deploy() error {
	for _, i := range c.Items {
		if err := i.Deploy(); err != nil {
			return err
		}
	}
	return nil
}

// Gather updates the source with the content from the destination for each
// [Item]. This is useful when the source is in a git repo and the destination
// may have changed, so the live changes can be captured.
func (c *Config) Gather() error {
	for _, i := range c.Items {
		if err := i.Reverse().UpdateContents(); err != nil {
			return err
		}
	}
	return nil
}

// Item is a file or directory path to be deployed.
type Item struct {
	Source      string
	Destination string
	Permissions fs.FileMode
	Owner       string
	Group       string
	// TODO: Handle recursion
	Recursive bool
}

// Diff returns a [Diff] if the Source and Destination are different in any
// way. If there are no differences, it returns nil. If errors are encountered
// while evaluating differences, an error is returned.
func (i *Item) Diff() (*Diff, error) {
	isDifferent := false
	diff := &Diff{
		Source:      i.Source,
		Destination: i.Destination,
	}

	src, err := os.Open(i.Source)
	if err != nil {
		return nil, err
	}
	dest, err := os.Open(i.Destination)
	if err != nil {
		return nil, err
	}

	srcStat, err := src.Stat()
	if err != nil {
		return nil, err
	}
	diff.SoucePermissions = srcStat.Mode()
	// TODO: UID vs name
	diff.SourceOwner = fmt.Sprint(srcStat.Sys().(*syscall.Stat_t).Uid)
	diff.SourceGroup = fmt.Sprint(srcStat.Sys().(*syscall.Stat_t).Gid)

	destStat, err := dest.Stat()
	if err != nil {
		return nil, err
	}
	diff.DestinationPermissions = destStat.Mode()
	// TODO: UID vs name
	diff.DestinationOwner = fmt.Sprint(destStat.Sys().(*syscall.Stat_t).Uid)
	diff.DestinationGroup = fmt.Sprint(destStat.Sys().(*syscall.Stat_t).Gid)

	isDifferent = diff.isDifferent()

	// Check contents
	srcContents, err := io.ReadAll(src)
	if err != nil {
		return nil, err
	}
	diff.SourceContents = srcContents

	destContents, err := io.ReadAll(dest)
	if err != nil {
		return nil, err
	}
	diff.DestinationContents = destContents

	if !bytes.Equal(srcContents, destContents) {
		return diff, nil
	}

	if isDifferent {
		return diff, nil
	}
	return nil, nil
}

// Deploy writes the contents of Source to Destination, and updates ownership
// and permissions.
func (i *Item) Deploy() error {
	if err := i.UpdateContents(); err != nil {
		return err
	}
	// TODO: Write this
	return fmt.Errorf("not implemented")
}

// UpdateContents writes the contents of Source to Destination.
func (i *Item) UpdateContents() error {
	src, err := os.Open(i.Source)
	if err != nil {
		return err
	}
	defer src.Close()

	dest, err := os.Create(i.Destination)
	if err != nil {
		return err
	}
	defer dest.Close()

	_, err = io.Copy(dest, src)
	if err != nil {
		return err
	}
	return nil
}

// Reverse returns a new [Item] with the Source and Destination reversed.
func (i *Item) Reverse() *Item {
	return &Item{
		Source:      i.Destination,
		Destination: i.Source,
		Permissions: i.Permissions,
		Owner:       i.Owner,
		Group:       i.Group,
		Recursive:   i.Recursive,
	}
}

// Diff represents the difference between a Source and a Destination.
type Diff struct {
	Source                 string
	Destination            string
	SourceContents         []byte
	DestinationContents    []byte
	SoucePermissions       fs.FileMode
	DestinationPermissions fs.FileMode
	SourceOwner            string
	DestinationOwner       string
	SourceGroup            string
	DestinationGroup       string
}

// String returns a pretty-printed version of a [Diff].
func (d Diff) String() string {
	diffs := []string{}
	if !bytes.Equal(d.SourceContents, d.DestinationContents) {
		diffs = append(diffs, "TODO: contents differ")
	}
	if o, n := d.SoucePermissions, d.DestinationPermissions; o != n {
		diffs = append(diffs, fmt.Sprintf("permissions changed %s -> %s", o.String(), n.String()))
	}
	if o, n := d.SourceOwner, d.DestinationOwner; o != n {
		diffs = append(diffs, fmt.Sprintf("owner changed %s -> %s", o, n))
	}
	if o, n := d.SourceGroup, d.DestinationGroup; o != n {
		diffs = append(diffs, fmt.Sprintf("group changed %s -> %s", o, n))
	}
	if len(diffs) == 0 {
		return ""
	}
	header := fmt.Sprintf("changed: %s -> %s", d.Source, d.Destination)
	diffs = append([]string{header}, diffs...)
	return strings.Join(diffs, `\n`)
}

func (d *Diff) isDifferent() bool {
	if !bytes.Equal(d.SourceContents, d.DestinationContents) {
		return true
	}
	if d.SoucePermissions != d.DestinationPermissions {
		return true
	}
	if d.SourceOwner != d.DestinationOwner {
		return true
	}
	if d.SourceGroup != d.DestinationGroup {
		return true
	}
	return false
}
