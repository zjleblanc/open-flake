/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package controller

import (
	"context"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	appsv1 "k8s.io/api/apps/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	openflakeiov1alpha1 "github.com/zjleblanc/open-flake/operator/api/v1alpha1"
)

var _ = Describe("OpenFlake Controller", func() {
	Context("When reconciling a resource", func() {
		const (
			resourceName      = "test-resource"
			resourceNamespace = "default"
		)

		ctx := context.Background()

		typeNamespacedName := types.NamespacedName{
			Name:      resourceName,
			Namespace: resourceNamespace,
		}
		openflake := &openflakeiov1alpha1.OpenFlake{}

		BeforeEach(func() {
			By("creating the custom resource for the Kind OpenFlake")
			err := k8sClient.Get(ctx, typeNamespacedName, openflake)
			if err != nil && errors.IsNotFound(err) {
				resource := &openflakeiov1alpha1.OpenFlake{
					ObjectMeta: metav1.ObjectMeta{
						Name:      resourceName,
						Namespace: resourceNamespace,
					},
					Spec: openflakeiov1alpha1.OpenFlakeSpec{Version: "v0.0.0-test"},
				}
				Expect(k8sClient.Create(ctx, resource)).To(Succeed())
			}
		})

		AfterEach(func() {
			// TODO(user): Cleanup logic after each test, like removing the resource instance.
			resource := &openflakeiov1alpha1.OpenFlake{}
			err := k8sClient.Get(ctx, typeNamespacedName, resource)
			Expect(err).NotTo(HaveOccurred())

			By("Cleanup the specific resource instance OpenFlake")
			Expect(k8sClient.Delete(ctx, resource)).To(Succeed())
		})
		It("should successfully reconcile the resource", func() {
			By("Reconciling the created resource")
			controllerReconciler := &OpenFlakeReconciler{
				Client: k8sClient,
				Scheme: k8sClient.Scheme(),
			}

			_, err := controllerReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: typeNamespacedName,
			})
			Expect(err).NotTo(HaveOccurred())

			By("creating the managed workloads, owned by the OpenFlake")
			for _, name := range []string{resourceName + "-backend", resourceName + "-frontend"} {
				dep := &appsv1.Deployment{}
				Expect(k8sClient.Get(ctx, types.NamespacedName{Name: name, Namespace: resourceNamespace}, dep)).To(Succeed())
				Expect(dep.OwnerReferences).To(HaveLen(1))
			}
			sts := &appsv1.StatefulSet{}
			Expect(k8sClient.Get(ctx, types.NamespacedName{
				Name: resourceName + "-postgres", Namespace: resourceNamespace}, sts)).To(Succeed())

			By("reporting Reconciled=True and Available=False (no pods run under envtest)")
			Expect(k8sClient.Get(ctx, typeNamespacedName, openflake)).To(Succeed())
			Expect(meta.IsStatusConditionTrue(openflake.Status.Conditions, CondReconciled)).To(BeTrue())
			Expect(meta.IsStatusConditionTrue(openflake.Status.Conditions, CondAvailable)).To(BeFalse())
		})
	})
})
