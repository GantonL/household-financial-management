package api

import "app/service"

type object = map[string]any

func property(f service.Field) object {
	switch f.Type {
	case service.Money, service.Decimal:
		return object{"type": "string", "description": "decimal number as a string, e.g. \"12.50\""}
	case service.Int, service.Ref:
		return object{"type": "integer"}
	case service.Bool:
		return object{"type": "boolean"}
	case service.Date:
		return object{"type": "string", "format": "date"}
	case service.Select:
		return object{"type": "string", "enum": f.Options}
	}
	return object{"type": "string"}
}

func param(name, in, description string) object {
	return object{"name": name, "in": in, "required": in == "path", "description": description, "schema": object{"type": "string"}}
}

// openAPI describes the API from the same schema that validates it.
func openAPI() object {
	ok := object{"200": object{"description": "OK"}}
	op := func(summary string, params ...object) object {
		return object{"summary": summary, "parameters": append([]object{}, params...), "responses": ok}
	}
	paths := object{
		prefix + "reports/month": object{"get": op("Income, expense and net of a month, in ILS",
			param("month", "query", "YYYY-MM"), param("member_id", "query", "0 is the household"))},
		prefix + "reports/year": object{"get": op("Monthly breakdown and averages; *_minor values are agorot",
			param("year", "query", "YYYY"), param("member_id", "query", "0 is the household"))},
		prefix + "reports/spending": object{"get": op("Actual income and expense grouped by category and name, decimal ILS strings",
			param("from", "query", "YYYY-MM, defaults to 12 months ago"), param("to", "query", "YYYY-MM, defaults to last month"), param("lang", "query", "he or en"))},
		prefix + "forecast": object{"get": op("Next month prediction; *_minor values are agorot", param("lang", "query", "he or en"))},
		prefix + "summary": object{"get": op("Current balances, averages, cards, members, net worth and goal, decimal ILS strings",
			param("lang", "query", "he or en"))},
		prefix + "networth": object{"get": op("Latest assets, liquid worth and financial independence goal, decimal ILS strings")},
		prefix + "projection": object{
			"get": op("Multi-month projection with low/expected/high balances, read-only, decimal ILS strings",
				param("from", "query", "YYYY-MM, defaults to next month"), param("until", "query", "YYYY-MM, defaults to 12 months"),
				param("history", "query", "completed months used for estimates"), param("lang", "query", "he or en")),
			"post": op("Same as GET, plus a hypothetical scenario; saves nothing",
				param("lang", "query", "he or en")),
		},
	}
	paths[prefix+"projection"].(object)["post"].(object)["requestBody"] = object{"required": false, "content": object{"application/json": object{"schema": object{
		"type": "object", "properties": object{
			"from":    object{"type": "string", "description": "YYYY-MM"},
			"until":   object{"type": "string", "description": "YYYY-MM"},
			"history": object{"type": "integer"},
			"scenario": object{"type": "array", "items": object{
				"type": "object", "properties": object{
					"month":  object{"type": "string", "description": "YYYY-MM"},
					"name":   object{"type": "string"},
					"kind":   object{"type": "string", "enum": []string{"income", "expense", "transfer"}},
					"amount": object{"type": "string", "description": "positive decimal ILS"},
					"low":    object{"type": "string", "description": "optional low estimate"},
					"high":   object{"type": "string", "description": "optional high estimate"},
				}, "required": []string{"month", "name", "kind", "amount"},
			}},
		},
	}}}}
	for _, r := range service.Resources {
		properties, required := object{}, []string{}
		filters := []object{
			param("q", "query", "search by name"), param("sort", "query", "field name, prefix - for descending"),
			param("limit", "query", "1-500, default 100"), param("offset", "query", "items to skip"),
		}
		if _, ok := r.Field("date"); ok {
			filters = append(filters, param("date_from", "query", "YYYY-MM-DD"), param("date_to", "query", "YYYY-MM-DD"))
		}
		for _, f := range r.Fields {
			properties[f.Name] = property(f)
			filters = append(filters, param(f.Name, "query", "exact match"))
			if f.Required && f.Default == "" {
				required = append(required, f.Name)
			}
		}
		body := func(required []string) object {
			return object{"required": true, "content": object{"application/json": object{"schema": object{
				"type": "object", "properties": properties, "required": required, "additionalProperties": false,
			}}}}
		}
		create := op("Create "+r.Name, param("Idempotency-Key", "header", "repeat-safe create"))
		create["requestBody"] = body(required)
		update := op("Update some fields of one of "+r.Name, param("id", "path", "record id"))
		update["requestBody"] = body([]string{})
		paths[prefix+r.Name] = object{"get": op("List "+r.Name, filters...), "post": create}
		paths[prefix+r.Name+"/{id}"] = object{
			"get":    op("Get one of "+r.Name, param("id", "path", "record id")),
			"patch":  update,
			"delete": op("Delete one of "+r.Name, param("id", "path", "record id")),
		}
	}
	return object{
		"openapi": "3.1.0",
		"info":    object{"title": "Household cash flow", "version": "1", "description": "Local only. Amounts are positive; kind gives the direction."},
		"servers": []object{{"url": "http://127.0.0.1:8080"}},
		"paths":   paths,
	}
}

const prefix = "/api/v1/"
