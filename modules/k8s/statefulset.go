package k8s //nolint:dupl // structural pattern for k8s resource operations

import (
	"context"
	"fmt"
	"time"

	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/gruntwork-io/terratest/modules/retry"
	"github.com/gruntwork-io/terratest/modules/testing"
)

// ListStatefulSetsContextE looks up statefulsets in the given namespace that match the given filters and return them.
// The ctx parameter supports cancellation and timeouts.
//
//nolint:gocritic // hugeParam: cannot change public function signature
func ListStatefulSetsContextE(t testing.TestingT, ctx context.Context, options *KubectlOptions, filters metav1.ListOptions) ([]appsv1.StatefulSet, error) {
	clientset, err := GetKubernetesClientFromOptionsContextE(t, ctx, options)
	if err != nil {
		return nil, err
	}

	resp, err := clientset.AppsV1().StatefulSets(options.Namespace).List(ctx, filters)
	if err != nil {
		return nil, err
	}

	return resp.Items, nil
}

// ListStatefulSetsContext looks up statefulsets in the given namespace that match the given filters and return them.
// The ctx parameter supports cancellation and timeouts.
// This will fail the test if there is an error.
//
//nolint:gocritic // hugeParam: cannot change public function signature
func ListStatefulSetsContext(t testing.TestingT, ctx context.Context, options *KubectlOptions, filters metav1.ListOptions) []appsv1.StatefulSet {
	t.Helper()
	statefulset, err := ListStatefulSetsContextE(t, ctx, options, filters)
	require.NoError(t, err)

	return statefulset
}

// GetStatefulSetContextE returns a Kubernetes statefulset resource in the provided namespace with the given name.
// The ctx parameter supports cancellation and timeouts.
func GetStatefulSetContextE(t testing.TestingT, ctx context.Context, options *KubectlOptions, statefulSetName string) (*appsv1.StatefulSet, error) {
	clientset, err := GetKubernetesClientFromOptionsContextE(t, ctx, options)
	if err != nil {
		return nil, err
	}

	return clientset.AppsV1().StatefulSets(options.Namespace).Get(ctx, statefulSetName, metav1.GetOptions{})
}

// GetStatefulSetContext returns a Kubernetes statefulset resource in the provided namespace with the given name.
// The ctx parameter supports cancellation and timeouts.
// This will fail the test if there is an error.
func GetStatefulSetContext(t testing.TestingT, ctx context.Context, options *KubectlOptions, statefulSetName string) *appsv1.StatefulSet {
	t.Helper()
	statefulset, err := GetStatefulSetContextE(t, ctx, options, statefulSetName)
	require.NoError(t, err)

	return statefulset
}

// WaitUntilStatefulSetAvailableContextE waits until all replicas of the statefulset are ready and the rollout is
// complete, retrying the check for the specified amount of times, sleeping for the provided duration between each try.
// The ctx parameter supports cancellation and timeouts.
func WaitUntilStatefulSetAvailableContextE( //nolint:dupl // similar retry pattern across resource types is intentional
	t testing.TestingT,
	ctx context.Context,
	options *KubectlOptions,
	statefulSetName string,
	retries int,
	sleepBetweenRetries time.Duration,
) error {
	statusMsg := fmt.Sprintf("Wait for statefulset %s to be provisioned.", statefulSetName)

	message, err := retry.DoWithRetryContextE(
		t,
		ctx,
		statusMsg,
		retries,
		sleepBetweenRetries,
		func() (string, error) {
			statefulSet, err := GetStatefulSetContextE(t, ctx, options, statefulSetName)
			if err != nil {
				return "", err
			}

			if !IsStatefulSetAvailable(statefulSet) {
				return "", NewStatefulSetNotAvailableError(statefulSet)
			}

			return "StatefulSet is now available", nil
		},
	)
	if err != nil {
		options.Logger.Logf(t, "Timedout waiting for StatefulSet to be provisioned: %s", err)
		return err
	}

	options.Logger.Logf(t, "%s", message)

	return nil
}

// WaitUntilStatefulSetAvailableContext waits until all replicas of the statefulset are ready and the rollout is
// complete, retrying the check for the specified amount of times, sleeping for the provided duration between each try.
// The ctx parameter supports cancellation and timeouts.
// This will fail the test if there is an error.
func WaitUntilStatefulSetAvailableContext(t testing.TestingT, ctx context.Context, options *KubectlOptions, statefulSetName string, retries int, sleepBetweenRetries time.Duration) {
	t.Helper()
	require.NoError(t, WaitUntilStatefulSetAvailableContextE(t, ctx, options, statefulSetName, retries, sleepBetweenRetries))
}

// IsStatefulSetAvailable returns true once the statefulset's rollout is complete. The check mirrors `kubectl rollout
// status sts`: the controller has observed the latest spec, every desired replica is ready, and the updated revision
// has fully replaced the current revision. Status fields are used directly because StatefulSet does not expose a
// rollout condition.
func IsStatefulSetAvailable(sts *appsv1.StatefulSet) bool {
	if sts.Status.ObservedGeneration < sts.Generation {
		return false
	}

	if sts.Spec.Replicas != nil && sts.Status.ReadyReplicas < *sts.Spec.Replicas {
		return false
	}

	return sts.Status.UpdateRevision == "" || sts.Status.UpdateRevision == sts.Status.CurrentRevision
}
