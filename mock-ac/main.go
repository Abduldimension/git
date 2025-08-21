package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"strings"

	admissionv1 "k8s.io/api/admission/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// admitFunc is a function that takes an AdmissionReview and returns an AdmissionResponse.
type admitFunc func(admissionv1.AdmissionReview) *admissionv1.AdmissionResponse

// serve wraps an admitFunc into an http.HandlerFunc.
func serve(admit admitFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body []byte
		if r.Body != nil {
			if data, err := ioutil.ReadAll(r.Body); err == nil {
				body = data
			}
		}

		// verify the content type is accurate
		contentType := r.Header.Get("Content-Type")
		if contentType != "application/json" {
			log.Printf("contentType=%s, expect application/json", contentType)
			http.Error(w, "invalid Content-Type, expect `application/json`", http.StatusUnsupportedMediaType)
			return
		}

		log.Println("handling request")
		var reviewResponse *admissionv1.AdmissionResponse
		ar := admissionv1.AdmissionReview{}
		if err := json.Unmarshal(body, &ar); err != nil {
			log.Println(err)
			reviewResponse = &admissionv1.AdmissionResponse{
				Result: &metav1.Status{
					Message: err.Error(),
				},
			}
		} else {
			reviewResponse = admit(ar)
		}

		response := admissionv1.AdmissionReview{}
		if reviewResponse != nil {
			response.Response = reviewResponse
			if ar.Request != nil {
				response.Response.UID = ar.Request.UID
			}
		}
		// In K8s, the AdmissionReview object that you send back must have the same UID as the one you received.
		// It also needs to have `apiVersion` and `kind` fields set.
		response.APIVersion = "admission.k8s.io/v1"
		response.Kind = "AdmissionReview"

		resp, err := json.Marshal(response)
		if err != nil {
			log.Println(err)
			http.Error(w, fmt.Sprintf("could not marshal response: %v", err), http.StatusInternalServerError)
		}
		if _, err := w.Write(resp); err != nil {
			log.Println(err)
			http.Error(w, fmt.Sprintf("could not write response: %v", err), http.StatusInternalServerError)
		}
	}
}

// admitPods is our admission logic.
func admitPods(ar admissionv1.AdmissionReview) *admissionv1.AdmissionResponse {
	log.Println("admitting pods")
	podResource := metav1.GroupVersionResource{Group: "", Version: "v1", Resource: "pods"}
	if ar.Request.Resource != podResource {
		log.Printf("expect resource to be %s, got %s", podResource, ar.Request.Resource)
		// This is not a fatal error, just an unexpected resource type.
		// We can return a nil response, which will be handled by the serve function.
		return nil
	}

	raw := ar.Request.Object.Raw
	pod := corev1.Pod{}
	if err := json.Unmarshal(raw, &pod); err != nil {
		log.Println(err)
		return &admissionv1.AdmissionResponse{
			Result: &metav1.Status{
				Message: err.Error(),
			},
		}
	}

	reviewResponse := admissionv1.AdmissionResponse{}
	reviewResponse.Allowed = true

	for _, container := range pod.Spec.Containers {
		if strings.Contains(container.Image, "bad") {
			reviewResponse.Allowed = false
			reviewResponse.Result = &metav1.Status{
				Message: fmt.Sprintf("Image '%s' is not allowed because it contains 'bad'", container.Image),
			}
			break
		}
	}

	return &reviewResponse
}

func main() {
	http.HandleFunc("/validate", serve(admitPods))
	log.Println("Server starting on port 8080...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("Failed to listen and serve: %v", err)
	}
}
