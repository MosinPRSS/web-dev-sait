import '../../styles/product/ProductPreview.css';

export default function ProductPreview({ image, images = [], name = 'Товар' }) {
    const previews = images.length > 0 ? images.map((img) => img.url) : [image].filter(Boolean);
    const main = previews[0];

    if (!main) {
        return (
            <div className="image-preview-section">
                <div className="big-image-section">
                    <p>Фото отсутствует</p>
                </div>
            </div>
        );
    }

    return (
        <div className="image-preview-section">
            <div className="little-image-section">
                {previews.map((url, index) => (
                    <div className="little-image" key={index}>
                        <img
                            src={url}
                            alt={`Превью: ${name}`}
                            className="little-image-preview"
                        />
                    </div>
                ))}
            </div>

            <div className="big-image-section">
                <img src={main} alt={name} className="big-image-preview" />
            </div>
        </div>
    );
}
