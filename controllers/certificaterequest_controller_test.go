/*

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

package controllers

import (
	"context"
	"testing"

	cmapi "github.com/cert-manager/cert-manager/pkg/apis/certmanager/v1"
	cmmeta "github.com/cert-manager/cert-manager/pkg/apis/meta/v1"
	"github.com/go-logr/logr"
	api "github.com/smallstep/step-issuer/api/v1beta1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/tools/record"
	"k8s.io/utils/clock"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

func TestCertificateRequestReconcilerIssuerGroup(t *testing.T) {
	scheme := runtime.NewScheme()
	for _, add := range []func(*runtime.Scheme) error{cmapi.AddToScheme, api.AddToScheme} {
		if err := add(scheme); err != nil {
			t.Fatal(err)
		}
	}

	tests := []struct {
		name      string
		issuerRef cmmeta.IssuerReference
		handled   bool
	}{
		{name: "no group", issuerRef: cmmeta.IssuerReference{Kind: "ClusterIssuer", Name: "letsencrypt"}},
		{name: "no group and no kind", issuerRef: cmmeta.IssuerReference{Name: "letsencrypt"}},
		{name: "cert-manager group", issuerRef: cmmeta.IssuerReference{Group: "cert-manager.io", Kind: "Issuer", Name: "letsencrypt"}},
		{name: "step-issuer group", issuerRef: cmmeta.IssuerReference{Group: api.GroupVersion.Group, Kind: "StepIssuer", Name: "missing"}, handled: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cr := &cmapi.CertificateRequest{
				ObjectMeta: metav1.ObjectMeta{Namespace: "default", Name: "request"},
				Spec:       cmapi.CertificateRequestSpec{IssuerRef: tt.issuerRef},
			}
			r := &CertificateRequestReconciler{
				Client:   fake.NewClientBuilder().WithScheme(scheme).WithObjects(cr).WithStatusSubresource(cr).Build(),
				Log:      logr.Discard(),
				Recorder: record.NewFakeRecorder(1),
				Clock:    clock.RealClock{},
			}

			// The step-issuer request fails because its StepIssuer doesn't exist.
			_, err := r.Reconcile(context.Background(), ctrl.Request{NamespacedName: client.ObjectKeyFromObject(cr)})
			if handled := err != nil; handled != tt.handled {
				t.Errorf("Reconcile() error = %v, want an error: %t", err, tt.handled)
			}

			if err := r.Client.Get(context.Background(), client.ObjectKeyFromObject(cr), cr); err != nil {
				t.Fatal(err)
			}
			if handled := len(cr.Status.Conditions) > 0; handled != tt.handled {
				t.Errorf("conditions = %v, want conditions: %t", cr.Status.Conditions, tt.handled)
			}
		})
	}
}
