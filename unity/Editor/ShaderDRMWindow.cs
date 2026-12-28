using UnityEditor;
using UnityEngine;

namespace ShaderDrmDemo
{
    class ShaderDRMWindow : EditorWindow
    {
        const string ServerPref = "ShaderDrmDemo.Server";
        const string KeyPref = "ShaderDrmDemo.Key";
        const string ShaderPref = "ShaderDrmDemo.Shader";

        string server;
        string key;
        string shaderName;
        Material target;
        string problem;

        [MenuItem("Tools/Shader DRM")]
        static void Open()
        {
            GetWindow<ShaderDRMWindow>("Shader DRM");
        }

        void OnEnable()
        {
            server = EditorPrefs.GetString(ServerPref, "http://localhost:8080");
            key = EditorPrefs.GetString(KeyPref, "Thisisakey");
            shaderName = EditorPrefs.GetString(ShaderPref, "Demo");
        }

        void OnGUI()
        {
            EditorGUI.BeginChangeCheck();
            server = EditorGUILayout.TextField("Server", server);
            key = EditorGUILayout.PasswordField("Access Key", key);
            shaderName = EditorGUILayout.TextField("Shader", shaderName);
            if (EditorGUI.EndChangeCheck())
            {
                EditorPrefs.SetString(ServerPref, server);
                EditorPrefs.SetString(KeyPref, key);
                EditorPrefs.SetString(ShaderPref, shaderName);
            }
            target = (Material)EditorGUILayout.ObjectField("Material", target, typeof(Material), false);

            bool busy = ShaderDRMClient.Busy;
            bool ready = !busy && target != null && !string.IsNullOrEmpty(server) && !string.IsNullOrEmpty(key) && !string.IsNullOrEmpty(shaderName);
            using (new EditorGUI.DisabledScope(!ready))
            {
                if (GUILayout.Button(busy ? "Asking The Server" : "Apply"))
                {
                    problem = null;
                    ShaderDRMClient.Apply(server, key, shaderName, target, Finished);
                }
            }
            if (!string.IsNullOrEmpty(problem))
            {
                EditorGUILayout.HelpBox(problem, MessageType.Warning);
            }
        }

        void Finished(string result)
        {
            problem = result;
            Repaint();
        }
    }
}