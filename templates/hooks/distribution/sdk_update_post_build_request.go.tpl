	// We should re-use the same token we used to create the Distribution resource.
	if latest.ko.Status.CallerReference != nil {
		input.DistributionConfig.CallerReference = latest.ko.Status.CallerReference
	}
	// If we don't do this, we get the following on every update call:
	// InvalidIfMatchVersion: The If-Match version is missing or not valid for the resource.
	if latest.ko.Status.ETag != nil {
		input.IfMatch = latest.ko.Status.ETag
	}
	if err := rm.setOriginDefaults(ctx, input, desired, delta); err != nil {
		return nil, err
	}
	// ¯\\\_(ツ)_/¯
	if input.DistributionConfig != nil {
		setQuantityFields(input.DistributionConfig)
	}
