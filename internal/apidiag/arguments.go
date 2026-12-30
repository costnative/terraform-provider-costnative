package apidiag

import (
	"context"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// argument is where a refused field stands in the configuration.
type argument struct {
	path path.Path
	// name is what the message calls it: the argument's own name, or the API's where path is only the
	// argument that holds the field, as for one inside a JSON query.
	name string
}

// arguments finds the arguments of one resource or data source by the API's names.
type arguments struct {
	typ attr.Type
	// writable reports whether a configuration can set the attribute at a path.
	writable func(path.Path) bool
	renames  map[string][]string
	// config is the configuration of the call, null where the call has none.
	config tftypes.Value
}

// segment is one name of a field's path with the indexes and keys behind it, as `rules[1]`.
type segment struct {
	name string
	keys []string
}

var segmentForm = regexp.MustCompile(`^([^\[\]]+)((?:\[[^\[\]]*\])*)$`)

// segments reads a path such as `rules[1].provider`, or nothing where it names no field.
func segments(field string) []segment {
	var read []segment
	for part := range strings.SplitSeq(field, ".") {
		form := segmentForm.FindStringSubmatch(part)
		if form == nil {
			return nil
		}
		next := segment{name: form[1]}
		if form[2] != "" {
			next.keys = strings.Split(strings.Trim(form[2], "[]"), "][")
		}
		read = append(read, next)
	}
	return read
}

// plainName is a name without what tells the API's spelling from Terraform's: bigQueryTable is bigquery_table.
func plainName(name string) string {
	return strings.ToLower(strings.ReplaceAll(name, "_", ""))
}

func sameName(a, b string) bool { return plainName(a) == plainName(b) }

// find is the argument a field of the request comes from, and false where the configuration has none.
func (a arguments) find(field string) (argument, bool) {
	var first *argument
	candidates := a.renamed(segments(field))
	for _, candidate := range candidates {
		found, exact := a.walk(candidate)
		if len(found.path.Steps()) == 0 {
			continue
		}
		if !exact {
			found.name = field
		}
		if len(candidates) == 1 || (exact && a.written(found.path)) {
			return found, true
		}
		if first == nil {
			first = &found
		}
	}
	if first == nil {
		return argument{}, false
	}
	// None of them is written, so the message keeps the API's name instead of guessing which was meant.
	return argument{path: rootOf(first.path), name: field}, true
}

func rootOf(p path.Path) path.Path {
	for len(p.Steps()) > 1 {
		p = p.ParentPath()
	}
	return p
}

// renamed is the field's path in Terraform's words, once for each argument that may hold it, by the longest
// entry of the renames that begins it.
func (a arguments) renamed(field []segment) [][]segment {
	for length := len(field); length > 0; length-- {
		names := make([]string, length)
		for i, s := range field[:length] {
			names[i] = s.name
		}
		targets, ok := a.renames[strings.Join(names, ".")]
		if !ok {
			continue
		}
		moved := make([][]segment, 0, len(targets))
		for _, target := range targets {
			var to []segment
			for i, name := range strings.FieldsFunc(target, func(r rune) bool { return r == '.' }) {
				next := segment{name: name}
				// An index stays with the list both spell alike, as in grants[1].principal.id.
				if i < length && sameName(name, field[i].name) {
					next.keys = field[i].keys
				}
				to = append(to, next)
			}
			moved = append(moved, slices.Concat(to, field[length:]))
		}
		return moved
	}
	return [][]segment{field}
}

// walk follows field through the schema as far as the schema has it, and reports whether that was all the way.
// The path stops at a set, whose elements have no index, and at a list or a map the field gives no usable one
// for. The name goes on.
func (a arguments) walk(field []segment) (argument, bool) {
	var found argument
	typ, stopped := a.typ, false
	for _, s := range field {
		if element, isMap := elementOf(typ); element != nil {
			if _, nested := element.(attr.TypeWithAttributeTypes); isMap && !nested && !stopped && len(s.keys) == 0 {
				// A key of a map is the customer's own word and is taken as it is.
				found.path = found.path.AtMapKey(s.name)
				found.name = found.path.String()
				typ = element
				continue
			}
			typ, stopped = element, true
		}
		object, ok := typ.(attr.TypeWithAttributeTypes)
		if !ok {
			return found, false
		}
		name, ok := attributeNamed(object.AttributeTypes(), s.name)
		if !ok {
			return found, false
		}
		if !stopped {
			next := found.path.AtName(name)
			if !a.writable(next) {
				return found, false
			}
			found.path = next
		}
		found.name = strings.TrimPrefix(found.name+"."+name, ".")
		typ = object.AttributeTypes()[name]
		for _, key := range s.keys {
			element, isMap := elementOf(typ)
			if element == nil {
				return found, false
			}
			if !stopped {
				at, ok := elementAt(found.path, typ, element, isMap, key)
				if ok {
					found.path = at
					found.name = at.String()
				}
				stopped = !ok
			}
			typ = element
		}
	}
	return found, true
}

// elementOf is the type of a collection's elements, nil for a type that is none, and whether it is a map.
func elementOf(typ attr.Type) (attr.Type, bool) {
	collection, ok := typ.(attr.TypeWithElementType)
	if !ok {
		return nil, false
	}
	_, isMap := typ.(basetypes.MapTypable)
	return collection.ElementType(), isMap
}

// elementAt is the path of the element key names, and false where the collection has no such element: a set's
// have no index, and a number behind a map counts the list the API holds it in, unless the map is one of plain
// values, whose key it can be.
func elementAt(p path.Path, typ, element attr.Type, isMap bool, key string) (path.Path, bool) {
	index, err := strconv.ParseInt(key, 10, 32)
	if isMap {
		_, nested := element.(attr.TypeWithAttributeTypes)
		inner, _ := elementOf(element)
		return p.AtMapKey(key), err != nil || (!nested && inner == nil)
	}
	_, isList := typ.(basetypes.ListTypable)
	return p.AtListIndex(int(index)), isList && err == nil && index >= 0
}

func attributeNamed(attributes map[string]attr.Type, field string) (string, bool) {
	for name := range attributes {
		if sameName(name, field) {
			return name, true
		}
	}
	if name, ok := anywhere[field]; ok {
		_, ok = attributes[name]
		return name, ok
	}
	return "", false
}

// written reports whether the configuration sets the argument at p.
func (a arguments) written(p path.Path) bool {
	at := tftypes.NewAttributePath()
	for _, step := range p.Steps() {
		switch step := step.(type) {
		case path.PathStepAttributeName:
			at = at.WithAttributeName(string(step))
		case path.PathStepElementKeyInt:
			at = at.WithElementKeyInt(int(step))
		case path.PathStepElementKeyString:
			at = at.WithElementKeyString(string(step))
		default:
			return false
		}
	}
	found, _, err := tftypes.WalkAttributePath(a.config, at)
	value, ok := found.(tftypes.Value)
	return err == nil && ok && !value.IsNull()
}

// writable reports whether a configuration can set the attribute at a path of a schema, given the schema's own
// lookup. The type it answers is internal to the framework, so it is named by what it can do.
func writable[A interface {
	IsOptional() bool
	IsRequired() bool
}](
	ctx context.Context, attributeAt func(context.Context, path.Path) (A, diag.Diagnostics),
) func(path.Path) bool {
	return func(p path.Path) bool {
		attribute, diags := attributeAt(ctx, p)
		return !diags.HasError() && (attribute.IsOptional() || attribute.IsRequired())
	}
}
