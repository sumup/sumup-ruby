package main

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

func deprecationNotice(raw object) string {
	details := asObject(raw.get("x-deprecation"))
	var parts []string
	description := cmp.Or(strings.TrimSpace(asString(details.get("description"))), asString(raw.get("x-deprecation-notice")))
	if description = strings.Join(strings.Fields(description), " "); description != "" {
		parts = append(parts, description)
	}
	if date := asString(details.get("date")); date != "" {
		parts = append(parts, "Deprecation on "+date+".")
	}
	if sunset := asString(details.get("sunset")); sunset != "" {
		parts = append(parts, "Sunset on "+sunset+".")
	}
	if successor := asString(details.get("successor-version")); successor != "" {
		parts = append(parts, "Use "+successor+" instead.")
	}
	if documentation := asString(details.get("documentation")); documentation != "" {
		parts = append(parts, "See "+documentation)
	}
	notice := strings.Join(parts, " ")
	if truth(raw.get("deprecated")) {
		return "@deprecated " + cmp.Or(notice, "This API operation is deprecated.")
	}
	return notice
}

func orderedParameters(op operation) []object {
	params := slices.Clone(op.parameters)
	slices.SortStableFunc(params, func(a, b object) int {
		return cmp.Compare(boolRank(truth(a.get("required"))), boolRank(truth(b.get("required"))))
	})
	return params
}
func boolRank(value bool) int {
	if value {
		return 0
	}
	return 1
}
func (g *generator) renderResource(tag string, entries []operation, children []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%smodule SumUp\n  module Resources\n    class %s < Resource\n", header, constant(tag))
	for _, child := range children {
		fmt.Fprintf(&b, "      def %s\n        @%s ||= %s.new(@client)\n      end\n\n", g.childNames[child], g.childNames[child], constant(child))
	}
	for _, op := range entries {
		b.WriteString(comment(op.description, "      "))
		args := []string{}
		for _, p := range orderedParameters(op) {
			arg := parameterName(p) + ":"
			if !truth(p.get("required")) {
				arg += " UNSET"
			}
			args = append(args, arg)
		}
		if op.body != nil {
			args = append(args, "body: UNSET")
		}
		args = append(args, "options: nil")
		for _, withResponse := range []bool{false, true} {
			name := op.name
			if withResponse {
				name += "_with_response"
			}
			b.WriteString(comment(op.deprecationDoc, "      "))
			if !withResponse {
				fmt.Fprintf(&b, "      # @return [%s]\n", op.responseType.rbs(false))
			}
			fmt.Fprintf(&b, "      def %s(%s)\n", name, strings.Join(args, ", "))
			path := pathRE.ReplaceAllStringFunc(op.path, func(match string) string {
				for _, p := range op.parameters {
					if p.get("in") == "path" && p.get("name") == strings.Trim(match, "{}") {
						return "#{path_segment(" + parameterName(p) + ")}"
					}
				}
				return match
			})
			query := []string{}
			headers := []string{}
			for _, p := range op.parameters {
				pair := quote(asString(p.get("name"))) + " => " + parameterName(p)
				switch p.get("in") {
				case "query":
					query = append(query, pair)
				case "header":
					headers = append(headers, pair)
				}
			}
			if len(headers) > 0 {
				fmt.Fprintf(&b, "        options = merge_header_options(options, {%s})\n", strings.Join(headers, ", "))
			}
			if op.body != nil && op.bodyRequired {
				if len(asArray(g.merged(op.body).get("required"))) == 0 {
					b.WriteString("        body = {} if body.equal?(UNSET)\n")
				} else {
					b.WriteString("        raise ArgumentError, \"request body is required\" if body.equal?(UNSET)\n")
				}
			}
			fmt.Fprintf(&b, "        @client.request(method: %s, path: \"%s\",\n", quote(op.verb), path)
			body := ""
			if op.body != nil {
				body = "body: body, "
			}
			fmt.Fprintf(&b, "          query: {%s}, %soptions: options,\n", strings.Join(query, ", "), body)
			types := []string{}
			for _, r := range op.responses {
				types = append(types, fmt.Sprintf("%d => %s", r.status, r.typ.ruby()))
			}
			fmt.Fprintf(&b, "          response_type: {%s}, with_response: %t)\n", strings.Join(types, ", "), withResponse)
			b.WriteString("      end\n\n")
		}
	}
	return strings.TrimRight(b.String(), "\n") + "\n    end\n  end\nend\n"
}
func (g *generator) renderIndex(tags []string) string {
	var b strings.Builder
	b.WriteString(header)
	for _, tag := range tags {
		fmt.Fprintf(&b, "require_relative \"resources/%s\"\n", g.resourceFileStem(tag))
	}
	b.WriteString("\nmodule SumUp\n  class Client\n    RESOURCES = {\n")
	entries := []string{}
	for _, tag := range tags {
		if g.parents[tag] != "" {
			continue
		}
		entries = append(entries, fmt.Sprintf("      %s: Resources::%s", snake(tag), constant(tag)))
	}
	b.WriteString(strings.Join(entries, ",\n") + "\n    }.freeze\n\n")
	for _, tag := range tags {
		if g.parents[tag] != "" {
			continue
		}
		fmt.Fprintf(&b, "    def %s\n      @resources.fetch(:%s)\n    end\n\n", snake(tag), snake(tag))
	}
	return strings.TrimRight(b.String(), "\n") + "\n  end\nend\n"
}
func (g *generator) renderResourceRBS(tag string, entries []operation, children []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%smodule SumUp\n", generated)
	if g.parents[tag] == "" {
		fmt.Fprintf(&b, "  class Client\n    def %s: () -> Resources::%s\n  end\n", snake(tag), constant(tag))
	}
	fmt.Fprintf(&b, "  module Resources\n    class %s < Resource\n", constant(tag))
	for _, child := range children {
		fmt.Fprintf(&b, "      def %s: () -> %s\n", g.childNames[child], constant(child))
	}
	for _, op := range entries {
		args := []string{}
		for _, p := range orderedParameters(op) {
			optional := ""
			if !truth(p.get("required")) {
				optional = "?"
			}
			typ := g.describe(asObject(p.get("schema")), constant(op.id)+constant(asString(p.get("name"))))
			args = append(args, optional+parameterName(p)+": "+typ.rbs(false))
		}
		if op.body != nil {
			optional := ""
			if !op.bodyRequired {
				optional = "?"
			}
			args = append(args, optional+"body: "+op.bodyType.rbs(true))
		}
		args = append(args, "?options: request_options")
		for _, withResponse := range []bool{false, true} {
			name := op.name
			result := op.responseType.rbs(false)
			if withResponse {
				name += "_with_response"
				result = "Response[" + result + "]"
			}
			fmt.Fprintf(&b, "      def %s: (%s) -> %s\n", name, strings.Join(args, ", "), result)
		}
	}
	return b.String() + "    end\n  end\nend\n"
}

