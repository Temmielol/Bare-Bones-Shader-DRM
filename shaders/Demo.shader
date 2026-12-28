Shader "Temmie/DemoDRM"
{
    Properties
    {
        _ColorA ("Color A", Color) = (0.05, 0.05, 0.08, 1)
        _ColorB ("Color B", Color) = (0.85, 0.22, 0.18, 1)
        _Rings ("Rings", Range(1, 24)) = 8
        _Speed ("Speed", Range(-4, 4)) = 1
        _Sharpness ("Sharpness", Range(1, 40)) = 12
    }
    SubShader
    {
        Tags { "RenderType" = "Opaque" }
        Pass
        {
            CGPROGRAM
            #pragma vertex vert
            #pragma fragment frag
            #include "UnityCG.cginc"

            fixed4 _ColorA;
            fixed4 _ColorB;
            float _Rings;
            float _Speed;
            float _Sharpness;

            struct appdata
            {
                float4 vertex : POSITION;
                float2 uv : TEXCOORD0;
            };

            struct v2f
            {
                float4 pos : SV_POSITION;
                float2 uv : TEXCOORD0;
            };

            v2f vert(appdata v)
            {
                v2f o;
                o.pos = UnityObjectToClipPos(v.vertex);
                o.uv = v.uv;
                return o;
            }

            float RingMask(float2 uv, float rings, float phase, float sharpness)
            {
                float dist = length(uv - 0.5) * 2.0;
                float wave = sin((dist * rings - phase) * 6.2831853);
                return saturate(wave * sharpness * 0.1 + 0.5);
            }

            fixed4 frag(v2f i) : SV_Target
            {
                float mask = RingMask(i.uv, _Rings, _Time.y * _Speed, _Sharpness);
                fixed4 col = _ColorA;
                col.rgb = lerp(col.rgb, _ColorB.rgb, mask);
                return col;
            }
            ENDCG
        }
    }
}
