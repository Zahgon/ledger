package utils

import (
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumix"
)

func GetMainImage(imageConfiguration ImageConfiguration) pulumi.StringOutput {
	_ = "STUB: not implemented"
	return *new(pulumi.StringOutput)
}

func GetImage(imageConfiguration ImageConfiguration, component pulumix.Input[string]) pulumi.StringOutput {
	_ = "STUB: not implemented"
	return *new(pulumi.StringOutput)
}

func BoolToString(output pulumix.Input[bool]) pulumix.Output[string] {
	_ = "STUB: not implemented"
	return nil
}

type ImageConfiguration struct {
	Registry   pulumix.Input[string]
	Repository pulumix.Input[string]
	Tag        pulumix.Input[string]
}

func (args ImageConfiguration) WithFallbackTag(input pulumix.Input[string]) ImageConfiguration {
	_ = "STUB: not implemented"
	return *new(ImageConfiguration)
}

func (args *ImageConfiguration) SetDefaults() { _ = "STUB: not implemented"; return }
