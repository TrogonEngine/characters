package presence

import (
	"errors"
	"fmt"
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/core/contracts/assets"
	"github.com/trogonengine/core/contracts/gfx"
	"github.com/trogonengine/core/contracts/world"
)

// bindTolerance is how far apart two inverse bind matrices of one joint may
// be, by element.
const bindTolerance = 1e-3

// Joints reads the skeleton of a model: every node that a skin binds, and
// the nodes above them. The skins must agree on the joints they share.
func Joints(m *assets.Model) ([]Joint, error) {
	if err := m.Validate(); err != nil {
		return nil, err
	}
	if len(m.Bindings) == 0 {
		return nil, fmt.Errorf("model %q has no skin", m.Name)
	}
	inverse := make(map[int]mgl32.Mat4)
	keep := make([]bool, len(m.Nodes))
	for _, b := range m.Bindings {
		for i, n := range b.Joints {
			was, ok := inverse[int(n)]
			if ok && !near(was, b.InverseBind[i]) {
				return nil, fmt.Errorf("model %q: skins disagree on the bind pose of joint %q", m.Name, m.Nodes[n].Name)
			}
			inverse[int(n)] = b.InverseBind[i]
			for k := int(n); k >= 0 && !keep[k]; k = int(m.Nodes[k].Parent) {
				keep[k] = true
			}
		}
	}
	var out []Joint
	at := make([]int, len(m.Nodes))
	for i, n := range m.Nodes {
		if !keep[i] {
			continue
		}
		j := Joint{Name: n.Name, Parent: -1, InverseBind: mgl32.Ident4(), Rest: world.Transform{Position: n.Translation, Scale: n.Scale,
			Rotation: mgl32.Quat{V: mgl32.Vec3{n.Rotation[0], n.Rotation[1], n.Rotation[2]}, W: n.Rotation[3]}}}
		if n.Parent >= 0 {
			j.Parent = at[n.Parent]
		}
		if v, ok := inverse[i]; ok {
			j.InverseBind = v
		}
		at[i] = len(out)
		out = append(out, j)
	}
	return out, nil
}

func near(a, b mgl32.Mat4) bool {
	for i := range a {
		if !(math.Abs(float64(a[i]-b[i])) <= bindTolerance) {
			return false
		}
	}
	return true
}

// skinned is the upload of a part's mesh bound to the joints of its rig. A
// warning comes with data that can be drawn all the same.
func (p *part) skinned(mesh *assets.Mesh, model *assets.Model) (data gfx.MeshData, warning, err error) {
	var b *assets.Binding
	for i := range model.Bindings {
		if model.Nodes[model.Bindings[i].Node].Mesh == assets.GUID(p.mesh) {
			b = &model.Bindings[i]
			break
		}
	}
	if b == nil {
		return data, nil, fmt.Errorf("model %q has no skin for mesh %q", model.Name, mesh.Name)
	}
	if len(b.Vertices) != int(mesh.VertexCount) {
		return data, nil, fmt.Errorf("the skin of model %q is for %d vertices, and mesh %q has %d", model.Name, len(b.Vertices), mesh.Name, mesh.VertexCount)
	}
	to := make([]uint16, len(b.Joints))
	for i, n := range b.Joints {
		name := model.Nodes[n].Name
		j := p.rig.joint(name)
		if j < 0 {
			return data, nil, fmt.Errorf("rig %q has no joint %q", p.rig.id, name)
		}
		if !near(p.rig.joints[j].inverse, b.InverseBind[i]) {
			return data, nil, fmt.Errorf("rig %q has another bind pose for joint %q", p.rig.id, name)
		}
		to[i] = uint16(j)
	}
	if data, err = mesh.MeshData(); err != nil {
		return data, nil, err
	}
	// Levels of detail and meshlets are for rigid meshes.
	data.LODs, data.Meshlets = nil, nil
	data.Skin = make([]gfx.Influence, len(b.Vertices))
	for i, v := range b.Vertices {
		in := gfx.Influence{Weights: v.Weights}
		for k, j := range v.Joints {
			if v.Weights[k] != 0 {
				in.Joints[k] = to[j]
			}
		}
		data.Skin[i] = in
	}
	var missing []error
	for _, name := range p.morphs {
		if mesh.MorphIndex(name) < 0 {
			missing = append(missing, fmt.Errorf("mesh %q has no morph target %q", mesh.Name, name))
		}
	}
	return data, errors.Join(missing...), nil
}