type event struct {
	operationID, typ, name, resourceType string
	objectType                           descriptor
}

func (g *generator) events() []event {
	events := []event{}
	for _, m := range sortedMembers(asObject(g.spec.get("webhooks"))) {
		op := asObject(g.resolve(asObject(m.value)).get("post"))
		id := asString(op.get("operationId"))
		events = append(events, event{
			operationID:  id,
			typ:          m.key,
			name:         constant(strings.TrimSuffix(id, "Webhook")) + "Event",
			objectType:   g.describe(asObject(op.get("x-object")), "EventResource"),
			resourceType: asString(op.get("x-object-type")),
		})
	}
	return events
}
func (g *generator) renderEvents() string {
	var b strings.Builder
	b.WriteString(header + "module SumUp\n")
	events := g.events()
	for _, e := range events {
		fmt.Fprintf(&b, "  class %s < EventNotification\n    TYPE = %s\n    OBJECT_TYPE = %s.freeze\n    RESOURCE_TYPE = %s\n  end\n\n", e.name, quote(e.typ), e.objectType.ruby(), quote(e.resourceType))
	}
	b.WriteString("  module Events\n    TYPES = {\n")
	entries := []string{}
	for _, e := range events {
		entries = append(entries, "      "+quote(e.typ)+" => "+e.name)
	}
	return b.String() + strings.Join(entries, ",\n") + "\n    }.freeze\n  end\nend\n"
}
func (g *generator) renderEventsRBS() string {
	var b strings.Builder
	b.WriteString(generated + "module SumUp\n")
	for _, e := range g.events() {
		fmt.Fprintf(&b, "  class %s < EventNotification\n    TYPE: String\n    def fetch_object: (?options: request_options) -> %s\n  end\n", e.name, e.objectType.rbs(false))
	}
	return b.String() + "end\n"
}
