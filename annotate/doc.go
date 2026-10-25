/** Package annotate holds the data model behind Foul Papers' editorial
 * checks: the finding a check raises, the writer's decision about a finding,
 * the hash that anchors a decision to a sentence, and the NAME.fp sidecar file
 * that stores the decisions (agents/projects/foulpapers DR-0001).
 *
 * The package has no terminal code and no model code, so a later phase can feed
 * it model-produced findings without change.
 *
 * Example:
 *   a := annotate.Anchor{S: annotate.SentenceHash(sentence), C: annotate.ContextHash(prev, next)}
 *   id := annotate.FindingID("passive", a, "scene-3")
 */
package annotate
