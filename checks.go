package teakit

import (
	"fmt"
	"slices"
)

// CheckOrigin records an explicit and a retained automatic choice. Checking
// all may set Direct without losing Auto, so Clear can still keep that row.
type CheckOrigin struct {
	Direct, Auto bool
}

// CloseChecks expands direct and retained automatic choices through their
// prerequisites, updating checked and origins in place. Supply one entry per
// option in each slice. Checked supplies the current state of read-only rows;
// seed their origins along with the other choices. Excluded slots are left
// alone. An error leaves both slices unchanged.
func CloseChecks(options []Option, checked []bool, origins []CheckOrigin) error {
	if err := checkOrder(options); err != nil {
		return err
	}
	p := copyChecks(checked, origins)
	if err := p.close(options, nil); err != nil {
		return err
	}
	return p.publish(options, checked, origins)
}

// checkOrder protects the reverse addition and forward removal passes. They
// can visit each edge once only if it points to an earlier option.
func checkOrder(options []Option) error {
	for i, o := range options {
		if o.Excluded {
			continue
		}
		for _, dep := range o.Requires {
			if dep < 0 || dep >= i {
				return fmt.Errorf("%s: prerequisite index %d must name an earlier option", o.Label, dep)
			}
		}
	}
	return nil
}

// checkPlan holds the candidate until the whole change can be published.
type checkPlan struct {
	checked []bool
	origins []CheckOrigin
}

func copyChecks(checked []bool, origins []CheckOrigin) checkPlan {
	return checkPlan{slices.Clone(checked), slices.Clone(origins)}
}

// close expands all checked rows, or just the roots marked in expand and
// their prerequisites. The latter leaves unrelated baseline choices alone.
func (p checkPlan) close(options []Option, expand []bool) error {
	for i, o := range options {
		if !o.Excluded {
			p.checked[i] = p.origins[i].Direct || p.origins[i].Auto
		}
	}
	for i := len(options) - 1; i >= 0; i-- {
		o := options[i]
		if o.Excluded || !p.checked[i] || expand != nil && !expand[i] {
			continue
		}
		for _, dep := range o.Requires {
			if options[dep].Excluded {
				return fmt.Errorf("%s requires %s, which is not available.", o.Label, options[dep].Label)
			}
			if expand != nil {
				expand[dep] = true
			}
			if !p.checked[dep] {
				p.checked[dep], p.origins[dep].Auto = true, true
			}
		}
	}
	return nil
}

func (p checkPlan) remove(options []Option, i int, cascade bool) {
	p.checked[i], p.origins[i] = false, CheckOrigin{}
	if !cascade {
		return
	}
	removed := make([]bool, len(options))
	removed[i] = true
	for j := i + 1; j < len(options); j++ {
		if options[j].Excluded {
			continue
		}
		for _, dep := range options[j].Requires {
			if removed[dep] {
				removed[j], p.checked[j], p.origins[j] = true, false, CheckOrigin{}
				break
			}
		}
	}
}

func (p checkPlan) publish(options []Option, checked []bool, origins []CheckOrigin) error {
	for i, o := range options {
		if o.ReadOnly != "" && checked[i] != p.checked[i] {
			return fmt.Errorf("%s: %s", o.Label, o.ReadOnly)
		}
	}
	copy(checked, p.checked)
	copy(origins, p.origins)
	return nil
}

// clearRefusal allows an incomplete baseline but does not let Clear remove
// a prerequisite of a read-only row that has to stay checked.
func (p checkPlan) clearRefusal(options []Option, before []bool) error {
	for i, o := range options {
		if o.Excluded || o.ReadOnly == "" || !p.checked[i] {
			continue
		}
		for _, dep := range o.Requires {
			if before[dep] && !p.checked[dep] {
				return fmt.Errorf("%s: %s", o.Label, o.ReadOnly)
			}
		}
	}
	return nil
}

// requiredBy names selected immediate dependents in input order.
func requiredBy(options []Option, checked []bool, i int) []string {
	var names []string
	for j := i + 1; j < len(options); j++ {
		if checked[j] && !options[j].Excluded && slices.Contains(options[j].Requires, i) {
			names = append(names, options[j].Label)
		}
	}
	return names
}
