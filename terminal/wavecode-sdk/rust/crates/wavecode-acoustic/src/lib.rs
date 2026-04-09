pub fn encode_to_pcm(payload: &[u8]) -> Vec<i16> {
    payload.iter().map(|v| *v as i16).collect()
}
