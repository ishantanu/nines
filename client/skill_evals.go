package client

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"

	v1 "github.com/ishantanu/nines/api/v1alpha1"
)

// EvaluateSkill runs one Skill revision's evals on the server and records
// the result on that revision. The contract tier needs no model; the
// behaviour tier uses the tenant's review model. Experimental.
func (c *Client) EvaluateSkill(ctx context.Context, name string, revision int64, tier string) (v1.SkillEvaluation, error) {
	var out v1.SkillEvaluation
	if !identifier.MatchString(name) || revision < 1 || (tier != "contract" && tier != "behaviour") {
		return out, errors.New("provide a skill name, a positive revision, and tier contract or behaviour")
	}
	body, _ := json.Marshal(map[string]string{"tier": tier})
	err := c.scopedRequest(ctx, "POST", "/api/skill-definitions/"+name+"/revisions/"+strconv.FormatInt(revision, 10)+"/evaluations", body, 512<<10, &out)
	return out, err
}
