// Package schemautil checks Terraform schemas.
package schemautil

import (
	"context"
	"fmt"
	"sort"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	datasourceschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

// ValidateSchema builds the resource's schema and returns every problem with it: errors reported while
// building it, problems the framework finds in it, and any attribute that is none of Required, Optional
// or Computed, which Terraform itself refuses to load.
func ValidateSchema(ctx context.Context, r resource.Resource) diag.Diagnostics {
	var resp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &resp)
	diags := resp.Diagnostics
	diags.Append(resp.Schema.ValidateImplementation(ctx)...)
	requireMode(&diags, "", resp.Schema.Attributes, resourceNestedAttributes)
	return diags
}

// ValidateDataSourceSchema is ValidateSchema for a data source.
func ValidateDataSourceSchema(ctx context.Context, d datasource.DataSource) diag.Diagnostics {
	var resp datasource.SchemaResponse
	d.Schema(ctx, datasource.SchemaRequest{}, &resp)
	diags := resp.Diagnostics
	diags.Append(resp.Schema.ValidateImplementation(ctx)...)
	requireMode(&diags, "", resp.Schema.Attributes, dataSourceNestedAttributes)
	return diags
}

type attribute interface {
	IsRequired() bool
	IsOptional() bool
	IsComputed() bool
}

func requireMode[A attribute](
	diags *diag.Diagnostics,
	prefix string,
	attributes map[string]A,
	nestedAttributes func(A) map[string]A,
) {
	names := make([]string, 0, len(attributes))
	for name := range attributes {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		attribute := attributes[name]
		path := prefix + name
		if !attribute.IsRequired() && !attribute.IsOptional() && !attribute.IsComputed() {
			diags.AddError("Invalid schema attribute", fmt.Sprintf("%s must be Required, Optional or Computed", path))
		}
		requireMode(diags, path+".", nestedAttributes(attribute), nestedAttributes)
	}
}

func resourceNestedAttributes(attribute schema.Attribute) map[string]schema.Attribute {
	switch nested := attribute.(type) {
	case schema.SingleNestedAttribute:
		return nested.Attributes
	case schema.ListNestedAttribute:
		return nested.NestedObject.Attributes
	case schema.SetNestedAttribute:
		return nested.NestedObject.Attributes
	case schema.MapNestedAttribute:
		return nested.NestedObject.Attributes
	}
	return nil
}

func dataSourceNestedAttributes(attribute datasourceschema.Attribute) map[string]datasourceschema.Attribute {
	switch nested := attribute.(type) {
	case datasourceschema.SingleNestedAttribute:
		return nested.Attributes
	case datasourceschema.ListNestedAttribute:
		return nested.NestedObject.Attributes
	case datasourceschema.SetNestedAttribute:
		return nested.NestedObject.Attributes
	case datasourceschema.MapNestedAttribute:
		return nested.NestedObject.Attributes
	}
	return nil
}
