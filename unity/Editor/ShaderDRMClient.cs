using System;
using System.Collections.Generic;
using System.Net.Http;
using System.Text;
using System.Threading.Tasks;
using UnityEditor;
using UnityEngine;

namespace ShaderDrmDemo
{
    [Serializable]
    public class ShaderRequest
    {
        public string key;
        public string machine;
        public string shader;
    }

    [Serializable]
    public class ShaderReply
    {
        public bool ok;
        public string reason;
        public string name;
        public string source;
    }

    static class ShaderDRMClient
    {
        static readonly HttpClient s_http = new HttpClient { Timeout = TimeSpan.FromSeconds(20) };
        static readonly Dictionary<int, Shader> s_built = new Dictionary<int, Shader>();
        static Task<string> s_pending;
        static Material s_target;
        static Action<string> s_done;

        public static bool Busy
        {
            get
            {
                return s_pending != null;
            }
        }

        public static void Apply(string server, string key, string shaderName, Material target, Action<string> done)
        {
            if (s_pending != null || target == null)
            {
                return;
            }
            ShaderRequest body = new ShaderRequest();
            body.key = key ?? "";
            body.machine = SystemInfo.deviceUniqueIdentifier;
            body.shader = shaderName ?? "";
            s_target = target;
            s_done = done;
            s_pending = Ask((server ?? "").Trim().TrimEnd('/') + "/shader", JsonUtility.ToJson(body));
            EditorApplication.update += Poll;
        }

        static async Task<string> Ask(string url, string json)
        {
            using (StringContent content = new StringContent(json, Encoding.UTF8, "application/json"))
            using (HttpResponseMessage response = await s_http.PostAsync(url, content).ConfigureAwait(false))
            {
                return await response.Content.ReadAsStringAsync().ConfigureAwait(false);
            }
        }

        static void Poll()
        {
            if (!s_pending.IsCompleted)
            {
                return;
            }
            EditorApplication.update -= Poll;
            Task<string> task = s_pending;
            Material target = s_target;
            Action<string> done = s_done;
            s_pending = null;
            s_target = null;
            s_done = null;
            string problem = Finish(task, target);
            if (done != null)
            {
                done(problem);
            }
        }

        static string Finish(Task<string> task, Material target)
        {
            if (task.IsFaulted || task.IsCanceled)
            {
                return "Could not reach the server.";
            }
            ShaderReply reply = null;
            try
            {
                reply = JsonUtility.FromJson<ShaderReply>(task.Result);
            }
            catch (Exception)
            {
                reply = null;
            }
            if (reply == null)
            {
                return "The server sent an answer that could not be read.";
            }
            if (!reply.ok || string.IsNullOrEmpty(reply.source))
            {
                return string.IsNullOrEmpty(reply.reason) ? "The server said no." : reply.reason;
            }
            if (target == null)
            {
                return "The material is gone.";
            }
            Shader shader = ShaderUtil.CreateShaderAsset(reply.source, false);
            if (shader == null)
            {
                return "Unity could not build the shader.";
            }
            shader.hideFlags = HideFlags.DontSave;
            int id = target.GetInstanceID();
            Shader old;
            s_built.TryGetValue(id, out old);
            target.shader = shader;
            s_built[id] = shader;
            if (old != null)
            {
                UnityEngine.Object.DestroyImmediate(old);
            }
            return null;
        }
    }
}