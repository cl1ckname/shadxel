#version 330 core

in vec3 FragPos;
in vec3 Normal;
in vec3 Color;

out vec4 FragColor;

uniform vec3 worldLightDir;

void main() {
    float diff = max(dot(normalize(Normal), normalize(worldLightDir)), 0.0);
    vec3 ambient = 0.2 * Color;
    vec3 shadedColor = ambient + Color * diff;

    FragColor = vec4(shadedColor, 1.0);
	// FragColor = vec4(normalize(Normal) * 0.5 + 0.5, 1.0);
	// FragColor = vec4(normalize(worldLightDir) * 0.5 + 0.5, 1.0);
	
}
