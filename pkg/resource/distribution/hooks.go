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
	"fmt"
	"time"

	ackcompare "github.com/aws-controllers-k8s/runtime/pkg/compare"
	ackrequeue "github.com/aws-controllers-k8s/runtime/pkg/requeue"
	"github.com/aws/aws-sdk-go-v2/aws"
	svcsdk "github.com/aws/aws-sdk-go-v2/service/cloudfront"
	svcsdktypes "github.com/aws/aws-sdk-go-v2/service/cloudfront/types"

	svcapitypes "github.com/aws-controllers-k8s/cloudfront-controller/apis/v1alpha1"
	"github.com/aws-controllers-k8s/cloudfront-controller/pkg/resource/tags"
)

// getIdempotencyToken returns a unique string to be used in certain API calls
// to ensure no replay of the call.
func getIdempotencyToken() string {
	t := time.Now().UTC()
	return t.Format("20060102150405000000")
}

// setQuantityFields simply goes through the input shape and sets the Quantity
// field for all list container parent shapes to the length of the Items field.
// This is necessary because CloudFront's API will return an
// `InconsistentQuantities` error message if Quantity != len(Items). This is
// why we can't have nice things, apparently.
func setQuantityFields(dc *svcsdktypes.DistributionConfig) {
	if dc.Aliases != nil {
		dc.Aliases.Quantity = aws.Int32(int32(len(dc.Aliases.Items)))
	}
	cbs := dc.CacheBehaviors
	if cbs != nil {
		for _, cb := range cbs.Items {
			ams := cb.AllowedMethods
			if ams != nil {
				if ams.Items != nil {
					ams.Quantity = aws.Int32(int32(len(ams.Items)))
				}
				cms := ams.CachedMethods
				if cms != nil {
					cms.Quantity = aws.Int32(int32(len(cms.Items)))
				}
			}
			fvs := cb.ForwardedValues
			if fvs != nil {
				cks := fvs.Cookies
				if cks != nil && cks.WhitelistedNames != nil {
					wlns := cks.WhitelistedNames
					if wlns.Items != nil {
						wlns.Quantity = aws.Int32(int32(len(wlns.Items)))
					}
				}
				hds := fvs.Headers
				if hds != nil {
					hds.Quantity = aws.Int32(int32(len(hds.Items)))
				}
				qscks := fvs.QueryStringCacheKeys
				if qscks != nil {
					qscks.Quantity = aws.Int32(int32(len(qscks.Items)))
				}
			}
			fas := cb.FunctionAssociations
			if fas != nil {
				fas.Quantity = aws.Int32(int32(len(fas.Items)))
			}
			lfas := cb.LambdaFunctionAssociations
			if lfas != nil {
				lfas.Quantity = aws.Int32(int32(len(lfas.Items)))
			}
			tkgs := cb.TrustedKeyGroups
			if tkgs != nil {
				tkgs.Quantity = aws.Int32(int32(len(tkgs.Items)))
			}
			tss := cb.TrustedSigners
			if tss != nil {
				tss.Quantity = aws.Int32(int32(len(tss.Items)))
			}
		}
		cbs.Quantity = aws.Int32(int32(len(cbs.Items)))
	}
	cers := dc.CustomErrorResponses
	if cers != nil {
		cers.Quantity = aws.Int32(int32(len(cers.Items)))
	}
	dcb := dc.DefaultCacheBehavior
	if dcb != nil {
		ams := dcb.AllowedMethods
		if ams != nil {
			if ams.Items != nil {
				ams.Quantity = aws.Int32(int32(len(ams.Items)))
			}
			cms := ams.CachedMethods
			if cms != nil {
				cms.Quantity = aws.Int32(int32(len(cms.Items)))
			}
		}
		fvs := dcb.ForwardedValues
		if fvs != nil {
			cks := fvs.Cookies
			if cks != nil && cks.WhitelistedNames != nil {
				wlns := cks.WhitelistedNames
				if wlns.Items != nil {
					wlns.Quantity = aws.Int32(int32(len(wlns.Items)))
				}
			}
			hds := fvs.Headers
			if hds != nil {
				hds.Quantity = aws.Int32(int32(len(hds.Items)))
			}
			qscks := fvs.QueryStringCacheKeys
			if qscks != nil {
				qscks.Quantity = aws.Int32(int32(len(qscks.Items)))
			}
		}
		fas := dcb.FunctionAssociations
		if fas != nil {
			fas.Quantity = aws.Int32(int32(len(fas.Items)))
		}
		lfas := dcb.LambdaFunctionAssociations
		if lfas != nil {
			lfas.Quantity = aws.Int32(int32(len(lfas.Items)))
		}
		tkgs := dcb.TrustedKeyGroups
		if tkgs != nil {
			tkgs.Quantity = aws.Int32(int32(len(tkgs.Items)))
		}
		tss := dcb.TrustedSigners
		if tss != nil {
			tss.Quantity = aws.Int32(int32(len(tss.Items)))
		}
	}
	ogs := dc.OriginGroups
	if ogs != nil {
		for _, og := range ogs.Items {
			fc := og.FailoverCriteria
			if fc != nil && fc.StatusCodes != nil {
				scs := fc.StatusCodes
				if scs.Items != nil {
					scs.Quantity = aws.Int32(int32(len(scs.Items)))
				}
			}
			if og.Members != nil {
				og.Members.Quantity = aws.Int32(int32(len(og.Members.Items)))
			}
		}
		ogs.Quantity = aws.Int32(int32(len(ogs.Items)))
	}
	os := dc.Origins
	if os != nil {
		for _, o := range os.Items {
			chs := o.CustomHeaders
			if chs != nil {
				chs.Quantity = aws.Int32(int32(len(chs.Items)))
			}
			coc := o.CustomOriginConfig
			if coc != nil {
				osps := coc.OriginSslProtocols
				if osps != nil {
					osps.Quantity = aws.Int32(int32(len(osps.Items)))
				}
			}
		}
		os.Quantity = aws.Int32(int32(len(os.Items)))
	}
	rs := dc.Restrictions
	if rs != nil {
		grs := rs.GeoRestriction
		if grs != nil {
			grs.Quantity = aws.Int32(int32(len(grs.Items)))
		}
	}
}

