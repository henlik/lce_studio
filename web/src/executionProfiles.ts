export type EvaluationProfile = "collections";

// Selecting Standard removes the opt-in descriptor, preserving legacy hashes.
export function setEvaluationProfile(target: { evaluationProfile?: EvaluationProfile }, profile: string) {
  if (profile === "") delete target.evaluationProfile;
  else if (profile === "collections") target.evaluationProfile = profile;
  else throw new Error("Choose Standard or Collection processing.");
}
