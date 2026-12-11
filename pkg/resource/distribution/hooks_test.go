// Copyright Amazon.com Inc. or its affiliates. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License"). You may
// not use this file except in compliance with the License. A copy of the
// License is located at
//
//     http://aws.amazon.com/apache2.0/
//
// or in the "license" file accompanying this file. This file is distributed
// on an "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either
// express or implied. See the License for the specific language governing
// permissions and limitations under the License.

package distribution

import (
	"context"
	"reflect"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"

	svcapitypes "github.com/aws-controllers-k8s/cloudfront-controller/apis/v1alpha1"
)

func newDistribution(origins ...*svcapitypes.Origin) *resource {
	return &resource{&svcapitypes.Distribution{
		Spec: svcapitypes.DistributionSpec{
			DistributionConfig: &svcapitypes.DistributionConfig{
				Enabled: aws.Bool(true),
				Origins: &svcapitypes.Origins{Items: origins},
			},
		},
	}}
}

func sparseS3Origin() *svcapitypes.Origin {
	return &svcapitypes.Origin{
		ID:                aws.String("origin"),
		DomainName:        aws.String("bucket.s3.amazonaws.com"),
		ConnectionTimeout: aws.Int64(8),
		S3OriginConfig: &svcapitypes.S3OriginConfig{
			OriginAccessIdentity: aws.String(""),
		},
	}
}

func serverS3Origin() *svcapitypes.Origin {
	return &svcapitypes.Origin{
		ID:                    aws.String("origin"),
		DomainName:            aws.String("bucket.s3.amazonaws.com"),
		ConnectionAttempts:    aws.Int64(3),
		ConnectionTimeout:     aws.Int64(8),
		CustomHeaders:         &svcapitypes.CustomHeaders{},
		OriginAccessControlID: aws.String(""),
		OriginPath:            aws.String(""),
		OriginShield:          &svcapitypes.OriginShield{Enabled: aws.Bool(false)},
		S3OriginConfig: &svcapitypes.S3OriginConfig{
			OriginAccessIdentity: aws.String(""),
			OriginReadTimeout:    aws.Int64(30),
		},
	}
}

func TestWithOriginDefaults(t *testing.T) {
	sparse := newDistribution(sparseS3Origin())
	got := withOriginDefaults(sparse)

	o := got.ko.Spec.DistributionConfig.Origins.Items[0]
	if o.OriginPath == nil || *o.OriginPath != "" {
		t.Errorf("OriginPath = %v, want \"\"", o.OriginPath)
	}
	if o.CustomHeaders == nil {
		t.Errorf("CustomHeaders is nil")
	}
	if *o.ConnectionTimeout != 8 {
		t.Errorf("ConnectionTimeout = %d, want 8", *o.ConnectionTimeout)
	}
	if sparse.ko.Spec.DistributionConfig.Origins.Items[0].OriginPath != nil {
		t.Errorf("input was mutated")
	}
}

