//go:build kubeall || kubernetes
// +build kubeall kubernetes

// NOTE: we have build tags to differentiate kubernetes tests from non-kubernetes tests. This is done because minikube
// is heavy and can interfere with docker related tests in terratest. Specifically, many of the tests start to fail with
// `connection refused` errors from `minikube`. To avoid overloading the system, we run the kubernetes tests and helm
// tests separately from the others. This may not be necessary if you have a sufficiently powerful machine.  We
// recommend at least 4 cores and 16GB of RAM if you want to run all the tests together.

package k8s_test

import (
	"context"
	"fmt"
	"time"

	"github.com/gruntwork-io/terratest/modules/k8s"

	"strings"
	"testing"

	"github.com/gruntwork-io/terratest/modules/random"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestGetStatefulSetEReturnsError(t *testing.T) {
	t.Parallel()

	options := k8s.NewKubectlOptions("", "", "")
	_, err := k8s.GetStatefulSetContextE(t, context.Background(), options, "nginx-statefulset")
	require.Error(t, err)
}

func TestGetStatefulSet(t *testing.T) {
	t.Parallel()

	uniqueID := strings.ToLower(random.UniqueID())
	options := k8s.NewKubectlOptions("", "", uniqueID)
	configData := fmt.Sprintf(ExampleStatefulSetYAMLTemplate, uniqueID)

	k8s.KubectlApplyFromString(t, options, configData)
	defer k8s.KubectlDeleteFromString(t, options, configData)

	statefulSet := k8s.GetStatefulSetContext(t, context.Background(), options, "nginx-statefulset")
	require.Equal(t, "nginx-statefulset", statefulSet.Name)
	require.Equal(t, statefulSet.Namespace, uniqueID)
}

func TestListStatefulSets(t *testing.T) {
	t.Parallel()

	uniqueID := strings.ToLower(random.UniqueID())
	options := k8s.NewKubectlOptions("", "", uniqueID)
	configData := fmt.Sprintf(ExampleStatefulSetYAMLTemplate, uniqueID)

	k8s.KubectlApplyFromString(t, options, configData)
	defer k8s.KubectlDeleteFromString(t, options, configData)

	statefulSets := k8s.ListStatefulSetsContext(t, context.Background(), options, metav1.ListOptions{})
	require.Len(t, statefulSets, 1)

	statefulSet := statefulSets[0]
	require.Equal(t, "nginx-statefulset", statefulSet.Name)
	require.Equal(t, statefulSet.Namespace, uniqueID)
}

func TestWaitUntilStatefulSetAvailable(t *testing.T) {
	t.Parallel()

	uniqueID := strings.ToLower(random.UniqueID())
	options := k8s.NewKubectlOptions("", "", uniqueID)
	configData := fmt.Sprintf(ExampleStatefulSetYAMLTemplate, uniqueID)

	k8s.KubectlApplyFromString(t, options, configData)
	defer k8s.KubectlDeleteFromString(t, options, configData)

	k8s.WaitUntilStatefulSetAvailableContext(t, context.Background(), options, "nginx-statefulset", 60, 1*time.Second)
}

func TestIsStatefulSetAvailable(t *testing.T) {
	t.Parallel()

	replicas := func(n int32) *int32 { return &n }

	testCases := []struct {
		statefulSet    *appsv1.StatefulSet
		title          string
		expectedResult bool
	}{
		{
			title: "TestIsStatefulSetAvailableWhenAllReplicasReadyAndRolledOut",
			statefulSet: &appsv1.StatefulSet{
				ObjectMeta: metav1.ObjectMeta{Generation: 1},
				Spec:       appsv1.StatefulSetSpec{Replicas: replicas(2)},
				Status: appsv1.StatefulSetStatus{
					ObservedGeneration: 1,
					ReadyReplicas:      2,
					CurrentRevision:    "nginx-statefulset-abc",
					UpdateRevision:     "nginx-statefulset-abc",
				},
			},
			expectedResult: true,
		},
		{
			title: "TestIsStatefulSetNotAvailableWhenStaleGeneration",
			statefulSet: &appsv1.StatefulSet{
				ObjectMeta: metav1.ObjectMeta{Generation: 2},
				Spec:       appsv1.StatefulSetSpec{Replicas: replicas(2)},
				Status: appsv1.StatefulSetStatus{
					ObservedGeneration: 1,
					ReadyReplicas:      2,
					CurrentRevision:    "nginx-statefulset-abc",
					UpdateRevision:     "nginx-statefulset-abc",
				},
			},
			expectedResult: false,
		},
		{
			title: "TestIsStatefulSetNotAvailableWhenReplicasNotReady",
			statefulSet: &appsv1.StatefulSet{
				ObjectMeta: metav1.ObjectMeta{Generation: 1},
				Spec:       appsv1.StatefulSetSpec{Replicas: replicas(3)},
				Status: appsv1.StatefulSetStatus{
					ObservedGeneration: 1,
					ReadyReplicas:      2,
					CurrentRevision:    "nginx-statefulset-abc",
					UpdateRevision:     "nginx-statefulset-abc",
				},
			},
			expectedResult: false,
		},
		{
			title: "TestIsStatefulSetNotAvailableWhenRolloutInProgress",
			statefulSet: &appsv1.StatefulSet{
				ObjectMeta: metav1.ObjectMeta{Generation: 1},
				Spec:       appsv1.StatefulSetSpec{Replicas: replicas(2)},
				Status: appsv1.StatefulSetStatus{
					ObservedGeneration: 1,
					ReadyReplicas:      2,
					CurrentRevision:    "nginx-statefulset-abc",
					UpdateRevision:     "nginx-statefulset-def",
				},
			},
			expectedResult: false,
		},
	}

	for _, tc := range testCases {
		tc := tc
		t.Run(tc.title, func(t *testing.T) {
			t.Parallel()

			actualResult := k8s.IsStatefulSetAvailable(tc.statefulSet)
			require.Equal(t, tc.expectedResult, actualResult)
		})
	}
}

const ExampleStatefulSetYAMLTemplate = `---
apiVersion: v1
kind: Namespace
metadata:
  name: %s
---
apiVersion: apps/v1
kind: StatefulSet
metadata:
  name: nginx-statefulset
  labels:
    app: nginx
spec:
  serviceName: nginx
  replicas: 2
  selector:
    matchLabels:
      app: nginx
  template:
    metadata:
      labels:
        app: nginx
    spec:
      containers:
      - name: nginx
        image: nginx:1.15.7
        ports:
        - containerPort: 80
        readinessProbe:
          httpGet:
            path: /
            port: 80
`
