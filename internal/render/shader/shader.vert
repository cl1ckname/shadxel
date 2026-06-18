#version 330 core

layout (location = 0) in vec3 aPos;
layout (location = 1) in vec3 aNormal;

// mat4 takes up locations 3, 4, 5, 6
layout (location = 3) in mat4 instanceModel;

// vec3 color at location 7
layout (location = 7) in vec3 instanceColor;

uniform mat4 view;
uniform mat4 projection;

out vec3 FragPos;
out vec3 Normal;
out vec3 Color;

void main() {
    mat4 model = instanceModel;

    FragPos = vec3(model * vec4(aPos, 1.0));
    Normal = mat3(transpose(inverse(model * view))) * aNormal;
    Color = instanceColor;

    gl_Position = projection * view * vec4(FragPos, 1.0);
}