func TestDelta_ServerDefaultedOrigins(t *testing.T) {
	t.Run("non-default server value", func(t *testing.T) {
		withPath := serverS3Origin()
		withPath.OriginPath = aws.String("/prefix")
		d := newResourceDelta(newDistribution(sparseS3Origin()), newDistribution(withPath))
		if !d.DifferentAt("Spec.DistributionConfig.Origins.Items") {
			t.Errorf("expected delta when latest OriginPath differs from default")
		}
	})

	for name, tc := range map[string]struct{ sparse, server *svcapitypes.Origin }{
		"s3": {sparse: sparseS3Origin(), server: serverS3Origin()},
		"custom": {
			sparse: &svcapitypes.Origin{
				ID:         aws.String("origin"),
				DomainName: aws.String("example.com"),
				CustomOriginConfig: &svcapitypes.CustomOriginConfig{
					HTTPPort:             aws.Int64(80),
					HTTPSPort:            aws.Int64(443),
					OriginProtocolPolicy: aws.String("https-only"),
				},
			},
			server: &svcapitypes.Origin{
				ID:                    aws.String("origin"),
				DomainName:            aws.String("example.com"),
				ConnectionAttempts:    aws.Int64(3),
				ConnectionTimeout:     aws.Int64(10),
				CustomHeaders:         &svcapitypes.CustomHeaders{},
				OriginAccessControlID: aws.String(""),
				OriginPath:            aws.String(""),
				OriginShield:          &svcapitypes.OriginShield{Enabled: aws.Bool(false)},
				CustomOriginConfig: &svcapitypes.CustomOriginConfig{
					HTTPPort:               aws.Int64(80),
					HTTPSPort:              aws.Int64(443),
					OriginProtocolPolicy:   aws.String("https-only"),
					OriginKeepaliveTimeout: aws.Int64(5),
					OriginReadTimeout:      aws.Int64(30),
					OriginSSLProtocols: &svcapitypes.OriginSSLProtocols{
						Items: aws.StringSlice([]string{"TLSv1", "TLSv1.1", "TLSv1.2"}),
					},
				},
			},
		},
		"vpc": {
			sparse: &svcapitypes.Origin{
				ID:              aws.String("origin"),
				DomainName:      aws.String("internal.example.com"),
				VPCOriginConfig: &svcapitypes.VPCOriginConfig{VPCOriginID: aws.String("vo_1")},
			},
			server: &svcapitypes.Origin{
				ID:                    aws.String("origin"),
				DomainName:            aws.String("internal.example.com"),
				ConnectionAttempts:    aws.Int64(3),
				ConnectionTimeout:     aws.Int64(10),
				CustomHeaders:         &svcapitypes.CustomHeaders{},
				OriginAccessControlID: aws.String(""),
				OriginPath:            aws.String(""),
				OriginShield:          &svcapitypes.OriginShield{Enabled: aws.Bool(false)},
				VPCOriginConfig: &svcapitypes.VPCOriginConfig{
					VPCOriginID:            aws.String("vo_1"),
					OriginKeepaliveTimeout: aws.Int64(5),
					OriginReadTimeout:      aws.Int64(30),
				},
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			d := newResourceDelta(newDistribution(tc.sparse), newDistribution(tc.server))
			if d.DifferentAt("Spec.DistributionConfig.Origins") {
				t.Errorf("unexpected delta: %v", d.Differences)
			}
		})
	}
}

func TestSetOriginDefaults(t *testing.T) {
	ctx := context.Background()
	rm := &resourceManager{}
	desired := newDistribution(sparseS3Origin())
	delta := newResourceDelta(desired, newDistribution(serverS3Origin()))
	before := desired.ko.DeepCopy()

	input, err := rm.newUpdateRequestPayload(ctx, desired, delta)
	if err != nil {
		t.Fatal(err)
	}
	if input.DistributionConfig.Origins.Items[0].CustomHeaders != nil {
		t.Fatalf("sparse payload already has CustomHeaders")
	}
	if err := rm.setOriginDefaults(ctx, input, desired, delta); err != nil {
		t.Fatal(err)
	}
	setQuantityFields(input.DistributionConfig)

	o := input.DistributionConfig.Origins.Items[0]
	if o.CustomHeaders == nil || o.CustomHeaders.Quantity == nil || *o.CustomHeaders.Quantity != 0 {
		t.Errorf("CustomHeaders = %+v, want Quantity 0", o.CustomHeaders)
	}
	if o.OriginPath == nil || *o.OriginPath != "" {
		t.Errorf("OriginPath = %v, want \"\"", o.OriginPath)
	}
	if *o.ConnectionTimeout != 8 {
		t.Errorf("ConnectionTimeout = %d, want 8", *o.ConnectionTimeout)
	}
	if !reflect.DeepEqual(desired.ko, before) {
		t.Errorf("desired was mutated")
	}
}