// Server-side origin defaults, see https://docs.aws.amazon.com/AmazonCloudFront/latest/APIReference/API_Origin.html
const (
	defaultConnectionAttempts     = 3
	defaultConnectionTimeout      = 10
	defaultOriginReadTimeout      = 30
	defaultOriginKeepaliveTimeout = 5
)

// Not documented in the API model; observed server behaviour, order matters for the delta.
var defaultOriginSSLProtocols = []string{"TLSv1", "TLSv1.1", "TLSv1.2"}

// withOriginDefaults returns a copy of r with unset origin fields set to CloudFront's defaults.
// TODO: cache behaviors and origin groups have the same sparse-update problem (aws-controllers-k8s/community#2461).
func withOriginDefaults(r *resource) *resource {
	if r == nil || r.ko.Spec.DistributionConfig == nil ||
		r.ko.Spec.DistributionConfig.Origins == nil {
		return r
	}
	ko := r.ko.DeepCopy()
	for _, o := range ko.Spec.DistributionConfig.Origins.Items {
		if o == nil {
			continue
		}
		if o.ConnectionAttempts == nil {
			o.ConnectionAttempts = aws.Int64(defaultConnectionAttempts)
		}
		if o.ConnectionTimeout == nil {
			o.ConnectionTimeout = aws.Int64(defaultConnectionTimeout)
		}
		if o.CustomHeaders == nil {
			o.CustomHeaders = &svcapitypes.CustomHeaders{}
		}
		if o.OriginAccessControlID == nil {
			o.OriginAccessControlID = aws.String("")
		}
		if o.OriginPath == nil {
			o.OriginPath = aws.String("")
		}
		if o.OriginShield == nil {
			o.OriginShield = &svcapitypes.OriginShield{Enabled: aws.Bool(false)}
		}
		if s3 := o.S3OriginConfig; s3 != nil && s3.OriginReadTimeout == nil {
			s3.OriginReadTimeout = aws.Int64(defaultOriginReadTimeout)
		}
		if coc := o.CustomOriginConfig; coc != nil {
			if coc.OriginKeepaliveTimeout == nil {
				coc.OriginKeepaliveTimeout = aws.Int64(defaultOriginKeepaliveTimeout)
			}
			if coc.OriginReadTimeout == nil {
				coc.OriginReadTimeout = aws.Int64(defaultOriginReadTimeout)
			}
			if coc.OriginSSLProtocols == nil {
				coc.OriginSSLProtocols = &svcapitypes.OriginSSLProtocols{
					Items: aws.StringSlice(defaultOriginSSLProtocols),
				}
			}
		}
		if voc := o.VPCOriginConfig; voc != nil {
			if voc.OriginKeepaliveTimeout == nil {
				voc.OriginKeepaliveTimeout = aws.Int64(defaultOriginKeepaliveTimeout)
			}
			if voc.OriginReadTimeout == nil {
				voc.OriginReadTimeout = aws.Int64(defaultOriginReadTimeout)
			}
		}
	}
	return &resource{ko}
}

// setOriginDefaults fills input's origins from a defaulted copy of desired, leaving desired untouched.
func (rm *resourceManager) setOriginDefaults(
	ctx context.Context,
	input *svcsdk.UpdateDistributionInput,
	desired *resource,
	delta *ackcompare.Delta,
) error {
	if input.DistributionConfig == nil {
		return nil
	}
	defaulted, err := rm.newUpdateRequestPayload(ctx, withOriginDefaults(desired), delta)
	if err != nil {
		return err
	}
	if defaulted.DistributionConfig != nil {
		input.DistributionConfig.Origins = defaulted.DistributionConfig.Origins
	}
	return nil
}

// getTags retrieves the resource's associated tags.
func (rm *resourceManager) getTags(
	ctx context.Context,
	resourceARN string,
) ([]*svcapitypes.Tag, error) {
	return tags.GetResourceTags(ctx, rm.sdkapi, rm.metrics, resourceARN)
}

// syncTags keeps the resource's tags in sync.
func (rm *resourceManager) syncTags(
	ctx context.Context,
	desired *resource,
	latest *resource,
) (err error) {
	return tags.SyncResourceTags(ctx, rm.sdkapi, rm.metrics, string(*latest.ko.Status.ACKResourceMetadata.ARN), desired.ko.Spec.Tags, latest.ko.Spec.Tags)
}

// distributionDeployed returns true if the supplied distribution is in an active status
func distributionDeployed(r *resource) bool {
	if r.ko.Status.Status == nil {
		return false
	}
	ds := *r.ko.Status.Status
	return ds == "Deployed"
}

// requeueWaitUntilCanModify returns a `ackrequeue.RequeueNeededAfter` struct
// explaining the distribution cannot be modified until it reaches an deployed
// status.
func requeueWaitUntilCanModify(r *resource) *ackrequeue.RequeueNeededAfter {
	if r.ko.Status.Status == nil {
		return nil
	}
	status := *r.ko.Status.Status
	return ackrequeue.NeededAfter(
		fmt.Errorf("distribution in '%s' state, cannot be modified until '%s'",
			status, "Deployed"),
		ackrequeue.DefaultRequeueAfterDuration,
	)
}
